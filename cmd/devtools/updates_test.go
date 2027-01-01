//go:build !tinyweb && !android

package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gehoer/internal/files"
)

// The keys here are made by the tests, in folders that go away with them.

// aKey makes a key in a folder of its own: its file, and its public half.
func aKey(t *testing.T) (path string, public ed25519.PublicKey) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "update.key")
	line, err := newUpdateKey(path)
	if err != nil {
		t.Fatal(err)
	}
	return path, publicOf(t, line)
}

func publicOf(t *testing.T, line string) ed25519.PublicKey {
	t.Helper()
	public, err := base64.StdEncoding.DecodeString(line)
	if err != nil || len(public) != ed25519.PublicKeySize {
		t.Fatalf("%q is no public key: %v", line, err)
	}
	return public
}

// laidOut is a folder as publish-test.sh has it before it signs.
func laidOut(t *testing.T) (text string) {
	t.Helper()
	dir := t.TempDir()
	text = filepath.Join(dir, "versjon-mac.txt")
	for name, body := range map[string]string{
		"versjon-mac.txt": "200\nmac-200.zip\n", "mac-200.zip": "zip"} {
		err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	return text
}

func TestSignUpdate(t *testing.T) {
	key, public := aKey(t)
	strange, _ := aKey(t)
	_, spare := aKey(t)
	keys := []ed25519.PublicKey{spare, public}
	text := laidOut(t)
	const test, release = files.Test, files.Release
	if err := checkUpdate(text, keys, test); err == nil {
		t.Error("what is not signed is found right")
	}
	if err := signUpdate(text, strange, keys, test); err == nil {
		t.Error("signed with a key the app does not know")
	}
	if err := signUpdate(text, key, nil, test); err == nil {
		t.Error("signed, and the app has no keys")
	}
	if err := signUpdate(text, key, keys, ""); err == nil {
		t.Error("signed for nobody")
	}
	if err := signUpdate(text, key, keys, test); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, nil, test); err == nil {
		t.Error("found right by no keys")
	}
	if err := checkUpdate(text, keys, release); err == nil {
		t.Error("a test version is found right for all")
	}
	if err := signUpdate(text, key, keys, release); err != nil {
		t.Errorf("a test version can't be let out: %v", err)
	}
	zip := filepath.Join(filepath.Dir(text), "mac-200.zip")
	if err := os.WriteFile(zip, []byte("another"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, keys, release); err == nil {
		t.Error("another zip is found right")
	}
	if err := os.Remove(zip); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, keys, release); err == nil {
		t.Error("no zip is found right")
	}
	// a key that others can read is not used
	if err := os.Chmod(key, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := signUpdate(laidOut(t), key, keys, test); err == nil {
		t.Error("a key that all can read is used")
	}
}

func TestNewUpdateKeyKeepsTheOld(t *testing.T) {
	key, _ := aKey(t)
	before, err := os.ReadFile(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newUpdateKey(key); err == nil {
		t.Error("a key is made where there is one")
	}
	after, _ := os.ReadFile(key)
	if string(after) != string(before) {
		t.Error("the key was written over")
	}
	info, err := os.Stat(key)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the key's file: %v, %v", info.Mode(), err)
	}
}

// TestAsDevtools is no test: the scripts run it in devtools' place.
func TestAsDevtools(t *testing.T) {
	args := strings.Split(os.Getenv("AS_DEVTOOLS"), "\n")
	if len(args) < 2 {
		t.Skip("run by the tests of the scripts")
	}
	var u updates
	f := flag.NewFlagSet("devtools", flag.ContinueOnError)
	u.flags(f)
	var said strings.Builder
	err := f.Parse(args)
	if err == nil && !u.asked() {
		t.Fatalf("asked for %q", args)
	}
	if err == nil {
		err = u.run(&said)
	}
	if err == nil {
		err = os.WriteFile(os.Getenv("SAID"), []byte(said.String()), 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// asGo is a program in go's place: `go run ./cmd/devtools …` is
// TestAsDevtools above, in this very test's program.
func asGo(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return `#!/bin/sh
[ "$1 $2" = "run ./cmd/devtools" ] || exit 9
shift 2
SAID=$(mktemp) && export SAID
AS_DEVTOOLS=$(printf '%s\n' "$@") "` + self + `" \
	-test.run '^TestAsDevtools$' >&2 || exit 1
cat "$SAID"; rm -f "$SAID"
`
}

// script runs one of the scripts, or a piece of one, in a folder that has
// what it needs of the repository.
type script struct {
	t               *testing.T
	repo, bin, home string
}

const updateKeysFile = "internal/files/updatekeys.txt"

func newScript(t *testing.T) script {
	t.Helper()
	s := script{t: t, repo: t.TempDir(), bin: t.TempDir(),
		home: t.TempDir()}
	s.write(filepath.Join(s.bin, "go"), asGo(t), 0o755)
	// the spare's folder lies on a disk of its own
	s.write(filepath.Join(s.bin, "stat"), `#!/bin/sh
case "$3" in *stick*) echo 2 ;; *) echo 1 ;; esac
`, 0o755)
	s.write(filepath.Join(s.repo, updateKeysFile), "# none yet\n", 0o644)
	return s
}

func (s script) write(path, body string, mode os.FileMode) {
	s.t.Helper()
	heim{t: s.t}.write(path, body, mode)
}

func (s script) run(path string, args ...string) (string, error) {
	s.t.Helper()
	said, err := s.command(path, args...).CombinedOutput()
	return string(said), err
}

// command is a script, ready to be run.
func (s script) command(path string, args ...string) *exec.Cmd {
	cmd := exec.Command("sh", append([]string{path}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+s.home,
		"PATH="+s.bin+":"+os.Getenv("PATH"),
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(s.repo))
	return cmd
}

// The keys are made once, shown to nobody, and never where git takes them.
func TestMakeUpdateKey(t *testing.T) {
	t.Parallel()
	for _, beside := range []bool{false, true} {
		t.Run(fmt.Sprintf("beside %v", beside), func(t *testing.T) {
			t.Parallel()
			makeUpdateKey(t, beside)
		})
	}
}

// makeUpdateKey has the spare on a stick, or beside the one in use.
func makeUpdateKey(t *testing.T, beside bool) {
	s := newScript(t)
	path := filepath.Join(s.repo, "scripts/make-update-key.sh")
	s.write(path, read(t, "scripts/make-update-key.sh"), 0o755)
	stick := filepath.Join(t.TempDir(), "stick")
	plain := t.TempDir()
	if err := os.Mkdir(stick, 0o755); err != nil {
		t.Fatal(err)
	}
	keysFile := filepath.Join(s.repo, updateKeysFile)
	key := filepath.Join(s.home,
		"Library/Application Support/Gehoer signing/update.key")
	spare := filepath.Join(stick, "gehoer-spare-update.key")
	place := stick
	if beside {
		place = "-copied-elsewhere"
		spare = filepath.Join(filepath.Dir(key), filepath.Base(spare))
	}
	nothing := func(what string, args ...string) {
		t.Helper()
		before, _ := os.ReadFile(keysFile)
		said, err := s.run(path, args...)
		after, _ := os.ReadFile(keysFile)
		if err == nil || string(before) != string(after) {
			t.Errorf("%s: %v, and the keys are\n%s\n%s", what, err, after,
				said)
		}
	}
	none := func(what string) {
		t.Helper()
		for _, f := range []string{key, spare} {
			if _, err := os.Stat(f); err == nil {
				t.Errorf("%s, and there is a key in %s", what, f)
			}
		}
	}
	nothing("no folder")
	nothing("a slip of the pen", "-copied")
	s.write(keysFile, "# damaged\rnone\r", 0o644)
	nothing("a damaged file", place)
	none("a damaged file")
	s.write(keysFile, "# none yet\n", 0o644)
	nothing("a folder that is not there", filepath.Join(plain, "x"))
	nothing("the same disk", plain)
	none("refused")
	git := exec.Command("git", "init", "-q", s.home)
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	nothing("a home folder that git takes all of", place)
	none("git would take it")
	s.write(filepath.Join(s.home, ".gitignore"), "/Library\n", 0o644)
	s.write(spare, "one from before\n", 0o600)
	nothing("there is a spare", place)
	if body, err := os.ReadFile(spare); err != nil ||
		string(body) != "one from before\n" {
		t.Errorf("the spare from before is now %q, %v", body, err)
	}
	if err := os.Remove(spare); err != nil {
		t.Fatal(err)
	}
	none("there was a spare")

	said, err := s.run(path, place)
	if err != nil {
		t.Fatalf("%v\n%s", err, said)
	}
	lines, err := os.ReadFile(keysFile)
	if err != nil {
		t.Fatal(err)
	}
	var public []ed25519.PublicKey
	for line := range strings.Lines(string(lines)) {
		if line = strings.TrimSpace(line); line != "" && line[0] != '#' {
			public = append(public, publicOf(t, line))
		}
	}
	if len(public) != 2 {
		t.Fatalf("%d keys in\n%s", len(public), lines)
	}
	for i, f := range []string{key, spare} {
		private, err := readUpdateKey(f)
		if err != nil {
			t.Fatal(err)
		}
		if !public[i].Equal(private.Public()) {
			t.Errorf("%s is not key %d in the file", f, i)
		}
		for _, of := range []string{f, filepath.Dir(f)} {
			if info, err := os.Stat(of); err != nil ||
				of != stick && info.Mode()&0o077 != 0 {
				t.Errorf("others can read %s: %v %v", of, info.Mode(), err)
			}
		}
		text, _ := os.ReadFile(f)
		secret := strings.Split(string(text), "\n")[1]
		if strings.Contains(said+string(lines), secret) {
			t.Errorf("the private half of %s was shown", f)
		}
	}
	nothing("made already", place)
}

// publish-test.sh signs what it has laid out, when there are keys, and
// says so when there are none.
func TestPublishSigns(t *testing.T) {
	t.Parallel()
	whole := read(t, "scripts/publish-test.sh")
	_, set, ok := strings.Cut(whole, "\nUPDATE_KEYS=")
	set, _, ok2 := strings.Cut(set, "\n# the commit recorded as shipped")
	_, sign, ok3 := strings.Cut(whole, "\nif [ -n \"$SIGNS\" ]; then\n\tgo")
	sign, _, ok4 := strings.Cut(sign, "\nmb() {")
	if !ok || !ok2 || !ok3 || !ok4 {
		t.Fatal("publish-test.sh: where it signs is not found")
	}
	s := newScript(t)
	text := laidOut(t)
	path := filepath.Join(s.repo, "publish.sh")
	s.write(path, "set -e\ncd \"$(dirname \"$0\")\"\n"+
		"stop() { shift; echo \"$*\" >&2; exit 1; }\nOUT='"+
		filepath.Dir(text)+"'\nUPDATE_KEYS="+set+
		"\nif [ -n \"$SIGNS\" ]; then\n\tgo"+sign+"\necho laid out\n", 0o755)

	said, err := s.run(path)
	body, _ := os.ReadFile(text)
	if err != nil || !strings.Contains(said, "Signing is not set up") ||
		string(body) != "200\nmac-200.zip\n" {
		t.Errorf("no keys: %v\n%s\n%s", err, said, body)
	}
	home := filepath.Join(s.home,
		"Library/Application Support/Gehoer signing/update.key")
	if err := os.MkdirAll(filepath.Dir(home), 0o700); err != nil {
		t.Fatal(err)
	}
	other, _ := aKey(t)
	key, public := aKey(t)
	line := base64.StdEncoding.EncodeToString(public)
	for _, damaged := range []string{"# one\r" + line + "\r",
		"# one\r\n" + line + "\r\n", "# " + line + "\n", line[1:] + "\n",
		"\ufeff# none\n"} {
		s.write(filepath.Join(s.repo, updateKeysFile), damaged, 0o644)
		if said, err := s.run(path); err == nil ||
			!strings.Contains(said, "can't be read") {
			t.Errorf("%q: %v\n%s", damaged, err, said)
		}
	}
	s.write(filepath.Join(s.repo, updateKeysFile), "# one\n"+line+"\n",
		0o644)
	if said, err := s.run(path); err == nil ||
		strings.Contains(said, "laid out") {
		t.Errorf("the key is not there, and it goes on:\n%s", said)
	}
	if err := os.Rename(other, home); err != nil {
		t.Fatal(err)
	}
	if said, err := s.run(path); err == nil ||
		strings.Contains(said, "laid out") {
		t.Errorf("another key is there, and it goes on:\n%s", said)
	}
	if err := os.Rename(key, home); err != nil {
		t.Fatal(err)
	}
	if said, err := s.run(path); err != nil {
		t.Fatalf("%v\n%s", err, said)
	}
	err = checkUpdate(text, []ed25519.PublicKey{public}, files.Test)
	if err != nil {
		t.Error(err)
	}
}

// packSigned makes a build ready with those lines in updatekeys.txt, its
// zip signed by key as a test version, and lays it in the test place.
func (h heim) packSigned(build, keys, key string) (text string) {
	h.t.Helper()
	h.write(filepath.Join(h.repo, updateKeysFile), keys, 0o644)
	h.pack(build)
	side := filepath.Join(h.repo, "build/side")
	text = filepath.Join(side, "versjon-mac.txt")
	number, err := os.ReadFile(text)
	if err != nil {
		h.t.Fatal(err)
	}
	h.write(text, strings.TrimSpace(string(number))+"\nmac.zip\n", 0o644)
	h.write(filepath.Join(side, "mac.zip"), "the zip of "+build, 0o644)
	if key != "" {
		private, err := readUpdateKey(key)
		if err != nil {
			h.t.Fatal(err)
		}
		public, _ := private.Public().(ed25519.PublicKey)
		err = signUpdate(text, key, []ed25519.PublicKey{public},
			files.Test)
		if err != nil {
			h.t.Fatal(err)
		}
	}
	// the date of the rest of the build, which no other has (pack)
	info, err := os.Stat(filepath.Join(side, "utgaave.txt"))
	if err != nil {
		h.t.Fatal(err)
	}
	for _, f := range []string{text, filepath.Join(side, "mac.zip")} {
		err := os.Chtimes(f, info.ModTime(), info.ModTime())
		if err != nil {
			h.t.Fatal(err)
		}
	}
	h.run("", "publish.sh")
	return text
}

// refuses wants release.sh to stop and say why, with -n and without.
func (h heim) refuses(what, why string) {
	h.t.Helper()
	for _, args := range [][]string{{}, {"-n"}} {
		if said := h.says("refused", "release.sh", args...); !strings.
			Contains(said, why) {
			h.t.Errorf("%s %v: it says\n%s", what, args, said)
		}
	}
}

// The apps out there have the keys of the version they run. So it is those
// that a release is signed for, whatever is in the checkout.
func TestReleaseWantsItSigned(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.publish("one")
	if said := h.says("", "release.sh"); !strings.Contains(said,
		"Signing is not set up") {
		t.Errorf("no keys, and it says:\n%s", said)
	}
	h.marked("spel", "one")

	key, public := aKey(t)
	spare, spares := aKey(t)
	third, thirds := aKey(t)
	_, fourths := aKey(t)
	lines := func(keys ...ed25519.PublicKey) (text string) {
		for _, k := range keys {
			text += base64.StdEncoding.EncodeToString(k) + "\n"
		}
		return text
	}
	use := h.useKey
	out := func(folder string, channel files.Channel,
		keys ...ed25519.PublicKey) error {
		return checkUpdate(filepath.Join(h.home, "www/gehoer", folder,
			"versjon-mac.txt"), keys, channel)
	}
	both := lines(public, spares)

	h.packSigned("two", both, key)
	h.refuses("the key is not here", "is not here")
	use(key)
	h.packSigned("two", both, "")
	h.refuses("not signed", "not signed")
	h.packSigned("two", both, third)
	h.refuses("a stranger's", "not signed by us")
	h.packSigned("two", both, key)
	zip := filepath.Join(h.home, "www/gehoer/prøv/mac.zip")
	h.write(zip, "changed on heim", 0o644)
	h.refuses("a changed zip", "not the one that was signed")
	h.marked("spel", "one")
	h.packSigned("two", both, key)
	if said := h.says("", "release.sh"); !strings.Contains(said,
		"The Mac app is signed") {
		t.Errorf("signed, and it says:\n%s", said)
	}
	h.marked("spel", "two")
	if err := out("", files.Release, public); err != nil {
		t.Errorf("what is out, for all: %v", err)
	}
	if out("prøv", files.Release, public) == nil {
		t.Error("the test place has one that all would take")
	}

	// from here on the apps out there have the two keys
	h.packSigned("three", "# none\n", "")
	h.refuses("no keys any more", "has no keys")
	h.packSigned("three", "# in use\r"+lines(public), key)
	h.refuses("a damaged file", "can't be read")
	use(third)
	h.packSigned("three", lines(thirds, fourths), third)
	h.refuses("both keys are others", "still has 1.0.")
	h.marked("spel", "two")

	// the one in use is lost: signed with the spare, and with a new spare
	use(spare)
	h.packSigned("three", lines(spares, thirds), spare)
	h.run("", "release.sh")
	h.marked("spel", "three")
	if err := out("", files.Release, public, spares); err != nil {
		t.Errorf("signed with the spare: %v", err)
	}
	h.run("", "release.sh", "undo")
	h.marked("spel", "two")
	if err := out("", files.Release, public); err != nil {
		t.Errorf("put back: %v", err)
	}
}

// A clone that does not know what people have can't tell which keys the
// apps have, though it has the tags of others.
func TestReleaseWantsTheLastTag(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.git("tag", "-d", "slept-1.0.1")
	h.publish("one")
	h.refuses("no tag", "no tag for it")
	h.git("tag", "slept-1.0.2")
	h.refuses("another's tag", "tag slept-1.0.1 COMMIT")
	h.git("tag", "slept-1.0.1", "slept-1.0.2")

	mac := filepath.Join(h.home, "www/gehoer/versjon-mac.txt")
	h.write(mac, "<html>\n", 0o644)
	h.refuses("no number", "which version people have")
	h.write(mac, "1\n", 0o644)
	h.run("", "release.sh")
	h.marked("spel", "one")
}

// The tag is there before the files are: a release that was cut off, and
// may be out, is known to the next one. One that heim refuses leaves none.
func TestReleaseIsMarkedFirst(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.publish("one")
	tags := func() string { return h.git("tag", "-l", "slept-*") }
	before := tags()
	if h.says("", "release.sh", "-n"); tags() != before {
		t.Errorf("a dry run sets a tag:\n%s", tags())
	}

	// heim has another version than the site told of
	ssh := filepath.Join(h.bin, "ssh")
	body, err := os.ReadFile(ssh)
	if err != nil {
		t.Fatal(err)
	}
	whole := string(body)
	h.write(ssh, strings.Replace(whole, "\ncd \"$HEIM\"",
		"\nexit 9\ncd \"$HEIM\"", 1), 0o755)
	if h.says("another", "release.sh"); tags() != before {
		t.Errorf("heim refused it, and it has a tag:\n%s", tags())
	}

	// all is laid out, and then the line is cut
	h.write(ssh, strings.Replace(whole, "&& exec sh -c \"$*\"",
		"&& sh -c \"$*\"; exit 255", 1), 0o755)
	h.says("line", "release.sh")
	h.marked("spel", "one")
	if tags() == before {
		t.Error("it is out, and has no tag")
	}
	h.write(ssh, whole, 0o755)
	h.run("", "release.sh")
	h.publish("two")
	h.run("", "release.sh")
	h.marked("spel", "two")
}

// The tag is pushed when the release is out: that one and no other. If it
// can't be, or GitHub has it on another commit, that is said, and the
// release stands.
func TestReleasePushesItsTag(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.git("tag", "a-tag-of-my-own")
	newest := func() string {
		tags := strings.Fields(h.git("tag", "-l", "slept-*",
			"--sort=-creatordate"))
		return tags[0]
	}
	h.publish("one")
	h.run("", "release.sh", "-n")
	if got := h.pushed(); got != "" {
		t.Errorf("a dry run pushed %q", got)
	}
	if said := h.says("", "release.sh"); strings.Contains(said, "NOT") {
		t.Errorf("pushed, and it says:\n%s", said)
	}
	first := newest()
	if got := h.pushed(); got != first {
		t.Errorf("%q is pushed, want only %q", got, first)
	}

	// no way there: the release is out, and the next run pushes it
	h.publish("two")
	away := h.github() + ".away"
	if err := os.Rename(h.github(), away); err != nil {
		t.Fatal(err)
	}
	said := h.says("", "release.sh")
	second := newest()
	for _, want := range []string{"Released: Mac", "NOT on GitHub",
		"push origin refs/tags/" + second} {
		if !strings.Contains(said, want) {
			t.Errorf("not pushed, and it does not say %q:\n%s", want,
				said)
		}
	}
	h.marked("spel", "two")
	if err := os.Rename(away, h.github()); err != nil {
		t.Fatal(err)
	}
	h.run("", "release.sh")
	if got := h.pushed(); !strings.Contains(got, second) {
		t.Errorf("%q is pushed, and not %q", got, second)
	}

	// GitHub has the tag on another commit: it is not moved there
	h.git("--git-dir="+h.github(), "tag", "-f", second, first)
	if said := h.says("", "release.sh"); !strings.Contains(said,
		"NOT on GitHub") {
		t.Errorf("another commit has the tag, and it says:\n%s", said)
	}
	if h.git("--git-dir="+h.github(), "rev-parse", second) !=
		h.git("rev-parse", first) {
		t.Error("the tag was moved")
	}
}

// Not everyone has the last version. One who skipped some, or has one that
// was undone, must be given the next one too, or be left behind knowingly.
func TestReleaseIsForEveryVersion(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	var names [4]string
	var lines [4]string
	var publics [4]ed25519.PublicKey
	for i := range names {
		names[i], publics[i] = aKey(t)
		lines[i] = base64.StdEncoding.EncodeToString(publics[i]) + "\n"
	}
	release := func(build string, key int, keys string, args ...string) {
		t.Helper()
		h.packSigned(build, keys, names[key])
		h.useKey(names[key])
		h.run("", "release.sh", args...)
		h.marked("spel", build)
	}
	taken := func(key int) error {
		return checkUpdate(filepath.Join(h.home, "www/gehoer",
			"versjon-mac.txt"), publics[key:key+1], files.Release)
	}
	release("one", 0, lines[0]+lines[1])
	release("two", 1, lines[1]+lines[2])

	// those who have two know the third key; those who have one do not
	h.packSigned("three", lines[2]+lines[3], names[2])
	h.useKey(names[2])
	h.refuses("one was skipped", "still has 1.0.")
	// and the same when two is undone, and people have one again
	h.run("", "release.sh", "undo")
	h.packSigned("three", lines[0]+lines[3], names[0])
	h.useKey(names[0])
	h.refuses("two was undone", "still has 1.0.")
	h.marked("spel", "one")

	// the key that both know
	release("three", 1, lines[1]+lines[3])
	if err := taken(1); err != nil {
		t.Errorf("signed with the key that all know: %v", err)
	}

	// it is lost: those who have one can't be reached any more
	h.packSigned("four", lines[2]+lines[3], names[3])
	h.useKey(names[3])
	h.refuses("the common key is lost", "-leave-behind")
	said := h.says("", "release.sh", "-leave-behind")
	if !strings.Contains(said, "must fetch it anew") {
		t.Errorf("some are left behind, and it says:\n%s", said)
	}
	h.marked("spel", "four")
	if err := taken(3); err != nil {
		t.Errorf("signed with the new key: %v", err)
	}
	// a key that no version has is no way out
	stranger, _ := aKey(t)
	h.packSigned("five", lines[2]+lines[3], names[3])
	h.useKey(stranger)
	if said := h.says("stranger", "release.sh",
		"-leave-behind"); !strings.Contains(said, "not one that the apps") {
		t.Errorf("a stranger's key, and it says:\n%s", said)
	}
	h.marked("spel", "four")
}

// useKey lays the key in its place on this Mac.
func (h heim) useKey(from string) {
	h.t.Helper()
	body, err := os.ReadFile(from)
	if err != nil {
		h.t.Fatal(err)
	}
	h.write(filepath.Join(h.home, "Library/Application Support",
		"Gehoer signing/update.key"), string(body), 0o600)
}
