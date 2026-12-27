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
	t   *testing.T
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
	// its crash helper would outlive it
	cmd.Env = append(os.Environ(), "MOZ_CRASHREPORTER_DISABLE=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	said, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// the whole process group: helpers left alone never end
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		time.Sleep(500 * time.Millisecond) // they let go of the profile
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
	f := &firefox{t: t}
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

// do sends one command. socket.call will not do: it ends the program when
// something fails, and would leave Firefox running.
func (f *firefox) do(method string, params map[string]any, result any) {
	f.t.Helper()
	f.ws.id++
	msg, err := json.Marshal(map[string]any{
		"id": f.ws.id, "method": method, "params": params,
	})
	if err == nil {
		err = f.ws.c.SetDeadline(time.Now().Add(time.Minute))
	}
	if err == nil {
		err = f.ws.write(msg)
	}
	var answer struct {
		ID             int
		Result         json.RawMessage
		Error, Message string
	}
	for err == nil && answer.ID != f.ws.id {
		var b []byte
		if b, err = f.ws.read(); err == nil {
			err = json.Unmarshal(b, &answer)
		}
	}
	if err == nil && answer.Error != "" {
		err = fmt.Errorf("%s: %s", answer.Error, answer.Message)
	}
	if err == nil {
		err = json.Unmarshal(answer.Result, result)
	}
	if err != nil {
		f.t.Fatalf("%s: %v", method, err)
	}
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
