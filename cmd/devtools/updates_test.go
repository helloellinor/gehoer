//go:build !tinyweb && !android

package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
	if err := checkUpdate(text, keys); err == nil {
		t.Error("what is not signed is found right")
	}
	if err := signUpdate(text, strange, keys); err == nil {
		t.Error("signed with a key the app does not know")
	}
	if err := signUpdate(text, key, nil); err == nil {
		t.Error("signed, and the app has no keys")
	}
	if err := signUpdate(text, key, keys); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, nil); err == nil {
		t.Error("found right by no keys")
	}
	zip := filepath.Join(filepath.Dir(text), "mac-200.zip")
	if err := os.WriteFile(zip, []byte("another"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, keys); err == nil {
		t.Error("another zip is found right")
	}
	if err := os.Remove(zip); err != nil {
		t.Fatal(err)
	}
	if err := checkUpdate(text, keys); err == nil {
		t.Error("no zip is found right")
	}
	// a key that others can read is not used
	if err := os.Chmod(key, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := signUpdate(laidOut(t), key, keys); err == nil {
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

// TestAsDevtools is no test: the scripts run it in devtools' place, with
// the keys that a test has made for the app's.
func TestAsDevtools(t *testing.T) {
	args := strings.Split(os.Getenv("AS_DEVTOOLS"), "\n")
	if len(args) < 2 {
		t.Skip("run by the tests of the scripts")
	}
	var keys []ed25519.PublicKey
	for _, line := range strings.Fields(os.Getenv("TEST_KEYS")) {
		keys = append(keys, publicOf(t, line))
	}
	var err error
	switch {
	case args[0] == "-check-update" && len(args) == 2:
		err = checkUpdate(args[1], keys)
	case args[0] == "-update-key" && args[2] == "-sign-update":
		err = signUpdate(args[3], args[1], keys)
	case args[0] == "-new-update-key" && len(args) == 2:
		var line string
		if line, err = newUpdateKey(args[1]); err == nil {
			err = os.WriteFile(os.Getenv("SAID"), []byte(line+"\n"),
				0o600)
		}
	default:
		t.Fatalf("asked for %q", args)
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
	keys            string // for TEST_KEYS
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
	cmd := exec.Command("sh", append([]string{path}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+s.home, "TEST_KEYS="+s.keys,
		"PATH="+s.bin+":"+os.Getenv("PATH"),
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(s.repo))
	said, err := cmd.CombinedOutput()
	return string(said), err
}

// The keys are made once, shown to nobody, and never where git takes them.
func TestMakeUpdateKey(t *testing.T) {
	t.Parallel()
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
	nothing("a folder that is not there", filepath.Join(plain, "x"))
	nothing("the same disk", plain)
	none("refused")
	git := exec.Command("git", "init", "-q", s.home)
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	nothing("a home folder that git takes all of", stick)
	none("git would take it")
	s.write(filepath.Join(s.home, ".gitignore"), "/Library\n", 0o644)

	said, err := s.run(path, stick)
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
		text, _ := os.ReadFile(f)
		secret := strings.Split(string(text), "\n")[1]
		if strings.Contains(said+string(lines), secret) {
			t.Errorf("the private half of %s was shown", f)
		}
	}
	nothing("made already", stick)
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
	s.keys = base64.StdEncoding.EncodeToString(public)
	s.write(filepath.Join(s.repo, updateKeysFile), "# one\n"+s.keys+"\n",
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
	if err := checkUpdate(text, []ed25519.PublicKey{public}); err != nil {
		t.Error(err)
	}
}

// Once the apps have keys, a test version they would refuse is not let
// out. Before that release.sh says that signing is not set up.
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
	line := base64.StdEncoding.EncodeToString(public)
	h.write(filepath.Join(h.repo, updateKeysFile), line+"\n", 0o644)
	h.write(filepath.Join(h.bin, "go"), strings.Replace(asGo(t), "\n",
		"\nTEST_KEYS="+line+" && export TEST_KEYS\n", 1), 0o755)
	h.publish("two")
	h.run("not signed", "release.sh")
	h.run("not signed", "release.sh", "-n")
	h.marked("spel", "one")

	h.pack("two")
	side := filepath.Join(h.repo, "build/side")
	text := filepath.Join(side, "versjon-mac.txt")
	number, err := os.ReadFile(text)
	if err != nil {
		t.Fatal(err)
	}
	h.write(text, strings.TrimSpace(string(number))+"\nmac.zip\n", 0o644)
	h.write(filepath.Join(side, "mac.zip"), "the zip", 0o644)
	err = signUpdate(text, key, []ed25519.PublicKey{public})
	if err != nil {
		t.Fatal(err)
	}
	h.run("", "publish.sh")
	zip := filepath.Join(h.home, "www/gehoer/prøv/mac.zip")
	h.write(zip, "changed on heim", 0o644)
	h.run("not signed", "release.sh")
	h.marked("spel", "one")
	h.write(zip, "the zip", 0o644)
	if said := h.says("", "release.sh"); !strings.Contains(said,
		"The Mac app is signed") {
		t.Errorf("signed, and it says:\n%s", said)
	}
	h.marked("spel", "two")
	h.run("", "release.sh", "undo") // the one before had no signature
	h.marked("spel", "one")
}
