//go:build darwin && !android && !tinyweb

package main

import (
	"bytes"
	"crypto/ed25519"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gehoer/internal/files"
)

// A site with a new version, and a Mac with the old one. Nothing here
// opens a window or touches the keychain: the apps are scripts, and what
// would be opened is only noted.
type updateTest struct {
	t       *testing.T
	site    string // its folder
	address string
	u       updater
	cut     bool // the zip is cut off halfway
	started int
	byHand  [][]string
	given   string // the file the new app keeps the secrets in
}

func newUpdateTest(t *testing.T) *updateTest {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // for the caches
	accountServer = "http://127.0.0.1:1/"
	t.Cleanup(func() { accountServer = "" })
	x := &updateTest{t: t, site: t.TempDir(),
		given: filepath.Join(t.TempDir(), "given")}
	s := httptest.NewServer(http.HandlerFunc(x.serve))
	t.Cleanup(s.Close)
	x.address = s.URL + "/"
	x.u = updater{app: x.makeApp(t.TempDir(), 100, files.UpdateBundle),
		secrets: &memorySecrets{kept: map[string]string{
			secretSession: "the sign-in"}},
		start:  func(string) error { x.started++; return nil },
		byHand: func(s ...string) { x.byHand = append(x.byHand, s) }}
	return x
}

func (x *updateTest) serve(w http.ResponseWriter, r *http.Request) {
	body, err := os.ReadFile(filepath.Join(x.site, r.URL.Path))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if x.cut && strings.HasSuffix(r.URL.Path, ".zip") {
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		body = body[:len(body)/2]
	}
	_, _ = w.Write(body)
}

func (x *updateTest) must(err error) {
	x.t.Helper()
	if err != nil {
		x.t.Fatal(err)
	}
}

// makeApp is an app of that number, that keeps the secrets it is given.
func (x *updateTest) makeApp(dir string, number int, id string) string {
	x.t.Helper()
	app := filepath.Join(dir, "Gehør.app")
	x.must(os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755))
	plist, err := os.ReadFile("../../packaging/Info.plist")
	x.must(err)
	text := strings.Replace(string(plist), "<string>1</string>",
		fmt.Sprintf("<string>%d</string>", number), 1)
	text = strings.Replace(text, files.UpdateBundle, id, 1)
	x.must(os.WriteFile(filepath.Join(app, "Contents", "Info.plist"),
		[]byte(text), 0o644))
	x.must(os.WriteFile(filepath.Join(app, "Contents", "MacOS", "gehoer"),
		[]byte("#!/bin/sh\n# "+takeSecrets+"\ncat > '"+x.given+"'\n"),
		0o755))
	return app
}

// put lays an app out on the site, and gives its zip's name.
func (x *updateTest) put(number int, id string) (zip string) {
	x.t.Helper()
	zip = fmt.Sprintf("Gehoer-mac-1.0.%d.zip", number)
	app := x.makeApp(x.t.TempDir(), number, id)
	x.must(exec.Command("ditto", "-c", "-k", "--keepParent", app,
		filepath.Join(x.site, zip)).Run())
	return zip
}

func (x *updateTest) tell(text string) {
	x.t.Helper()
	x.must(os.WriteFile(filepath.Join(x.site, "versjon-mac.txt"),
		[]byte(text), 0o644))
}

// sign gives the text for a zip on the site, signed as number.
func (x *updateTest) sign(number int, zip string,
	key ed25519.PrivateKey) string {
	x.t.Helper()
	return x.signFor(files.Release, number, zip, key)
}

func (x *updateTest) signFor(c files.Channel, number int, zip string,
	key ed25519.PrivateKey) string {
	x.t.Helper()
	f, err := os.Open(filepath.Join(x.site, zip))
	x.must(err)
	defer f.Close()
	text, err := files.Update{Number: int64(number), Zip: zip}.Sign(f, key,
		c)
	x.must(err)
	return text
}

// update does what the app does: asks, and if there is a newer one fetches
// it. It gives the number of the app that is there afterwards.
func (x *updateTest) update() (number string, err error) {
	x.t.Helper()
	n, ok := askNewest(x.address, x.u.keys, follows()...)
	if ok && n.Number > 100 {
		err = x.u.replace(n)
	}
	out, perr := exec.Command("plutil", "-extract", "CFBundleVersion",
		"raw", filepath.Join(x.u.app, "Contents", "Info.plist")).Output()
	x.must(perr)
	return strings.TrimSpace(string(out)), err
}

// secretsGiven tells whether a new app was given the sign-in.
func (x *updateTest) secretsGiven() bool {
	text, _ := os.ReadFile(x.given)
	return bytes.Contains(text, []byte("the sign-in"))
}

func (x *updateTest) wantOld(what string) {
	x.t.Helper()
	number, _ := x.update()
	if number != "100" || x.started != 0 || x.secretsGiven() ||
		len(x.byHand) != 0 {
		x.t.Errorf("%s: the app is %s, %d started, sign-in given %v, "+
			"opened %q", what, number, x.started, x.secretsGiven(),
			x.byHand)
	}
}

func (x *updateTest) wantNew(what string) {
	x.t.Helper()
	number, err := x.update()
	if err != nil || number != "200" || x.started != 1 ||
		!x.secretsGiven() || len(x.byHand) != 0 {
		x.t.Errorf("%s: %v, the app is %s, %d started, sign-in given %v,"+
			" opened %q", what, err, number, x.started,
			x.secretsGiven(), x.byHand)
	}
}

func updateKeys(t *testing.T, n int) (keys []ed25519.PrivateKey,
	public []ed25519.PublicKey) {
	t.Helper()
	for range n {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		keys, public = append(keys, key), append(public, pub)
	}
	return keys, public
}

func TestUpdateSigned(t *testing.T) {
	for i, name := range []string{"the key in use", "the spare"} {
		x := newUpdateTest(t)
		keys, public := updateKeys(t, 2)
		x.u.keys = public
		x.tell(x.sign(200, x.put(200, files.UpdateBundle), keys[i]))
		x.wantNew(name)
	}
}

// Only the tester's app takes a test version, wherever it lies; and it
// takes what is let out as well.
func TestUpdateChannels(t *testing.T) {
	for _, c := range []files.Channel{files.Test, files.Release} {
		for _, isTester := range []bool{false, true} {
			x := newUpdateTest(t)
			if isTester {
				dir, err := os.UserConfigDir()
				x.must(err)
				x.must(os.MkdirAll(filepath.Join(dir, "gehoer"), 0o700))
				x.must(os.WriteFile(filepath.Join(dir, "gehoer",
					"prøv"), nil, 0o600))
			}
			keys, public := updateKeys(t, 1)
			x.u.keys = public
			x.tell(x.signFor(c, 200, x.put(200, files.UpdateBundle),
				keys[0]))
			what := fmt.Sprintf("a %s, tester %v", c, isTester)
			if c == files.Release || isTester {
				x.wantNew(what)
			} else {
				x.wantOld(what)
			}
		}
	}
}

// Whatever is wrong with it, the old app stays, nothing new is started or
// given the sign-in, and the browser is not sent after it.
func TestUpdateRefused(t *testing.T) {
	keys, public := updateKeys(t, 2)
	key, ours := keys[0], files.UpdateBundle
	line := func(text string, i int, to string) string {
		l := strings.Split(text, "\n")
		l[i] = to
		return strings.Join(l, "\n")
	}
	for name, lay := range map[string]func(x *updateTest) string{
		"a changed zip": func(x *updateTest) string {
			zip := x.put(200, ours)
			text := x.sign(200, zip, key)
			path := filepath.Join(x.site, zip)
			b, err := os.ReadFile(path)
			x.must(err)
			b[len(b)/2] ^= 1
			x.must(os.WriteFile(path, b, 0o644))
			return text
		},
		"another app in its place": func(x *updateTest) string {
			zip := x.put(200, ours)
			text := x.sign(200, zip, key)
			x.must(os.Rename(filepath.Join(x.site, x.put(300, ours)),
				filepath.Join(x.site, zip)))
			return text
		},
		"a changed number": func(x *updateTest) string {
			return line(x.sign(200, x.put(200, ours), key), 0, "201")
		},
		"an old zip as a newer one": func(x *updateTest) string {
			return line(x.sign(90, x.put(90, ours), key), 0, "200")
		},
		"an old zip with a newer one's name": func(x *updateTest) string {
			text := x.sign(200, x.put(200, ours), key)
			x.must(os.Rename(filepath.Join(x.site, x.put(90, ours)),
				filepath.Join(x.site, "Gehoer-mac-1.0.200.zip")))
			return text
		},
		"an old one as it was signed": func(x *updateTest) string {
			return x.sign(90, x.put(90, ours), key)
		},
		// what only a slip of ours could make
		"an old app signed as newer": func(x *updateTest) string {
			return x.sign(200, x.put(90, ours), key)
		},
		"another program, signed": func(x *updateTest) string {
			return x.sign(200, x.put(200, "local.another"), key)
		},
		"no signature": func(x *updateTest) string {
			return "200\n" + x.put(200, ours) + "\n"
		},
		"a missing line": func(x *updateTest) string {
			text := x.sign(200, x.put(200, ours), key)
			return strings.Join(strings.Split(text, "\n")[:3], "\n")
		},
		"a broken signature": func(x *updateTest) string {
			return line(x.sign(200, x.put(200, ours), key), 3, "AAAA")
		},
		"a stranger's signature": func(x *updateTest) string {
			strange, _ := updateKeys(x.t, 1)
			return x.sign(200, x.put(200, ours), strange[0])
		},
		"cut off halfway": func(x *updateTest) string {
			x.cut = true
			return x.sign(200, x.put(200, ours), key)
		},
		"half of it, told of as whole": func(x *updateTest) string {
			zip := x.put(200, ours)
			text := x.sign(200, zip, key)
			path := filepath.Join(x.site, zip)
			b, err := os.ReadFile(path)
			x.must(err)
			x.must(os.WriteFile(path, b[:len(b)/2], 0o644))
			return text
		},
		"no zip": func(x *updateTest) string {
			zip := x.put(200, ours)
			text := x.sign(200, zip, key)
			x.must(os.Remove(filepath.Join(x.site, zip)))
			return text
		},
	} {
		t.Run(name, func(t *testing.T) {
			x := newUpdateTest(t)
			x.u.keys = public
			x.tell(lay(x))
			x.wantOld(name)
		})
	}
}

// After a download that was cut off, the next try takes it.
func TestUpdateAgain(t *testing.T) {
	x := newUpdateTest(t)
	keys, public := updateKeys(t, 1)
	x.u.keys, x.cut = public, true
	x.tell(x.sign(200, x.put(200, files.UpdateBundle), keys[0]))
	x.wantOld("cut off")
	x.cut = false
	x.wantNew("again")
}

// Where the app may not replace itself, the zip that was checked is shown.
func TestUpdateByHand(t *testing.T) {
	x := newUpdateTest(t)
	keys, public := updateKeys(t, 1)
	x.u.keys = public
	zip := x.put(200, files.UpdateBundle)
	x.tell(x.sign(200, zip, keys[0]))
	folder := filepath.Dir(x.u.app)
	x.must(os.Chmod(folder, 0o555))
	defer func() { _ = os.Chmod(folder, 0o755) }()
	number, err := x.update()
	if err == nil || number != "100" || x.started != 0 || x.secretsGiven() {
		t.Errorf("%v, the app is %s", err, number)
	}
	if len(x.byHand) != 1 || len(x.byHand[0]) != 2 ||
		x.byHand[0][0] != "-R" {
		t.Fatalf("opened %q", x.byHand)
	}
	kept, err := os.ReadFile(x.byHand[0][1])
	x.must(err)
	whole, err := os.ReadFile(filepath.Join(x.site, zip))
	x.must(err)
	if !bytes.Equal(kept, whole) {
		t.Error("what is shown is not the zip that was checked")
	}
}

// The Macs that have an app from before the keys go on to the first signed
// one as they always have. From then on the app has the keys, and takes
// nothing else: not the unsigned, not a stranger's, not a test version.
func TestUpdateIntoTheKeys(t *testing.T) {
	x := newUpdateTest(t)
	keys, public := updateKeys(t, 2)
	strange, _ := updateKeys(t, 1)
	ours, started := files.UpdateBundle, 0
	step := func(what, text, want string, taken bool) {
		t.Helper()
		x.tell(text)
		x.must(os.RemoveAll(x.given))
		number, err := x.update()
		if taken {
			started++
		}
		if number != want || x.started != started ||
			x.secretsGiven() != taken || len(x.byHand) != 0 {
			t.Errorf("%s: %v, the app is %s, want %s; %d started, want %d,"+
				" sign-in given %v, opened %q", what, err, number, want,
				x.started, started, x.secretsGiven(), x.byHand)
		}
	}
	// 100 has no keys
	step("unsigned, as today", "150\n"+x.put(150, ours)+"\n", "150", true)
	step("the first signed", x.sign(200, x.put(200, ours), keys[0]), "200",
		true)
	x.u.keys = public // what 200 has in it
	step("unsigned", "300\n"+x.put(300, ours)+"\n", "200", false)
	step("a stranger's", x.sign(300, x.put(300, ours), strange[0]), "200",
		false)
	step("a test version", x.signFor(files.Test, 300, x.put(300, ours),
		keys[0]), "200", false)
	step("the next signed", x.sign(400, x.put(400, ours), keys[0]), "400",
		true)
	step("with the spare", x.sign(500, x.put(500, ours), keys[1]), "500",
		true)
}

// With no keys all is as before: signed or not it is taken, and what fails
// is left to the browser.
func TestUpdateWithoutKeys(t *testing.T) {
	keys, _ := updateKeys(t, 1)
	x := newUpdateTest(t)
	x.tell("200\n" + x.put(200, files.UpdateBundle) + "\n")
	x.wantNew("not signed")

	x = newUpdateTest(t)
	x.tell(x.sign(200, x.put(200, files.UpdateBundle), keys[0]))
	x.wantNew("signed")

	x = newUpdateTest(t)
	zip := x.put(200, files.UpdateBundle)
	x.tell("200\n" + zip + "\n")
	x.cut = true
	number, err := x.update()
	if err == nil || number != "100" || x.started != 0 ||
		len(x.byHand) != 1 || len(x.byHand[0]) != 1 ||
		x.byHand[0][0] != x.address+zip {
		t.Errorf("cut off: %v, the app is %s, opened %q", err, number,
			x.byHand)
	}
}
