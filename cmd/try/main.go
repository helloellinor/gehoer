// try puts the change in this folder on the owner's own Gehør, on the Mac
// and the phone, in place of the version there. What has been played is
// kept. It takes well under a minute, so that an idea can be tried at once.
//
//	go run ./cmd/try                 on both
//	go run ./cmd/try -mac            on the Mac only
//	go run ./cmd/try -phone          on the phone only
//	go run ./cmd/try -now            also while the player is playing
//	go run ./cmd/try -n              build and check, and install nothing
//
//	go run ./cmd/try -copies         the copies of what is saved
//	go run ./cmd/try -restore <id>   put one back, with -mac or -phone
//
// What is built is one commit: it stops when the files here are not as
// committed. The Mac's app and Android's are built side by side
// (scripts/package-mac.sh and package-android.sh) while the quick tests
// run, and the Mac's is then started on a copy of what is saved, hidden and
// muted. Only when all of that is well is anything installed.
//
// From any branch but main the apps are trials, which never ask for newer
// versions: those that are out may lack what is being tried. A try from main
// puts back an app that asks.
//
// The baked pictures are the last release's (prepare.go). Nothing is
// published: that is scripts/publish-test.sh, and release.sh.
//
// It never uninstalls, which would delete the player's progress, and never
// changes the volume or a setting that is the player's. CONTRIBUTING.md,
// «Trying a change at once», has the way of working, and what a change
// being tried must never do to what is saved.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// options are what was asked for.
type options struct {
	mac, phone bool
	now, dry   bool
	copies     bool
	restore    string
}

func main() {
	var o options
	flag.BoolVar(&o.mac, "mac", false, "the Mac only")
	flag.BoolVar(&o.phone, "phone", false, "the phone only")
	flag.BoolVar(&o.now, "now", false, "also while the player is playing")
	flag.BoolVar(&o.dry, "n", false, "build and check, install nothing")
	flag.BoolVar(&o.copies, "copies", false, "list the copies of saves")
	flag.StringVar(&o.restore, "restore", "", "put the copy `id` back")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "try: unknown argument %q\n",
			flag.Arg(0))
		os.Exit(2)
	}
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, "try:", err)
		os.Exit(1)
	}
}

func run(o options) error {
	if o.restore != "" && o.mac == o.phone {
		return errors.New("say where to restore: -mac or -phone")
	}
	if o.mac == o.phone { // neither, or both, is both
		o.mac, o.phone = true, true
	}
	if o.copies || o.restore != "" {
		return copies(o)
	}
	var t times
	defer t.print()

	var b build
	err := t.step("prepare", func() (err error) {
		b, err = prepare(o)
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("Gehør 1.0.%d from %s\n", b.number, b.name())
	if b.trial() {
		fmt.Println("A trial: it never asks for newer versions. " +
			"A try from main does again.")
	}
	if err := makeAndCheck(b, o, &t); err != nil {
		return fmt.Errorf("%w\nNothing is installed", err)
	}
	if o.dry {
		fmt.Println("All is well. Nothing is installed (-n).")
		return nil
	}
	return install(b, o, &t)
}

// makeAndCheck builds the apps and runs the tests, all at once, and then
// starts the Mac's app.
func makeAndCheck(b build, o options, t *times) error {
	jobs := []func() error{
		func() error { return t.step("tests", b.test) },
		func() error { return t.step("old medals", b.testMedals) },
		// the Mac's app is built for the phone too: it is the one
		// that can be started here to see that it does
		func() error {
			if err := t.step("build Mac", b.buildMac); err != nil {
				return err
			}
			return t.step("start on a copy", b.startOnCopy)
		},
	}
	if o.phone {
		jobs = append(jobs, func() error {
			return t.step("build Android", b.buildAndroid)
		})
	}
	if err := together(jobs...); err != nil {
		return err
	}
	// what was built is the commit only if nothing changed meanwhile
	return b.unchanged()
}

// install puts the apps in place, one install at a time on this machine,
// whichever folder it is from.
func install(b build, o options, t *times) error {
	var jobs []func() error
	device := func(name string, do func(build, bool) (string, error)) {
		jobs = append(jobs, func() error {
			unlock, err := lock("install-" + name)
			if err != nil {
				return err
			}
			defer unlock()
			var said string
			err = t.step("install "+name, func() (err error) {
				said, err = do(b, o.now)
				return err
			})
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			fmt.Printf("%s: %s\n", name, said)
			return nil
		})
	}
	if o.mac {
		device("Mac", installMac)
	}
	if o.phone {
		device("phone", installPhone)
	}
	return together(jobs...)
}

// together does the jobs at the same time, and gives every fault.
func together(jobs ...func() error) error {
	faults := make([]error, len(jobs))
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Go(func() { faults[i] = job() })
	}
	wg.Wait()
	return errors.Join(faults...)
}

// times is how long each step took.
type times struct {
	mu    sync.Mutex
	steps []timed
	began time.Time
}

type timed struct {
	name        string
	start, took time.Duration
}

// step does one step, and notes how long it took.
func (t *times) step(name string, do func() error) error {
	t.mu.Lock()
	if t.began.IsZero() {
		t.began = time.Now()
	}
	start := time.Since(t.began)
	t.mu.Unlock()
	err := do()
	t.mu.Lock()
	defer t.mu.Unlock()
	took := time.Since(t.began) - start
	t.steps = append(t.steps, timed{name, start, took})
	return err
}

func (t *times) print() {
	fmt.Println("\nseconds   from")
	for _, s := range t.steps {
		fmt.Printf("%7.1f %6.1f  %s\n", s.took.Seconds(),
			s.start.Seconds(), s.name)
	}
	fmt.Printf("%7.1f         all\n", time.Since(t.began).Seconds())
}

// state is the folder where this program keeps what is the same for every
// folder it is run from: the locks, the last number, the baked pictures.
func state(path ...string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "gehoer-try")
	return filepath.Join(append([]string{dir}, path...)...),
		os.MkdirAll(dir, 0o755)
}

// newNumber is the number of this build: the minutes since 2025 began, as
// scripts/stamp.sh has it, but always higher than the last this gave and
// than those installed. Two builds may come in one minute, and a phone
// refuses a lower number than it has.
func newNumber(installed ...int) (int, error) {
	unlock, err := lock("number")
	if err != nil {
		return 0, err
	}
	defer unlock()
	path, err := state("last-number")
	if err != nil {
		return 0, err
	}
	n := int(time.Now().Unix()-1735689600) / 60
	data, _ := os.ReadFile(path) // none the first time
	last, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	for _, had := range append(installed, last) {
		n = max(n, had+1)
	}
	return n, os.WriteFile(path, []byte(strconv.Itoa(n)+"\n"), 0o644)
}
