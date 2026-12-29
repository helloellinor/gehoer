//go:build !tinyweb && !android

package main

// A release or an undo that is cut off on heim, at every step of it, and
// what release.sh makes of it afterwards.

import (
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// cutting stands before a program on heim. It counts the steps, and at the
// one in CUT heim stops: before it is done (CUT=3), or with half of the
// files in place, one half (3a) or the other (3b).
const cutting = `#!/bin/sh
me=${0##*/}
real() {
	PATH=${PATH#*:}
	[ "$me" != rsync ] || exec "$RSYNC" "$@"
	exec "$me" "$@"
}
case " $* " in *" --server "*) real "$@" ;; esac
read -r n < "$STEPS" # not with cat, which is one of these
n=$((n + 1))
echo $n > "$STEPS"
echo "$me $*" >> "$STEPS.told"
case $CUT in
$n) ;;
${n}a) [ "$me" != rsync ] || "$RSYNC" --exclude='*.wasm' \
	--exclude='*.txt' "$@" ;;
${n}b) [ "$me" != rsync ] || "$RSYNC" --exclude='*.js' \
	--exclude='*.html' "$@" ;;
*) real "$@" ;;
esac
kill -9 $ONHEIM
exit 1
`

// cuts is heim where any step can be the last one.
type cuts struct {
	heim
	steps string
}

func newCuts(t *testing.T) cuts {
	t.Helper()
	c := cuts{newHeim(t), filepath.Join(t.TempDir(), "steps")}
	rsync, err := exec.LookPath("rsync")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(c.home, "cutting")
	for _, name := range []string{"rm", "find", "rsync", "mv", "ls", "cat",
		"head", "touch"} {
		c.write(filepath.Join(dir, name), cutting, 0o755)
	}
	// only what runs on heim is cut
	c.write(filepath.Join(c.bin, "ssh"), `#!/bin/sh
while [ "$1" != heim ]; do shift; done; shift
[ -f '`+c.steps+`' ] || echo 0 > '`+c.steps+`'
export CUT="$(cat '`+c.steps+`.cut' 2>/dev/null)"
export STEPS='`+c.steps+`' RSYNC='`+rsync+`' ONHEIM=$$
export PATH='`+dir+`':"$PATH"
cd '`+c.home+`' && exec sh -c "$*"
`, 0o755)
	return c
}

// at runs release.sh and cuts it off at that step, or not at all if it is
// empty. It tells if there was such a step.
func (c cuts) at(step string, args ...string) bool {
	c.t.Helper()
	c.write(c.steps, "0\n", 0o644)
	c.write(c.steps+".cut", step+"\n", 0o644)
	stop := ""
	if step != "" {
		stop = "cut"
	}
	cmd := c.command(stop, "release.sh", args...)
	said, err := cmd.CombinedOutput()
	if step == "" && err != nil {
		c.t.Fatalf("release.sh %v: %v\n%s", args, err, said)
	}
	if err != nil && !strings.Contains(string(said), "Run it again") {
		c.t.Errorf("release.sh %v, cut off, says only\n%s", args, said)
	}
	c.write(c.steps+".cut", "", 0o644)
	return err != nil
}

// everyStep calls try for each place where release.sh with these arguments
// can be cut off, on heim as it is now, and puts heim back between them.
func (c cuts) everyStep(try func(step string), args ...string) {
	c.t.Helper()
	www, kept := filepath.Join(c.home, "www"), c.t.TempDir()
	copyOf(c.t, www, kept)
	back := func() {
		if err := os.RemoveAll(www); err != nil {
			c.t.Fatal(err)
		}
		copyOf(c.t, kept, www)
	}
	n := 0
	for step := 1; ; step++ {
		if !c.at(fmt.Sprint(step), args...) {
			back()
			break
		}
		n++
		halves := []string{""}
		told, _ := os.ReadFile(c.steps + ".told")
		lines := strings.Split(strings.TrimSpace(string(told)), "\n")
		if strings.HasPrefix(lines[len(lines)-1], "rsync ") {
			halves = []string{"", "a", "b"}
		}
		for _, half := range halves {
			back()
			at := fmt.Sprint(step) + half
			c.at(at, args...)
			try(at)
			if c.t.Failed() {
				c.t.Fatalf("release.sh %v cut off at step %s: %s",
					args, at, lines[len(lines)-1])
			}
		}
		back()
	}
	if n < 5 {
		c.t.Fatalf("release.sh %v has %d steps to cut", args, n)
	}
}

// copyOf copies a folder with its dates.
func copyOf(t *testing.T, from, to string) {
	t.Helper()
	if err := os.MkdirAll(to, 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("cp", "-Rp", from+"/.", to).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// people is every file that people have, by name and what is in it.
func (c cuts) people() string {
	c.t.Helper()
	root := filepath.Join(c.home, "www/gehoer")
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo,
		err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "prøv" {
				return filepath.SkipDir
			}
			return nil
		}
		body, err := os.ReadFile(path)
		name, _ := filepath.Rel(root, path)
		files = append(files, fmt.Sprintf("%s %d %x", name, len(body),
			crc32.ChecksumIEEE(body)))
		return err
	})
	if err != nil {
		c.t.Fatal(err)
	}
	sort.Strings(files)
	return strings.Join(files, "\n")
}

// want wants people to have exactly these files.
func (c cuts) want(what, files string) {
	c.t.Helper()
	if has := c.people(); has != files {
		c.t.Errorf("%s: people have\n%s\nwant\n%s", what, has, files)
	}
}

// threeOut is heim where one and then two were released, and three is in
// the test place. It gives what people had of each.
func threeOut(t *testing.T) (c cuts, one, two string) {
	t.Helper()
	t.Parallel()
	c = newCuts(t)
	c.publish("one")
	c.at("")
	one = c.people()
	c.publish("two")
	c.at("")
	two = c.people()
	c.publish("three")
	if one == two {
		t.Fatal("one and two are alike")
	}
	return c, one, two
}

// Cut off anywhere and run again, a release can be undone, and people have
// the whole version from before.
func TestReleaseCutAgainAndUndone(t *testing.T) {
	c, _, two := threeOut(t)
	c.everyStep(func(string) {
		c.at("")
		c.marked("spel", "three")
		c.at("", "undo")
		c.want("undone", two)
	})
}

// Cut off twice, at the same step or at the last, it is no different.
func TestReleaseCutTwice(t *testing.T) {
	c, _, two := threeOut(t)
	c.everyStep(func(step string) {
		c.at(step)
		c.at("")
		c.at("", "undo")
		c.want("undone", two)
	})
}

// The line is cut when all is done, and nobody was told. Run again, it is
// the version from before that is kept.
func TestReleaseAgainWhenOut(t *testing.T) {
	c, _, two := threeOut(t)
	c.at("")
	c.at("")
	c.marked("spel", "three")
	c.at("", "undo")
	c.want("undone", two)
}

// Undone right after the cut, people have the version from before: it is put
// back, or it was never changed, and then the undo says so. If heim had not
// begun, it is two that is undone, and release.sh has said to run it again.
func TestReleaseCutAndUndone(t *testing.T) {
	c, one, two := threeOut(t)
	c.everyStep(func(string) {
		whole := c.people() == two
		kept, _ := os.ReadFile(filepath.Join(c.home,
			"www/gehoer-forre/spel/v/one"))
		_, err := os.Stat(filepath.Join(c.home, "www/gehoer-forre.part"))
		if whole && len(kept) > 0 && err != nil {
			c.at("", "undo")
			c.want("two undone", one)
			return
		}
		said, err := c.command("", "release.sh", "undo").CombinedOutput()
		if err != nil && (!whole ||
			!strings.Contains(string(said), "nothing to undo")) {
			c.t.Errorf("undo: %v\n%s", err, said)
		}
		c.want("undone", two)
	})
}

// An undo that was cut off can be run again, or the release can.
func TestUndoCut(t *testing.T) {
	c, _, two := threeOut(t)
	c.at("")
	c.everyStep(func(string) {
		c.at("", "undo")
		c.want("undone", two)
		c.at("")
		c.marked("spel", "three")
		c.at("", "undo")
		c.want("undone again", two)
	}, "undo")
	c.everyStep(func(string) {
		c.at("")
		c.marked("spel", "three")
		c.at("", "undo")
		c.want("released and undone", two)
	}, "undo")
}

// A release that was cut off and given up leaves nothing that the next one
// is fooled by. Undo gives what people last had whole, and the one after
// that is kept anew.
func TestReleaseCutAndGivenUp(t *testing.T) {
	c, _, two := threeOut(t)
	test := filepath.Join(c.home, "www/gehoer/prøv")
	three := t.TempDir()
	copyOf(t, test, three)
	c.publish("four")
	four := t.TempDir()
	copyOf(t, test, four)
	c.publish("five")
	five := t.TempDir()
	copyOf(t, test, five)
	place := func(build string) {
		if err := os.RemoveAll(test); err != nil {
			t.Fatal(err)
		}
		copyOf(t, build, test)
	}
	place(three)
	c.everyStep(func(string) {
		before := two
		if marks, _ := filepath.Glob(filepath.Join(c.home,
			"www/gehoer/spel/v/three")); len(marks) > 0 {
			before = c.people() // all of it was out
		}
		place(four)
		c.at("")
		out := c.people()
		c.at("", "undo")
		c.want("four undone", before)
		c.at("")
		c.want("four again", out)
		place(five)
		c.at("")
		c.marked("spel", "five")
		c.at("", "undo")
		c.want("five undone", out)
	})
}

// While one that lost its line is still at work on heim, another does
// nothing. A number left by one that is gone stops nobody.
func TestReleaseWaitsForTheOther(t *testing.T) {
	c, _, two := threeOut(t)
	other := exec.Command("sh", "-c", "sleep 60; : gehoer-forre")
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop := func() {
		if !stopped {
			stopped = true
			_ = other.Process.Kill()
			_ = other.Wait()
		}
	}
	t.Cleanup(stop)
	c.write(filepath.Join(c.home, "www/gehoer-forre.pid"),
		fmt.Sprintln(other.Process.Pid), 0o644)
	tags := c.git("tag", "-l")
	for _, args := range [][]string{nil, {"undo"}} {
		said, err := c.command("", "release.sh", args...).CombinedOutput()
		if err == nil || !strings.Contains(string(said), "still at work") {
			t.Errorf("%v: %v\n%s", args, err, said)
		}
		c.want("another is at work", two)
	}
	if now := c.git("tag", "-l"); now != tags {
		t.Errorf("it did nothing, and the tags are\n%s", now)
	}
	stop()
	c.at("")
	c.marked("spel", "three")
}
