package main

// The server is killed (kill -9) while it saves and merges, as the watch
// where it runs may do at any moment. It is this test's own program, run
// once more as a server, on a folder and a port of its own.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const killedIn = "GEHOER_TEST_KILLED_IN"

// TestServerToKill is no test: it is the server that TestKilled runs.
func TestServerToKill(t *testing.T) {
	dir := os.Getenv(killedIn)
	if dir == "" {
		t.Skip("run by TestKilled")
	}
	s, err := newServer(dir, testDomain)
	if err != nil {
		t.Fatal(err)
	}
	s.merge = true
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("\nat", l.Addr())
	t.Fatal(serverFor("", s).Serve(l))
}

// runToKill starts the server, and gives its address and how to kill it.
func runToKill(t *testing.T, dir string) (at string, kill func()) {
	t.Helper()
	at, _, kill = runServer(t, dir)
	return at, kill
}

// runServer is runToKill, and gives the server's process id too.
func runServer(t *testing.T, dir string, env ...string) (at string,
	pid int, kill func()) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestServerToKill$",
		"-test.timeout=10m")
	cmd.Env = append(append(os.Environ(), killedIn+"="+dir), env...)
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	kill = sync.OnceFunc(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait() // it was killed, and says so
	})
	t.Cleanup(kill)
	lines := bufio.NewScanner(out)
	for lines.Scan() {
		if a, ok := strings.CutPrefix(lines.Text(), "at "); ok {
			return a, cmd.Process.Pid, kill
		}
	}
	t.Fatal("the server never came up")
	return "", 0, nil
}

// Whatever it was in the middle of, what is kept is whole, has all that any
// device was told is kept, and the next upload goes through.
func TestKilled(t *testing.T) {
	x, first := newMerger(t)
	killedOverAndOver(t, x, first, 12, func() (string, func()) {
		return runToKill(t, x.s.dir)
	})
}

// killedOverAndOver starts a server on x's folder, and stops it while
// three devices send what they have, kills times.
func killedOverAndOver(t *testing.T, x tester, first string, kills int,
	start func() (at string, stop func())) {
	t.Helper()
	const devices = 3
	account := x.accountOf(first)
	sessions := []string{first}
	for range devices - 1 {
		sessions = append(sessions, x.oneMore(first))
	}
	logs := make([]strings.Builder, devices)
	taken := make([][]byte, devices) // what the server said it had
	lines, merges := 0, 0
	for kill := range kills {
		at, stop := start()
		var all sync.WaitGroup
		for d := range devices {
			for range 200 {
				lines++
				fmt.Fprintf(&logs[d], `{"time":"2026-12-01T10:00:00Z",`+
					`"shape":7,"chosen":7,"device":%d,"n":%d}`+"\n",
					d, lines)
			}
			all.Go(func() {
				from := fmt.Sprintf("192.0.2.%d", d)
				for i := 0; ; i++ {
					fmt.Fprintf(&logs[d], `{"time":`+
						`"2026-12-02T10:00:00Z","shape":7,"chosen":7,`+
						`"device":%d,"n":"%d-%d"}`+"\n", d, kill, i)
					n := strings.Count(logs[d].String(), "\n")
					body, err := json.Marshal(map[string]any{
						"versjon": 1, "filer": map[string]string{
							progressKey: fmt.Sprintf(`{"xp":%d}`, n*10),
							answersKey:  logs[d].String()}})
					if err != nil {
						t.Error(err)
						return
					}
					r, err := http.NewRequest("PUT", "http://"+at+
						"/gehoer-lagring/framgang",
						bytes.NewReader(body))
					if err != nil {
						t.Error(err)
						return
					}
					r.Header.Set("Authorization",
						"Bearer "+sessions[d])
					r.Header.Set("X-Forwarded-For", from)
					res, err := http.DefaultClient.Do(r)
					if err != nil {
						return // killed
					}
					_ = res.Body.Close()
					if res.StatusCode == 200 || res.StatusCode == 204 {
						taken[d] = body
					}
				}
			})
		}
		time.Sleep(time.Duration(5+rand.IntN(120)) * time.Millisecond)
		stop()
		all.Wait()

		data, err := os.ReadFile(x.s.progressFile(account))
		if err != nil {
			if taken[0] == nil && taken[1] == nil && taken[2] == nil {
				continue // killed before the first was kept
			}
			t.Fatal(err)
		}
		now := readCopy(data)
		if !now.readable || now.damaged > 0 {
			t.Fatalf("kill %d: what is kept is damaged", kill)
		}
		for d, body := range taken {
			if body == nil {
				continue
			}
			ours, _ := linesOf(now.document.files[answersKey])
			theirs, _ := linesOf(readCopy(body).document.
				files[answersKey])
			for line := range theirs {
				if !ours[line] {
					t.Fatalf("kill %d: device %d was told that %s "+
						"is kept, and it is not", kill, d, line)
				}
			}
		}
		if len(now.parts()) > 1 {
			merges++
		}
	}
	if merges == 0 {
		t.Error("nothing was ever merged, so this tells nothing")
	}
	// and it goes on: a server here takes what each has
	for d, session := range sessions {
		x.keep(session, map[string]string{
			progressKey: fmt.Sprintf(`{"xp":%d}`,
				10*strings.Count(logs[d].String(), "\n")),
			answersKey: logs[d].String()})
	}
	ours, _ := linesOf(x.held(first)[answersKey])
	for d := range logs {
		theirs, _ := linesOf(logs[d].String())
		for line := range theirs {
			if !ours[line] {
				t.Fatalf("afterwards device %d lacks %s", d, line)
			}
		}
	}
}

// What a killed server had begun to write is taken away in time, and is
// never read as a copy. All else stays.
func TestTidy(t *testing.T) {
	dir := t.TempDir()
	long := time.Now().Add(-2 * time.Hour)
	stays := map[string]bool{
		"framgang/a.json":        true,
		"framgang/a.json.12.ny":  false,
		"apart/a/b.json":         true,
		"apart/a/b.json.3.ny":    false,
		"gjester/g.json.4.ny":    false,
		"kontoar/k.json.ny":      true,
		"before-merge/a.new/0.x": true,
	}
	for name := range stays {
		path := filepath.Join(dir, name)
		err := os.MkdirAll(filepath.Dir(path), 0o700)
		if err == nil {
			err = os.WriteFile(path, []byte("{"), 0o600)
		}
		if err == nil {
			err = os.Chtimes(path, long, long)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	fresh := filepath.Join(dir, "framgang/b.json.5.ny")
	if err := os.WriteFile(fresh, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tidy(dir)
	stays["framgang/b.json.5.ny"] = true
	for name, want := range stays {
		_, err := os.Stat(filepath.Join(dir, name))
		if (err == nil) != want {
			t.Errorf("%s: there %v, want %v", name, err == nil, want)
		}
	}
}
