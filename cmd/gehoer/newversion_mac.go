//go:build darwin && !android && !tinyweb

package main

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"gehoer/internal/files"
	"gehoer/internal/game"
)

// A newer version of the Mac app. Each start the app asks the site for the
// number of the newest (versjon-mac.txt: the number, then the zip's name,
// publish-test.sh); when it is higher than its own, the home screen shows
// «Ny versjon». A press fetches the zip, puts the new app in place of this
// one, and opens it. Fetched by the app itself, the new one carries no
// quarantine mark, so the Mac does not ask again whether to open it.
//
// Once there are keys (internal/files/updatekeys.txt) the new version is
// signed, and nothing of it is used before it is found to be ours: neither
// unpacked, nor put in place, nor given the player's sign-in. When it is
// not, this app stays, and the browser is not asked to fetch it either
// (docs/UPDATES.md).

// domain is the site the app asks, baked in by package-mac.sh (-X) from
// GEHOER_DOMAIN. Without it (go run, or a build with no domain) the app
// asks no site.
var domain string

// newerSites are asked in turn, the first that answers: the domain, in
// the folder publish-test.sh and release.sh lay the files out in.
var newerSites = []string{
	"https://" + domain + "/ellinorlinnea/gehoer/",
}

// tester tells whether this Mac is the tester's: a file named «prøv»
// lies in the game's own folder. Her app follows the test version
// (…/gehoer/prøv/, publish-test.sh); everyone else's follows the
// one let out (release.sh).
func tester() bool {
	dir, err := os.UserConfigDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, "gehoer", "prøv"))
	return err == nil
}

// follows are the channels this app takes its new versions from: everyone
// only what was let out, and the tester what is tested too.
func follows() []files.Channel {
	if tester() {
		return []files.Channel{files.Test, files.Release}
	}
	return []files.Channel{files.Release}
}

var (
	newerHave atomic.Bool
	newerBusy atomic.Bool
	newerURL  atomic.Value // newer: the newer version, and where it is
)

type newer struct {
	files.Update
	url string
}

// updater puts a newer version in place of app. What it does to the Mac
// is set by a test, which opens nothing.
type updater struct {
	app     string              // the Gehør.app to replace
	keys    []ed25519.PublicKey // none: nothing is checked
	secrets secretStore
	start   func(app string) error // the new one
	byHand  func(open ...string)   // for what it could not do itself
}

// watchForUpdates asks the sites once, off the drawing, and hands the game
// what it needs to show and fetch the newer version, in p.
func watchForUpdates(p *game.Platform) {
	// the version is 1.0. and the build's number, which alone tells
	// the newer of two
	number := strings.TrimPrefix(game.Version, "1.0.")
	own, err := strconv.ParseInt(number, 10, 64)
	if err != nil || appBundle() == "" {
		return // not a built app (go run): nothing to replace
	}
	if domain == "" {
		return // built without a site: none to ask
	}
	keys, err := files.UpdateKeys()
	if err != nil {
		tellUpdate(err) // never without the check it was to make
		return
	}
	u := updater{app: appBundle(), keys: keys, secrets: keychain{},
		start: func(app string) error {
			return exec.Command("open", "-n", app).Start()
		},
		byHand: func(what ...string) {
			// that failing too, nothing is left to try
			_ = exec.Command("open", what...).Run()
		}}
	p.NewerVersion = newerHave.Load
	p.NewerBusy = newerBusy.Load
	p.FetchNewer = func() {
		if newerBusy.Swap(true) {
			return
		}
		go func() {
			err := u.replace(newerURL.Load().(newer))
			if err == nil {
				os.Exit(0) // the new one is open
			}
			if len(keys) > 0 {
				tellUpdate(err)
			}
			newerBusy.Store(false)
		}()
	}
	go func() {
		for _, site := range newerSites {
			if tester() {
				// prøv/, as an address spells it
				site += "pr%C3%B8v/"
			}
			newest, ok := askNewest(site, keys, follows()...)
			if !ok {
				continue
			}
			newerURL.Store(newest)
			newerHave.Store(newest.Number > own)
			return
		}
	}()
}

// askNewest asks a site for its newest version. One that should be signed
// and is not, is none.
func askNewest(site string, keys []ed25519.PublicKey,
	channels ...files.Channel) (n newer, ok bool) {
	client := http.Client{Timeout: 6 * time.Second}
	res, err := client.Get(site + "versjon-mac.txt")
	if err != nil {
		return n, false
	}
	text, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	res.Body.Close()
	if res.StatusCode != 200 || err != nil {
		return n, false
	}
	newest, err := files.ReadUpdate(string(text), keys, channels...)
	if err != nil {
		if len(keys) > 0 {
			tellUpdate(err)
		}
		return n, false
	}
	return newer{newest, site + newest.Zip}, true
}

func tellUpdate(err error) {
	rl.TraceLog(rl.LogWarning, "%s", fmt.Sprintf("GEHOER: update: %v", err))
}

// appBundle is the Gehør.app this program runs from, or "".
func appBundle() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	exe, _ = filepath.EvalSymlinks(exe)
	// …/X.app/Contents/MacOS/gehoer
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(app, ".app") {
		return ""
	}
	return app
}

// replace fetches n, puts the app in it in place of this one, and opens
// the new one. The caller ends this one when it is done: os.Exit here
// would skip what is deferred, and leave the zip and the old app behind.
//
// When it fails, the player is left to do it by hand. With no keys the
// browser fetches the zip. With keys it never does, for what it gets is
// not checked: only a zip that is found to be ours is shown, in Finder.
func (u updater) replace(n newer) (err error) {
	app, url := u.app, n.url
	hand := []string{url}
	if len(u.keys) > 0 {
		hand = nil
	}
	defer func() {
		if err != nil && hand != nil {
			u.byHand(hand...)
		}
	}()
	tmp, err := os.MkdirTemp("", "gehoer-ny")
	if err != nil {
		return err
	}
	keep := false // the old app is in tmp and could not be put back
	defer func() {
		if !keep {
			os.RemoveAll(tmp)
		}
	}()
	res, err := (&http.Client{Timeout: 5 * time.Minute}).Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	zip := filepath.Join(tmp, "ny.zip")
	f, err := os.Create(zip)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, res.Body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if len(u.keys) > 0 {
		if err := checkZip(n.Update, zip); err != nil {
			return err
		}
	}
	if err := exec.Command("ditto", "-x", "-k", zip, tmp).Run(); err != nil {
		return err
	}
	found, _ := filepath.Glob(filepath.Join(tmp, "*.app"))
	if len(found) != 1 {
		return fmt.Errorf("no app in %s", url)
	}
	if len(u.keys) > 0 {
		if err := checkApp(n.Update, found[0]); err != nil {
			return err
		}
		// it is ours: if it can't be put in place, the player can
		defer func() {
			if err != nil {
				hand = keepZip(n.Update, zip)
			}
		}()
	}
	// the old one aside, the new one in its place; back again if that fails
	old := filepath.Join(tmp, "gammal.app")
	if err := os.Rename(app, old); err != nil {
		return err
	}
	if err := os.Rename(found[0], app); err != nil {
		if back := os.Rename(old, app); back != nil {
			keep = true
			return fmt.Errorf("%w; the old app is left in %s: %v",
				err, old, back)
		}
		return err
	}
	// the player stays signed in (handover_mac.go)
	tellSignIn(handSecrets(app, u.secrets))
	return u.start(app)
}

func checkZip(n files.Update, path string) error {
	zip, err := os.Open(path)
	if err != nil {
		return err
	}
	defer zip.Close()
	return n.CheckZip(zip)
}

// checkApp wants the app to be the one that was signed for: Gehør, and of
// that number. An old one could else be signed for as a new one by a slip.
func checkApp(n files.Update, app string) error {
	if info, err := os.Lstat(app); err != nil || !info.IsDir() {
		return errors.New("what is in the zip is no app")
	}
	for key, want := range map[string]string{
		"CFBundleIdentifier": files.UpdateBundle,
		"CFBundleVersion":    strconv.FormatInt(n.Number, 10),
	} {
		got, err := exec.Command("plutil", "-extract", key, "raw",
			filepath.Join(app, "Contents", "Info.plist")).Output()
		if err != nil || strings.TrimSpace(string(got)) != want {
			return fmt.Errorf("the app in the zip has another %s", key)
		}
	}
	return nil
}

// keepZip keeps a zip that is checked, where the player can take it from,
// and gives what `open` needs to show it in Finder. In the caches: the Mac
// asks no leave for that folder, as it does for Downloads.
func keepZip(n files.Update, zip string) (show []string) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	to := filepath.Join(dir, files.UpdateBundle, filepath.Base(n.Zip))
	if os.MkdirAll(filepath.Dir(to), 0o700) != nil ||
		os.Rename(zip, to) != nil {
		return nil
	}
	return []string{"-R", to}
}
