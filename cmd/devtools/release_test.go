//go:build !tinyweb && !android

package main

// How a version is laid out for people (scripts/release.sh, and the end of
// scripts/publish-test.sh), on a folder here in heim's place, and what a
// browser then gets and keeps by heim's rule for ?v= (docs/SERVING.md).

import (
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// heim is the server's folder, and the scripts' way to it.
type heim struct {
	t         *testing.T
	home, bin string
	repo      string // a repository with the scripts
}

// fakes stand before the real programs: nothing here reaches a server.
var fakes = map[string]string{
	// a command on heim runs in its folder here
	"ssh": `while [ "$1" != heim ]; do shift; done; shift
cd "$HEIM" && exec sh -c "$*"`,
	// a page of the site is its file
	"curl": `for u; do :; done
exec cat "$HEIM/www/gehoer/$(echo "${u#*/gehoer/}" |
	sed 's/pr%C3%B8v/prøv/')"`,
	// STOP=cut: heim stops while the game's files come. STOP=between: it
	// stops when only one of them is in place. The Mac's rsync starts a
	// second one by name (--server), which goes straight through
	"rsync": `case "$STOP $*" in
*" --server "*) ;;
"cut "*" gehoer/" | "cut "*":www/gehoer/prøv/")
	"$RSYNC" --bwlimit=300 "$@" & sleep 4; kill $!; wait; exit 20 ;;
"between "*" gehoer/")
	for to; do from=$last; last=$to; done
	cp "$from"spel/finger/index.js "$to"spel/finger/index.js
	exit 20 ;;
esac
exec "$RSYNC" "$@"`,
}

func newHeim(t *testing.T) heim {
	t.Helper()
	rsync, err := exec.LookPath("rsync")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("CI must have rsync:", err)
		}
		t.Skip("no rsync to lay a version out with")
	}
	h := heim{t, t.TempDir(), t.TempDir(), t.TempDir()}
	h.git("init", "-q")
	h.commit()
	h.git("tag", "slept-1.0.1") // people have a version already
	h.git("init", "-q", "--bare", h.github())
	h.git("remote", "add", "origin", h.github())
	h.write(filepath.Join(h.home, "www/gehoer/versjon-mac.txt"),
		"1\nmac.zip\n", 0o644)
	h.write(filepath.Join(h.bin, "go"), asGo(t), 0o755)
	for name, body := range fakes {
		h.write(filepath.Join(h.bin, name), "#!/bin/sh\n"+
			"HEIM='"+h.home+"' RSYNC='"+rsync+"'\n"+body+"\n", 0o755)
	}
	h.write(filepath.Join(h.repo, "scripts/release.sh"),
		read(t, "scripts/release.sh"), 0o755)
	// publish-test.sh from where it has built and looked over the files
	_, laying, ok := strings.Cut(read(t, "scripts/publish-test.sh"),
		"\n# to the test place ($PLACE, above).")
	if !ok {
		t.Fatal("publish-test.sh: where it lays the files out is not found")
	}
	h.write(filepath.Join(h.repo, "scripts/publish.sh"),
		"set -e\ncd \"$(dirname \"$0\")/..\"\n"+
			"PLACE=prøv OUT=build/side D=heim.test\n#"+laying, 0o755)
	return h
}

// github is the folder in GitHub's place, where the tags are pushed.
func (h heim) github() string { return filepath.Join(h.home, "github.git") }

// pushed is the tags there.
func (h heim) pushed() string {
	h.t.Helper()
	return strings.Join(strings.Fields(h.git("--git-dir="+h.github(),
		"tag", "-l")), " ")
}

// commit is the repository as it is now, and its hash. Each is of the day
// after the one before, for the newest release is found by that.
func (h heim) commit() string {
	h.t.Helper()
	keys := filepath.Join(h.repo, updateKeysFile)
	if _, err := os.Stat(keys); err == nil {
		h.git("add", "-f", updateKeysFile)
	}
	h.git("commit", "-q", "--allow-empty", "-m", "a build")
	return strings.TrimSpace(h.git("rev-parse", "HEAD"))
}

func (h heim) git(args ...string) string {
	h.t.Helper()
	count := exec.Command("git", "rev-list", "--count", "--all")
	count.Dir = h.repo
	before, _ := count.Output() // none before the first
	n, _ := strconv.Atoi(strings.TrimSpace(string(before)))
	when := time.Unix(1_700_000_000+int64(n)*86_400, 0).Format(
		time.RFC3339)
	cmd := exec.Command("git", args...)
	cmd.Dir = h.repo
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+when,
		"GIT_COMMITTER_DATE="+when, "GIT_AUTHOR_NAME=t",
		"GIT_AUTHOR_EMAIL=t@heim.test", "GIT_COMMITTER_NAME=t",
		"GIT_COMMITTER_EMAIL=t@heim.test",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(h.repo))
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.t.Fatalf("git %v: %v %s", args, err, out)
	}
	return string(out)
}

func (h heim) write(path, body string, mode os.FileMode) {
	h.t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		err = os.WriteFile(path, []byte(body), mode)
	}
	if err != nil {
		h.t.Fatal(err)
	}
}

// run runs a script, stopped on its way or not, and wants it to end so.
func (h heim) run(stop, script string, args ...string) {
	h.t.Helper()
	h.says(stop, script, args...)
}

// says is run, and gives what the script said.
func (h heim) says(stop, script string, args ...string) string {
	h.t.Helper()
	said, err := h.command(stop, script, args...).CombinedOutput()
	if (err != nil) != (stop != "") {
		h.t.Fatalf("%s %v, stop %q: %v\n%s", script, args, stop, err, said)
	}
	return string(said)
}

// command is a script, ready to be run.
func (h heim) command(stop, script string, args ...string) *exec.Cmd {
	cmd := exec.Command("sh", append([]string{
		filepath.Join(h.repo, "scripts", script)}, args...)...)
	cmd.Env = append(os.Environ(), "GEHOER_DOMAIN=heim.test", "STOP="+stop,
		"HOME="+h.home, "GEHOER_UPDATE_KEY=",
		"PATH="+h.bin+":"+os.Getenv("PATH"),
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(h.repo))
	return cmd
}

// publish lays a build out in the test place.
func (h heim) publish(build string) {
	h.t.Helper()
	h.pack(build)
	h.run("", "publish.sh")
	h.marked("prøv/spel", build)
}

// pack makes a build ready to be laid out.
func (h heim) pack(build string) {
	h.t.Helper()
	side := filepath.Join(h.repo, "build/side")
	if err := os.RemoveAll(side); err != nil {
		h.t.Fatal(err)
	}
	files := buildOf(h.t, build)
	// between index.js and index.wasm, and new, so that a cut comes there
	files["finger/index.pad-"+build] = strings.Repeat("-", 3<<20)
	files["v/"+build] = build
	for name, body := range files {
		switch name {
		case "/":
			name = "index.html"
		case "/sw-topp.js":
			name = "sw-topp.js"
		default:
			name = "spel/" + name
		}
		h.write(filepath.Join(side, name), body, 0o644)
	}
	sum := crc32.ChecksumIEEE([]byte(build))
	number := fmt.Sprint(sum)
	h.write(filepath.Join(side, "versjon.txt"), number+"\n", 0o644)
	h.write(filepath.Join(side, "versjon-mac.txt"), number+"\n", 0o644)
	commit := h.commit()
	h.write(filepath.Join(side, "utgaave.txt"), commit+"\n", 0o644)
	// a date of its own: of files alike in size and date rsync takes none
	sum = crc32.ChecksumIEEE([]byte(commit))
	built := time.Unix(1_700_000_000+int64(sum%1_000_000), 0)
	err := filepath.Walk(side, func(path string, _ os.FileInfo,
		err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(path, built, built)
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

// marked wants the builds a folder is marked as, in order: none, or one.
func (h heim) marked(folder string, builds ...string) {
	h.t.Helper()
	marks, _ := filepath.Glob(filepath.Join(h.home, "www/gehoer", folder,
		"v/*"))
	for i := range marks {
		marks[i] = filepath.Base(marks[i])
	}
	if strings.Join(marks, " ") != strings.Join(builds, " ") {
		h.t.Fatalf("%s is marked as %q, want %q", folder, marks, builds)
	}
}

// ServeHTTP answers as heim does.
func (h heim) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path
	if strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	www := filepath.Join(h.home, "www/gehoer")
	head := w.Header()
	head.Set("Cross-Origin-Opener-Policy", "same-origin")
	head.Set("Cross-Origin-Embedder-Policy", "require-corp")
	head.Set("Cache-Control", "no-cache")
	body, err := os.ReadFile(filepath.Join(www, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if build := r.URL.Query().Get("v"); build != "" {
		if _, err := os.Stat(filepath.Join(www, "spel/v", build)); err == nil {
			head.Set("Cache-Control", "public, max-age=604800, immutable")
		}
	}
	head.Set("ETag", fmt.Sprintf(`"%x"`, crc32.ChecksumIEEE(body)))
	http.ServeContent(w, r, name, time.Time{},
		strings.NewReader(string(body)))
}

// player is a browser that keeps no offline copy: what it has kept of the
// game is by heim's word alone.
func (h heim) player() visitor {
	h.t.Helper()
	s := httptest.NewUnstartedServer(h)
	s.Config.ErrorLog = nil
	s.StartTLS()
	h.t.Cleanup(func() {
		s.CloseClientConnections()
		s.Close()
	})
	v := visitor{startFirefox(h.t), h.t, &site{Server: s}}
	const none = `() => {
		ServiceWorkerContainer.prototype.register =
			() => Promise.reject(new Error("no offline copy in this test"));
	}`
	v.do("script.addPreloadScript", map[string]any{
		"functionDeclaration": none,
	}, &struct{}{})
	return v
}

// A test version cut off on its way is not marked as any build.
func TestPublishCutOff(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.publish("one")
	h.pack("two")
	h.run("cut", "publish.sh")
	h.marked("prøv/spel")
	h.run("", "publish.sh")
	h.marked("prøv/spel", "two")
}

// A trial whose apps have accounts stays in the test place, whichever way
// it is looked for, until everyone is to have them.
func TestAccountsAreNotReleased(t *testing.T) {
	t.Parallel()
	h := newHeim(t)
	h.publish("one")
	h.run("", "release.sh")
	h.pack("two")
	mark := filepath.Join(h.repo, "build/side/accounts.txt")
	h.write(mark, "Mac\n", 0o644)
	h.run("", "publish.sh")
	h.run("accounts", "release.sh")
	h.run("accounts", "release.sh", "-n")
	// what is left in the shell from making the trial lets nothing out
	left := filepath.Join(h.repo, "scripts/left.sh")
	h.write(left, "GEHOER_ACCOUNTS=1 exec sh "+
		"\"$(dirname \"$0\")/release.sh\"\n", 0o755)
	h.run("accounts", "left.sh")
	h.marked("spel", "one")

	// the site does not say so, but heim has it
	curl := filepath.Join(h.bin, "curl")
	body, err := os.ReadFile(curl)
	if err != nil {
		t.Fatal(err)
	}
	whole := string(body)
	h.write(curl, strings.Replace(whole, "\nfor u;",
		"\ncase \"$*\" in *accounts.txt) exit 22 ;; esac\nfor u;", 1),
		0o755)
	h.run("accounts", "release.sh")
	h.marked("spel", "one")
	h.write(curl, whole, 0o755)

	t.Run("for everyone", func(t *testing.T) {
		h.run("", "release.sh", "-with-accounts")
		h.marked("spel", "two")
	})
	h.publish("three") // without them, and the mark goes away
	h.run("", "release.sh")
	h.marked("spel", "three")
}

// An address is taken only when it ends in the path that publish-test.sh
// looks for in the apps: else a trial with it would not be marked.
func TestAccountAddresses(t *testing.T) {
	t.Parallel()
	for address, ok := range map[string]bool{
		"":                                      true,
		"1":                                     true,
		"http://127.0.0.1:8735/gehoer-lagring/": true,
		"https://heim.test/gehoer-lagring/":     true,
		"https://heim.test/":                    false,
		"https://heim.test/lagring/":            false,
		"https://heim.test/gehoer-lagring":      false,
		"http://127.0.0.1:8735/":                false,
		"0":                                     false,
	} {
		cmd := exec.Command("sh", "-c",
			`. ../../scripts/accounts.sh; echo "$STAMP"`)
		cmd.Env = append(os.Environ(), "GEHOER_DOMAIN=heim.test",
			"GEHOER_ACCOUNTS="+address, "STAMP=")
		stamp, err := cmd.Output()
		if (err == nil) != ok {
			t.Errorf("%q: %v, want it taken: %v", address, err, ok)
		}
		if marked := strings.Contains(string(stamp),
			"/gehoer-lagring/"); marked != (ok && address != "") {
			t.Errorf("%q gives %q", address, stamp)
		}
	}
}

// released is heim with build one let out and build two in the test place.
func released(t *testing.T) heim {
	t.Helper()
	if testing.Short() {
		t.Skip("opens Firefox")
	}
	t.Parallel()
	h := newHeim(t)
	h.publish("one")
	h.run("", "release.sh")
	h.marked("spel", "one")
	h.publish("two")
	h.marked("spel", "one")
	return h
}

// openMidway opens the game while its files are of two builds, and wants the
// browser to have been given both: the visit that must leave nothing behind.
func (v visitor) openMidway() {
	v.t.Helper()
	v.enter()
	v.press()
	v.until("files of two builds", `(async () => {
		const get = async (f) => (await fetch(f)).text();
		const page = document.querySelector(
			"meta[name=gehoer-versjon]").content;
		const js = await get("finger/index.js?v=" + page);
		const wasm = await get("finger/index.wasm?v=" + page);
		return js.includes('"two"') !== wasm.includes("two");
	})()`)
}

// A page opened while a release is laid out keeps nothing of the mix: the
// new game starts when all is there, and the old one if it is undone.
func TestReleaseSeenMidway(t *testing.T) {
	h := released(t)
	h.run("between", "release.sh")
	h.marked("spel")
	v := h.player()
	v.openMidway()
	h.run("", "release.sh")
	h.marked("spel", "two")
	v.enter()
	v.play("two")
}

// The one seen midway is undone, and then let out again.
func TestReleaseUndoneAndAgain(t *testing.T) {
	h := released(t)
	h.run("", "release.sh")
	h.marked("spel", "two")
	h.run("between", "release.sh", "undo")
	h.marked("spel")
	v := h.player()
	v.openMidway()
	h.run("", "release.sh", "undo")
	h.marked("spel", "one")
	v.enter()
	v.play("one")
	h.run("", "release.sh")
	h.marked("spel", "two")
	v.enter()
	v.play("two")
}

// A release cut off while the files come leaves the old game whole. It can
// be undone, with no waiting files left, and then run again.
func TestReleaseCutOff(t *testing.T) {
	h := released(t)
	h.run("cut", "release.sh")
	h.marked("spel")
	v := h.player()
	v.enter()
	v.play("one")
	h.run("", "release.sh", "undo")
	h.marked("spel", "one")
	h.noneWaiting()
	v.enter()
	v.play("one")
	h.run("", "release.sh")
	h.marked("spel", "two")
	v.enter()
	v.play("two")
}

// noneWaiting wants none of rsync's half-laid files left on heim.
func (h heim) noneWaiting() {
	h.t.Helper()
	err := filepath.Walk(filepath.Join(h.home, "www"),
		func(path string, _ os.FileInfo, err error) error {
			if strings.Contains(path, "~tmp~") {
				h.t.Error("left behind:", path)
			}
			return err
		})
	if err != nil {
		h.t.Error(err)
	}
}
