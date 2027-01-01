//go:build !tinyweb && !android

package main

// scripts/make-update-key.sh when it is stopped, started twice, or makes a
// new spare, and scripts/try-update-keys.sh. All keys here are made up.

import (
	"crypto/ed25519"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

const (
	updateKeyName = "update.key"
	spareKeyName  = "gehoer-spare-update.key"
)

// keyMaker is a Mac with the scripts, and no keys yet.
type keyMaker struct {
	script
	make, try, folder string
}

func newKeyMaker(t *testing.T) keyMaker {
	t.Helper()
	k := keyMaker{script: newScript(t)}
	k.make = filepath.Join(k.repo, "scripts/make-update-key.sh")
	k.try = filepath.Join(k.repo, "scripts/try-update-keys.sh")
	k.write(k.make, read(t, "scripts/make-update-key.sh"), 0o755)
	k.write(k.try, read(t, "scripts/try-update-keys.sh"), 0o755)
	k.folder = filepath.Join(k.home,
		"Library/Application Support/Gehoer signing")
	return k
}

func (k keyMaker) public() []ed25519.PublicKey {
	k.t.Helper()
	keys, err := keysIn(filepath.Join(k.repo, updateKeysFile))
	if err != nil {
		k.t.Fatal(err)
	}
	return keys
}

// whole wants both keys there, and to be the two that the apps get.
func (k keyMaker) whole(what string) {
	k.t.Helper()
	public := k.public()
	if len(public) != 2 {
		k.t.Errorf("%s: %d keys in updatekeys.txt", what, len(public))
	}
	for _, name := range []string{updateKeyName, spareKeyName} {
		_, err := keyAmong(filepath.Join(k.folder, name), public)
		if err != nil {
			k.t.Errorf("%s: %s: %v", what, name, err)
		}
	}
	k.tidy(what)
}

// tidy wants nothing in the folder but keys.
func (k keyMaker) tidy(what string) {
	k.t.Helper()
	in, _ := os.ReadDir(k.folder)
	for _, f := range in {
		if !strings.HasSuffix(f.Name(), updateKeyName) {
			k.t.Errorf("%s: %s is left behind", what, f.Name())
		}
	}
	left := filepath.Join(k.repo, updateKeysFile+".new")
	if _, err := os.Stat(left); err == nil {
		k.t.Errorf("%s: %s is left behind", what, left)
	}
}

// refused wants a script to stop and say why.
func (k keyMaker) refused(why, path string, args ...string) {
	k.t.Helper()
	if said, err := k.run(path, args...); err == nil ||
		!strings.Contains(said, why) {
		k.t.Errorf("want %q: %v\n%s", why, err, said)
	}
}

func (k keyMaker) done(path string, args ...string) string {
	k.t.Helper()
	said, err := k.run(path, args...)
	if err != nil {
		k.t.Fatalf("%v: %v\n%s", args, err, said)
	}
	return said
}

// Started twice at once, from one clone or from two, only one makes keys,
// and nobody takes them away from it.
func TestMakeUpdateKeyTwiceAtOnce(t *testing.T) {
	t.Parallel()
	for _, clones := range []int{1, 2} {
		for range 6 {
			k := newKeyMaker(t)
			makers := []keyMaker{k, k}
			if clones == 2 {
				makers[1] = newKeyMaker(t)
				makers[1].home, makers[1].folder = k.home, k.folder
			}
			said, errs := make([]string, 2), make([]error, 2)
			var both sync.WaitGroup
			for i, m := range makers {
				both.Add(1)
				go func() {
					defer both.Done()
					said[i], errs[i] = m.run(m.make, "-copied-elsewhere")
				}()
			}
			both.Wait()
			made := 0
			for i, m := range makers {
				if errs[i] == nil {
					made++
					m.whole("made by one of two")
				} else if strings.Contains(said[i], "Made: ") {
					t.Errorf("it failed and says\n%s", said[i])
				}
			}
			if made != 1 {
				t.Errorf("%d clones: %d of two made keys\n%s\n%s", clones,
					made, said[0], said[1])
			}
			if t.Failed() {
				return
			}
		}
	}
}

// stopped runs the script and kills it, with no chance to tidy, when it has
// made that many keys.
func (k keyMaker) stopped(keys int) {
	k.t.Helper()
	// go's stand-in waits once the keys are made, and says so
	waits := filepath.Join(k.bin, "waits")
	slow := strings.Replace(asGo(k.t), "shift 2\n", fmt.Sprintf(
		"shift 2\nn=$(ls '%s' 2>/dev/null | grep -c update.key)\n"+
			"[ $n != %d ] || { : > '%s'; sleep 60; exit 1; }\n",
		k.folder, keys, waits), 1)
	k.write(filepath.Join(k.bin, "go"), slow, 0o755)
	cmd := k.command(k.make, "-copied-elsewhere")
	// with all it has started, which would else go on without it
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		k.t.Fatal(err)
	}
	for i := 0; ; i++ {
		if _, err := os.Stat(waits); err == nil {
			break
		}
		if i == 1000 {
			k.t.Error("it never came to where it is to be killed")
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Wait()
	k.write(filepath.Join(k.bin, "go"), asGo(k.t), 0o755)
}

// One that was killed leaves what it had begun. The next one says what to
// do, and when it is done makes the keys.
func TestMakeUpdateKeyKilled(t *testing.T) {
	t.Parallel()
	for keys := 1; keys <= 2; keys++ {
		k := newKeyMaker(t)
		k.stopped(keys)
		if n := len(k.public()); n != 0 {
			t.Fatalf("killed, and there are %d public keys", n)
		}
		lock := filepath.Join(k.folder, "being-made")
		k.refused("rm \""+lock+"\"", k.make, "-copied-elsewhere")
		if err := os.Remove(lock); err != nil {
			t.Fatal(err)
		}
		for range keys {
			k.refused("move it away", k.make, "-copied-elsewhere")
			left, _ := filepath.Glob(filepath.Join(k.folder, "*update.key"))
			if len(left) == 0 {
				t.Fatal("it took away what it did not make")
			}
			err := os.Rename(left[len(left)-1],
				filepath.Join(t.TempDir(), "old"))
			if err != nil {
				t.Fatal(err)
			}
		}
		k.done(k.make, "-copied-elsewhere")
		k.whole("after one that was killed")
	}
}

// A key that somebody else puts there at the last moment stays theirs.
func TestMakeUpdateKeyAnothersStays(t *testing.T) {
	t.Parallel()
	for _, name := range []string{updateKeyName, spareKeyName} {
		k := newKeyMaker(t)
		theirs := filepath.Join(k.folder, name)
		k.write(filepath.Join(k.bin, "go"), strings.Replace(asGo(t),
			"shift 2\n", fmt.Sprintf("shift 2\n[ \"$1 $2\" != "+
				"\"-new-update-key %[1]s\" ] || echo theirs > '%[1]s'\n",
				theirs), 1), 0o755)
		k.refused("file exists", k.make, "-copied-elsewhere")
		if got, _ := os.ReadFile(theirs); string(got) != "theirs\n" {
			t.Errorf("%s: another's key is now %q", name, got)
		}
		in, _ := os.ReadDir(k.folder)
		if len(in) != 1 || len(k.public()) != 0 {
			t.Errorf("%s: left behind: %v", name, in)
		}
	}
}

// Stopped softly, once or twice, wherever it is, it takes away what it had
// begun.
func TestMakeUpdateKeyStopped(t *testing.T) {
	t.Parallel()
	var all sync.WaitGroup
	for i := range 48 {
		all.Add(1)
		go func() {
			defer all.Done()
			k := newKeyMaker(t)
			time.Sleep(time.Duration(i%4) * 100 * time.Millisecond)
			cmd := k.command(k.make, "-copied-elsewhere")
			if err := cmd.Start(); err != nil {
				t.Error(err)
				return
			}
			time.Sleep(time.Duration(i) * 12 * time.Millisecond)
			_ = cmd.Process.Signal(syscall.SIGTERM)
			time.Sleep(3 * time.Millisecond)
			_ = cmd.Process.Signal(syscall.SIGINT)
			if cmd.Wait() == nil {
				k.whole("it was done before it was stopped")
				return
			}
			left, _ := filepath.Glob(filepath.Join(k.folder, "*"))
			if len(left) != 0 || len(k.public()) != 0 {
				t.Errorf("stopped after %d ms: left behind: %v", i*12, left)
			}
		}()
	}
	all.Wait()
}

// With an updatekeys.txt that can't be written nothing is made.
func TestMakeUpdateKeyCannotWrite(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes everywhere")
	}
	k := newKeyMaker(t)
	file := filepath.Join(k.repo, updateKeysFile)
	for path, mode := range map[string]os.FileMode{
		file: 0o444, filepath.Dir(file): 0o555} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		said, err := k.run(k.make, "-copied-elsewhere")
		if err == nil || strings.Contains(said, "Made: ") {
			t.Errorf("%s: %v\n%s", path, err, said)
		}
		if err := os.Chmod(path, info.Mode()); err != nil {
			t.Fatal(err)
		}
		if in, _ := os.ReadDir(k.folder); len(in) != 0 {
			t.Errorf("%s: left behind: %v", path, in)
		}
	}
	k.done(k.make, "-copied-elsewhere")
	k.whole("afterwards")
}

// The key in use is lost: the spare takes its place, and gets a new spare.
func TestMakeNewSpare(t *testing.T) {
	t.Parallel()
	k := newKeyMaker(t)
	spare := []string{"-new-spare", "-copied-elsewhere"}
	k.refused("There is no", k.make, spare...)
	k.done(k.make, "-copied-elsewhere")
	lost, kept := k.public()[0], k.public()[1]

	use := filepath.Join(k.folder, updateKeyName)
	if err := os.Rename(use, filepath.Join(t.TempDir(), "o")); err != nil {
		t.Fatal(err)
	}
	err := os.Rename(filepath.Join(k.folder, spareKeyName), use)
	if err != nil {
		t.Fatal(err)
	}
	k.refused("Take out the line", k.make, spare...)
	file := filepath.Join(k.repo, updateKeysFile)
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(text), "\n"), "\n")
	var left []string
	for _, line := range lines {
		if line == "" || line[0] == '#' || !publicOf(t, line).Equal(lost) {
			left = append(left, line)
		}
	}
	// without a line end: what is added must not land on the same line
	k.write(file, strings.Join(left, "\n"), 0o644)
	before, err := os.ReadFile(use)
	if err != nil {
		t.Fatal(err)
	}
	said := k.done(k.make, spare...)
	if strings.Contains(said, updateKeyName+"\nMade") {
		t.Errorf("it says that it made the one in use too:\n%s", said)
	}
	k.whole("a new spare")
	if after, err := os.ReadFile(use); err != nil ||
		string(after) != string(before) {
		t.Errorf("the key in use was changed: %v", err)
	}
	if public := k.public(); !public[0].Equal(kept) ||
		public[1].Equal(lost) {
		t.Error("the keys are not the old spare and a new one")
	}
	k.refused("There are 2 keys", k.make, spare...)
	k.whole("asked for once more")
}

// What was taken out of a copy is tried without a key being left anywhere.
func TestTryUpdateKeys(t *testing.T) {
	t.Parallel()
	k := newKeyMaker(t)
	out := t.TempDir()
	deep := filepath.Join(out, "Users/x/Gehoer signing")
	if err := os.MkdirAll(deep, 0o700); err != nil {
		t.Fatal(err)
	}
	k.refused("no keys in", k.try, out)
	k.done(k.make, "-copied-elsewhere")
	k.refused("0 of them", k.try, out)
	lay := func(as, name string) {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(k.folder, name))
		if err != nil {
			t.Fatal(err)
		}
		k.write(filepath.Join(deep, as), string(body), 0o600)
	}
	lay(updateKeyName, updateKeyName)
	k.refused("1 of them", k.try, out)
	lay(spareKeyName, updateKeyName)
	k.refused("another than the one on this Mac", k.try, out)
	lay(spareKeyName, spareKeyName)
	said := k.done(k.try, out)
	if strings.Count(said, "the same as on this Mac") != 2 {
		t.Errorf("it says\n%s", said)
	}
	for _, name := range []string{updateKeyName, spareKeyName} {
		body, _ := os.ReadFile(filepath.Join(deep, name))
		if strings.Contains(said, strings.Split(string(body), "\n")[1]) {
			t.Error("a key was shown")
		}
	}
	// the Mac's own keys are no copy, whatever way leads to them
	k.refused("no copy", k.try, k.folder)
	for folder := filepath.Dir(k.folder); len(folder) >= len(k.home); {
		k.refused("no copy", k.try, folder)
		folder = filepath.Dir(folder)
	}
	linked := t.TempDir()
	for _, name := range []string{updateKeyName, spareKeyName} {
		err := os.Link(filepath.Join(k.folder, name),
			filepath.Join(linked, name))
		if err != nil {
			t.Fatal(err)
		}
	}
	k.refused("no copy", k.try, linked)

	// a new Mac has nothing to compare with
	if err := os.Rename(k.folder, k.folder+" gone"); err != nil {
		t.Fatal(err)
	}
	k.done(k.try, out)
	strange, _ := aKey(t)
	body, err := os.ReadFile(strange)
	if err != nil {
		t.Fatal(err)
	}
	k.write(filepath.Join(deep, spareKeyName), string(body), 0o600)
	k.refused("does not work", k.try, out)

	git := exec.Command("git", "init", "-q", out)
	if said, err := git.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, said)
	}
	k.refused("lies in a git repository", k.try, out)
}

// A private key in the clone is nothing that `git add -A` takes.
func TestGitLeavesUpdateKeys(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := heim{t: t}
	h.write(filepath.Join(dir, ".gitignore"), read(t, ".gitignore"), 0o644)
	for _, name := range []string{updateKeyName, spareKeyName} {
		h.write(filepath.Join(dir, "RESTORED", name), "made up\n", 0o600)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"ls-files"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), updateKeyName) {
			t.Errorf("git %v: %v\n%s", args, err, out)
		}
	}
}
