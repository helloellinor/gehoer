//go:build darwin && !android && !tinyweb

package main

import (
	"bufio"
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

	"gehoer/internal/game"
)

// A newer version of the Mac app. Each start the app asks the site for the
// number of the newest (versjon-mac.txt: the number, then the zip's name,
// publish-test.sh); when it is higher than its own, the home screen shows
// «Ny versjon». A press fetches the zip, puts the new app in place of this
// one, and opens it. Fetched by the app itself, the new one carries no
// quarantine mark, so the Mac does not ask again whether to open it.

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

var (
	newerHave atomic.Bool
	newerBusy atomic.Bool
	newerURL  atomic.Value // string: the zip of the newer version
)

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
	p.NewerVersion = newerHave.Load
	p.NewerBusy = newerBusy.Load
	p.FetchNewer = func() {
		if newerBusy.Swap(true) {
			return
		}
		go func() {
			url := newerURL.Load().(string)
			if replaceApp(url) == nil {
				os.Exit(0) // the new one is open
			}
			// could not put it in place: the browser fetches it
			// instead. That failing too, nothing is left to try
			_ = exec.Command("open", url).Run()
			newerBusy.Store(false)
		}()
	}
	go func() {
		client := http.Client{Timeout: 6 * time.Second}
		for _, site := range newerSites {
			if tester() {
				// prøv/, as an address spells it
				site += "pr%C3%B8v/"
			}
			res, err := client.Get(site + "versjon-mac.txt")
			if err != nil {
				continue
			}
			sc := bufio.NewScanner(res.Body)
			var lines []string
			for sc.Scan() {
				lines = append(lines, strings.TrimSpace(sc.Text()))
			}
			res.Body.Close()
			if res.StatusCode != 200 || len(lines) < 2 {
				continue
			}
			newest, err := strconv.ParseInt(lines[0], 10, 64)
			if err != nil {
				continue
			}
			newerURL.Store(site + lines[1])
			newerHave.Store(newest > own)
			return
		}
	}()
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

// replaceApp fetches the zip at url, puts the app in it in place of this
// one, and opens the new one. The caller ends this one when it is done:
// os.Exit here would skip what is deferred, and leave the zip and the
// old app behind.
func replaceApp(url string) error {
	app := appBundle()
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
	if err := exec.Command("ditto", "-x", "-k", zip, tmp).Run(); err != nil {
		return err
	}
	found, _ := filepath.Glob(filepath.Join(tmp, "*.app"))
	if len(found) != 1 {
		return fmt.Errorf("no app in %s", url)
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
	tellSignIn(handSecrets(app, keychain{}))
	return exec.Command("open", "-n", app).Start()
}
