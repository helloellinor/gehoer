//go:build !tinyweb && !android && !touch

package main

// A release or an undo that is cut off on heim, at every step of it, and
// what release.sh makes of it afterwards. It is slow, and the same with the
// touch layout, so it is run without.

import (
	"fmt"
	"hash/crc32"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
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
		"head", "cmp"} {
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
	note, begun := os.ReadFile(c.note())
	back := func() {
		if begun == nil {
			c.write(c.note(), string(note), 0o644)
		} else {
			_ = os.Remove(c.note()) // most often there is none
		}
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

// note is where the clone keeps the release it has not seen the end of.
func (c cuts) note() string {
	return filepath.Join(c.repo, ".git/gehoer-release")
}

// there tells if this is in heim's folder.
func (c cuts) there(name string) bool {
	_, err := os.Stat(filepath.Join(c.home, "www", name))
	return err == nil
}

// whole tells if what people have has its build's mark.
func (c cuts) whole() bool {
	marks, _ := filepath.Glob(filepath.Join(c.home, "www/gehoer/spel/v/*"))
	return len(marks) > 0
}

// copying tells if heim is as a release leaves it that has begun on the
// copy and not touched what people have.
func (c cuts) copying() bool {
	return c.whole() && (c.there("gehoer-forre.new") ||
		c.there("gehoer-forre.old") || !c.there("gehoer-forre"))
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

// undone undoes a release that was cut off, and wants people to have what
// they had before it. If it was never changed, undo is to say so, and the
// next one gives the version before that.
func (c cuts) undone(had, before string) {
	c.t.Helper()
	untouched := c.whole() && c.people() == had
	said, err := c.command("", "release.sh", "undo").CombinedOutput()
	c.want("undone", had)
	if !untouched {
		if err != nil {
			c.t.Errorf("undo: %v\n%s", err, said)
		}
		return
	}
	if err == nil || !strings.Contains(string(said), "nothing to undo") {
		c.t.Errorf("nothing was changed, and undo: %v\n%s", err, said)
	}
	c.at("", "undo")
	c.want("undone once more", before)
}

// Undone right after the cut, people have the version from before. So it is
// when heim never began, for the clone knows.
func TestReleaseCutAndUndone(t *testing.T) {
	c, one, two := threeOut(t)
	c.everyStep(func(string) { c.undone(two, one) })
	c.write(c.note(), "3 "+c.number("gehoer"), 0o644)
	c.undone(two, one)
}

// Another clone can undo it too, once heim has begun.
func TestReleaseCutAndUndoneElsewhere(t *testing.T) {
	c, one, two := threeOut(t)
	n := 0
	c.everyStep(func(string) {
		if c.whole() && !c.copying() {
			return
		}
		n++
		if err := os.Remove(c.note()); err != nil {
			c.t.Fatal(err)
		}
		c.undone(two, one)
	})
	if n < 8 {
		t.Errorf("only %d places", n)
	}
}

// An undo that finds nothing to undo can be cut off as well.
func TestUndoOfNothingCut(t *testing.T) {
	c, one, two := threeOut(t)
	n := 0
	c.everyStep(func(string) {
		if !c.copying() || c.people() != two {
			return // or three is out, and only .old is left to go
		}
		n++
		for step := 1; ; step++ {
			www, kept := filepath.Join(c.home, "www"), c.t.TempDir()
			copyOf(c.t, www, kept)
			note, err := os.ReadFile(c.note())
			if err != nil {
				c.t.Fatal(err)
			}
			c.write(c.steps+".told", "", 0o644)
			c.write(c.steps, "0\n", 0o644)
			c.write(c.steps+".cut", fmt.Sprintln(step), 0o644)
			said, _ := c.command("", "release.sh", "undo").CombinedOutput()
			c.write(c.steps+".cut", "", 0o644)
			if strings.Contains(string(said), "nothing to undo") {
				return // it came to the end
			}
			c.want("undo cut off", two)
			c.undone(two, one)
			if c.t.Failed() {
				told, _ := os.ReadFile(c.steps + ".told")
				c.t.Fatalf("undo cut off at step %d\n%s", step, told)
			}
			if err := os.RemoveAll(www); err != nil {
				c.t.Fatal(err)
			}
			copyOf(c.t, kept, www)
			c.write(c.note(), string(note), 0o644)
		}
	})
	if n < 3 {
		t.Errorf("only %d places", n)
	}
}

// number is the Mac app's in a folder on heim.
func (c cuts) number(folder string) string {
	c.t.Helper()
	body, err := os.ReadFile(filepath.Join(c.home, "www", folder,
		"versjon-mac.txt"))
	if err != nil {
		c.t.Fatal(err)
	}
	return strings.Split(string(body), "\n")[0]
}

// undo -n tells the Mac app's numbers, for the Android app's may be the
// same in both, and changes nothing.
func TestUndoTellsWhatItWouldDo(t *testing.T) {
	c, _, two := threeOut(t)
	for _, folder := range []string{"gehoer", "gehoer-forre"} {
		c.write(filepath.Join(c.home, "www", folder, "versjon.txt"),
			"7\n", 0o644)
	}
	has := c.people()
	out, back := "Out now: the Mac app 1.0."+c.number("gehoer")+"\n",
		"Would put back: the Mac app 1.0."+c.number("gehoer-forre")+"\n"
	said := c.says("", "release.sh", "undo", "-n")
	if !strings.Contains(said, out) || !strings.Contains(said, back) {
		t.Errorf("want %q and %q, it says\n%s", out, back, said)
	}
	c.want("only told", has)
	if has == two {
		t.Error("the Android number was not changed")
	}

	c.write(c.note(), "3 "+c.number("gehoer"), 0o644)
	said = c.says("", "release.sh", "undo", "-n")
	if !strings.Contains(said, "undo would stop") {
		t.Errorf("a release changed nothing, and it says\n%s", said)
	}
	if err := os.RemoveAll(filepath.Join(c.home,
		"www/gehoer/spel/v")); err != nil {
		t.Fatal(err)
	}
	said = c.says("", "release.sh", "undo", "-n")
	if !strings.Contains(said, "more than one version") ||
		!strings.Contains(said, back) {
		t.Errorf("a release was cut off, and it says\n%s", said)
	}
}

// A clone that is behind has an older release.sh, and stops. It is not
// stopped by anything else that is new in main.
func TestReleaseWantsTheNewestScript(t *testing.T) {
	c, _, two := threeOut(t)
	c.git("add", "-f", "scripts/release.sh")
	c.git("commit", "-q", "-m", "release.sh")
	c.git("push", "-q", "origin", "HEAD:refs/heads/main")
	c.git("checkout", "-q", "-b", "behind")
	c.git("commit", "-q", "--allow-empty", "-m", "something new")
	c.git("push", "-q", "origin", "HEAD:refs/heads/main")
	c.git("reset", "-q", "--hard", "HEAD~1")
	c.says("", "release.sh", "-n")

	body := read(t, "scripts/release.sh")
	c.write(filepath.Join(c.repo, "scripts/release.sh"),
		body+"# newer\n", 0o755)
	c.git("commit", "-q", "-am", "a newer release.sh")
	c.git("push", "-q", "-f", "origin", "HEAD:refs/heads/main")
	c.says("", "release.sh", "-n")
	c.git("reset", "-q", "--hard", "HEAD~1")
	c.refuses("behind", "newer release.sh in main")
	if said := c.says("behind", "release.sh", "undo"); !strings.
		Contains(said, "newer release.sh in main") {
		t.Errorf("undo says\n%s", said)
	}
	c.want("behind", two)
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

// A GitHub that takes the call and then says nothing does not hold up an
// undo.
func TestUndoWhenGitHubIsSilent(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no ssh to call with")
	}
	c, one, _ := threeOut(t)
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	called := make(chan net.Conn, 9)
	go func() {
		for {
			call, err := silent.Accept()
			if err != nil {
				return
			}
			called <- call // held, and never answered
		}
	}()
	defer silent.Close()
	c.git("remote", "set-url", "origin",
		"ssh://git@"+silent.Addr().String()+"/gehoer.git")
	fake := filepath.Join(c.bin, "ssh")
	body, err := os.ReadFile(fake)
	if err != nil {
		t.Fatal(err)
	}
	c.write(fake, strings.Replace(string(body), "\n", "\ncase \" $* \" in "+
		"*' heim '*) ;; *) exec '"+ssh+"' \"$@\" ;; esac\n", 1), 0o755)

	cmd := c.command("", "release.sh", "undo")
	said := &strings.Builder{}
	cmd.Stdout, cmd.Stderr = said, said
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	late := time.AfterFunc(45*time.Second, func() { _ = cmd.Process.Kill() })
	err = cmd.Wait()
	if !late.Stop() || err != nil {
		t.Errorf("undo waits for GitHub, or fails: %v\n%s", err, said)
	}
	if !strings.Contains(said.String(), "Could not ask GitHub") {
		t.Errorf("it says\n%s", said)
	}
	if len(called) == 0 {
		t.Error("GitHub was not called")
	}
	c.want("undone", one)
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
		end := fmt.Sprintf("'pkill -P %d; kill %[1]d'", other.Process.Pid)
		if err == nil || !strings.Contains(string(said), "still at work") ||
			!strings.Contains(string(said), end) {
			t.Errorf("%v: %v\n%s", args, err, said)
		}
		c.want("another is at work", two)
	}
	if now := c.git("tag", "-l"); now != tags {
		t.Errorf("it did nothing, and the tags are\n%s", now)
	}
	if _, err := os.Stat(c.note()); err == nil {
		t.Error("it did nothing, and is noted as begun")
	}
	// ended as it says there
	id := fmt.Sprint(other.Process.Pid)
	if out, err := exec.Command("sh", "-c", "ps -o etime= -p "+id+
		"; pgrep -lP "+id+"; pkill -P "+id+"; kill "+id+
		"; true").CombinedOutput(); err != nil ||
		!strings.Contains(string(out), "sleep") {
		t.Errorf("%v: %s", err, out)
	}
	stop()
	c.at("")
	c.marked("spel", "three")
}
