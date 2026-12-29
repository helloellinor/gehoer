package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gehoer/internal/drill"
)

const (
	builtApp = "build/Gehør.app"
	builtAPK = "build/Gehoer.apk"
)

// command runs a program with more in its environment, for at most the time
// given, and tells the end of what it said when it fails.
func command(limit time.Duration, env []string, name string,
	args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), env...)
	// what it has started may hold on to its output
	c.WaitDelay = 5 * time.Second
	out, err := c.CombinedOutput()
	if ctx.Err() != nil {
		err = fmt.Errorf("not done in %v", limit)
	}
	if err != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		err = fmt.Errorf("%s: %w\n%s", strings.Join(append(
			[]string{name}, args...), " "), err, strings.Join(
			lines[max(0, len(lines)-25):], "\n"))
	}
	return string(out), err
}

func (b build) env() []string {
	trial := ""
	if b.trial() {
		trial = "1"
	}
	return []string{"GEHOER_NUMBER=" + strconv.Itoa(b.number),
		"GEHOER_DOMAIN=" + b.domain, "GEHOER_TRIAL=" + trial}
}

// asksRight fails when an app would ask for newer versions and is a trial,
// or the other way round. program is what it has the site's address in.
func (b build) asksRight(app string, program []byte) error {
	// the server it signs in to (scripts/accounts.sh) is on the same
	// domain, and a trial may have it
	program = bytes.ReplaceAll(program,
		[]byte("https://"+b.domain+"/gehoer-lagring/"), nil)
	asks := bytes.Contains(program, []byte(b.domain))
	switch {
	case asks && b.trial():
		return fmt.Errorf("the %s app is a trial, and would ask for "+
			"newer versions", app)
	case !asks && !b.trial():
		return fmt.Errorf("the %s app would never ask for newer "+
			"versions", app)
	}
	return nil
}

func (b build) buildMac() error {
	_, err := command(10*time.Minute, b.env(), "scripts/package-mac.sh")
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(builtApp, program))
	if err == nil {
		err = b.asksRight("Mac", data)
	}
	if v := macVersion(builtApp); err == nil && v != b.number {
		err = fmt.Errorf("the Mac app is 1.0.%d, not 1.0.%d", v,
			b.number)
	}
	return err
}

func (b build) buildAndroid() error {
	_, err := command(10*time.Minute, append(b.env(),
		"GEHOER_NO_INSTALL=1", "GEHOER_AUDIO_DEBUG="),
		"scripts/package-android.sh")
	if err != nil {
		return err
	}
	z, err := zip.OpenReader(builtAPK)
	if err != nil {
		return err
	}
	defer z.Close()
	f, err := z.Open("classes.dex")
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	return b.asksRight("Android", data)
}

// test runs the quick tests of what is remembered of the player.
func (b build) test() error {
	_, err := command(5*time.Minute, nil, "go", "test",
		"./internal/drill", "./internal/files")
	return err
}

// testMedals runs the test that an old save keeps its medals. With CI set
// the package leaves out its checks that need a window, which take long.
func (b build) testMedals() error {
	const name = "TestMedalsFromAnOldSave"
	out, err := command(5*time.Minute, []string{"CI=1"}, "go", "test",
		"-v", "-run", "^"+name+"$", "./internal/game")
	if err == nil && !strings.Contains(out, "--- PASS: "+name) {
		err = errors.New(name + " is not there any more")
	}
	return err
}

// startOnCopy starts the Mac app just built, hidden and muted, on a copy of
// what is saved on this Mac, and sees that it copies that aside.
func (b build) startOnCopy() error {
	home, err := os.MkdirTemp("", "gehoer-try")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	real, err := saves()
	if err != nil {
		return err
	}
	const support = "Library/Application Support/gehoer"
	dir := filepath.Join(home, support)
	hasSave := false
	if _, err := os.Stat(real); err == nil {
		if err := os.CopyFS(dir, os.DirFS(real)); err != nil {
			return err
		}
		_, err = os.Stat(filepath.Join(dir, "framgang.json"))
		hasSave = err == nil
	}
	for _, unknown := range drill.LeavesOut(dir) {
		fmt.Printf("WARNING: this commit does not know all that is "+
			"saved on the Mac, and leaves it out when it saves: "+
			"%s\nIt is copied first (go run ./cmd/try -copies).\n",
			unknown)
	}
	out, err := command(30*time.Second, []string{"HOME=" + home},
		filepath.Join(builtApp, program), "-check")
	if err != nil {
		return err
	}
	if !strings.Contains(out, "gehoer: it starts") {
		return errors.New("the Mac app ended before it had started")
	}
	all, err := drill.CopiesIn(dir).List()
	if err == nil && hasSave && len(all) == 0 {
		err = errors.New("the app did not copy what is saved")
	}
	return err
}
