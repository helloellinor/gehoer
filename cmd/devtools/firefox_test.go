package main

// A headless, muted Firefox for the tests, spoken to by WebDriver BiDi.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// firefoxPrefs keep it silent and quiet, and let the page sound unasked.
const firefoxPrefs = `user_pref("media.volume_scale", "0.0");
user_pref("media.autoplay.default", 0);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("datareporting.policy.dataSubmissionEnabled", false);
user_pref("toolkit.telemetry.enabled", false);
user_pref("app.update.enabled", false);
user_pref("app.normandy.enabled", false);
user_pref("network.captive-portal-service.enabled", false);
user_pref("network.connectivity-service.enabled", false);
user_pref("services.settings.server", "data:,");
user_pref("remote.active-protocols", 1);
`

// firefox is one browser with one tab.
type firefox struct {
	ws  *socket
	tab string
}

// dialing guards addr, which dial reads.
var dialing sync.Mutex

// startFirefox starts one with a new profile, and ends it with the test.
func startFirefox(t *testing.T) *firefox {
	t.Helper()
	bin := "/Applications/Firefox.app/Contents/MacOS/firefox"
	if _, err := os.Stat(bin); err != nil {
		if bin, err = exec.LookPath("firefox"); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatal("CI must have Firefox:", err)
			}
			t.Skip("no Firefox to open the page in")
		}
	}
	profile := t.TempDir()
	err := os.WriteFile(profile+"/user.js", []byte(firefoxPrefs), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--headless", "--no-remote",
		"--profile", profile, "--remote-debugging-port", "0")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	said, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// the whole process group, its helpers too
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		time.Sleep(200 * time.Millisecond)
	})
	socketAt := make(chan string, 1)
	go func() {
		at := regexp.MustCompile(`BiDi listening on ws://(\S+)`)
		for lines := bufio.NewScanner(said); lines.Scan(); {
			if m := at.FindStringSubmatch(lines.Text()); m != nil {
				socketAt <- m[1]
			}
		}
	}()
	f := &firefox{}
	select {
	case at := <-socketAt:
		dialing.Lock()
		addr = at
		f.ws, err = dial("ws://" + at + "/session")
		dialing.Unlock()
	case <-time.After(time.Minute):
		t.Fatal("Firefox opened no port in a minute")
	}
	if err != nil {
		t.Fatal(err)
	}
	f.do("session.new", map[string]any{"capabilities": map[string]any{
		"alwaysMatch": map[string]any{"acceptInsecureCerts": true},
	}}, &struct{}{})
	var tree struct{ Contexts []struct{ Context string } }
	f.do("browsingContext.getTree", map[string]any{}, &tree)
	f.tab = tree.Contexts[0].Context
	return f
}

func (f *firefox) do(method string, params map[string]any, result any) {
	f.ws.call(method, params, result)
}

// open goes to url, and is back when its document is read.
func (f *firefox) open(url string) {
	f.do("browsingContext.navigate", map[string]any{
		"context": f.tab, "url": url, "wait": "interactive",
	}, &struct{}{})
}

// ask evaluates an expression in the page, awaits it, and reads it into v.
func (f *firefox) ask(t *testing.T, expression string, v any) {
	t.Helper()
	var r struct {
		Result           struct{ Value string }
		ExceptionDetails struct{ Text string }
	}
	f.do("script.evaluate", map[string]any{
		"expression": fmt.Sprintf(
			"(async () => JSON.stringify(await (%s)))()", expression),
		"target":       map[string]any{"context": f.tab},
		"awaitPromise": true, "userActivation": true,
	}, &r)
	if r.ExceptionDetails.Text != "" {
		t.Fatalf("%s: %s", expression, r.ExceptionDetails.Text)
	}
	err := json.NewDecoder(strings.NewReader(r.Result.Value)).Decode(v)
	if err != nil {
		t.Fatalf("%s: %q: %v", expression, r.Result.Value, err)
	}
}
