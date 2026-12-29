package main

// The blocks for vakt.sh in docs/ACCOUNTS.md are run as they stand there,
// but for the port, in a tmux and a home of their own.

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// watched is a home where the watch starts the server.
type watched struct {
	t            *testing.T
	home, script string
	at           string
	env          []string
}

// startBlocks is the blocks of the page: before, with the new server, and
// when it merges.
func startBlocks(t *testing.T) (before, after, merging string) {
	t.Helper()
	page, err := os.ReadFile("../../docs/ACCOUNTS.md")
	if err != nil {
		t.Fatal(err)
	}
	var blocks []string
	for i, part := range strings.Split(string(page), "```") {
		code, isBash := strings.CutPrefix(part, "bash\n")
		if i%2 == 1 && isBash && strings.Contains(code, "new-session") {
			blocks = append(blocks, code)
		}
	}
	if len(blocks) != 3 {
		t.Fatalf("%d blocks for vakt.sh, want 3", len(blocks))
	}
	return blocks[0], blocks[1], blocks[2]
}

// newWatched makes a home for the block, with data as its folder. choom is
// a program to use in its place, or "" for the machine's own.
func newWatched(t *testing.T, block, data, choom string) *watched {
	t.Helper()
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		if os.Getenv("CI") != "" && runtime.GOOS == "linux" {
			t.Fatal("no tmux, and here it is to be tried")
		}
		t.Skip("no tmux")
	}
	// short, for the name of a socket must be
	home, err := os.MkdirTemp("/tmp", "watched")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	folder := filepath.Join(home, "gehoer-lagring")
	bin := filepath.Join(home, "bin")
	for _, dir := range []string{folder, bin} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(data, filepath.Join(folder,
		"data")); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "build", "-o",
		filepath.Join(folder, "lagring"), ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(bin, name),
			[]byte("#!/bin/bash\n"+text+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// never the tmux that someone sits in
	write("tmux", fmt.Sprintf(`exec %q -S %q -f /dev/null "$@"`, tmux,
		filepath.Join(home, "socket")))
	if choom != "" {
		write("choom", choom)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	at := l.Addr().String()
	_ = l.Close()
	_, port, _ := net.SplitHostPort(at)
	w := &watched{t: t, home: home, at: at,
		script: "svarar() { return 1; }\nlogg() { :; }\n" +
			"gjer() { \"$@\"; }\n" +
			strings.ReplaceAll(block, "8735", port),
		// no more than cron gives, and so no domain
		env: []string{"HOME=" + home, "SHELL=/bin/bash",
			"PATH=" + bin + ":" + os.Getenv("PATH")}}
	t.Cleanup(func() { _, _ = w.run("tmux kill-server") })
	return w
}

// The block that passes NEARLY FULL on is run as it stands, too: one line
// for each new one, and gehoer-plass keeps the last until it is taken away.
func TestNearlyFullIsPassedOn(t *testing.T) {
	page, err := os.ReadFile("../../docs/ACCOUNTS.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(page), "```bash\n# each new NEARLY")
	block, _, found := strings.Cut(block, "```")
	if !found {
		t.Fatal("no block for NEARLY FULL")
	}
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "gehoer-lagring"),
		0o700); err != nil {
		t.Fatal(err)
	}
	in := func(name string) string { return filepath.Join(home, name) }
	serverLog := in("gehoer-lagring/lagring.logg")
	light := in("tilstand/gehoer-plass")
	// the watch may stop at the first fault, or go on
	for _, set := range []string{"set -euo pipefail", ":"} {
		for _, f := range []string{serverLog, light, in("vakt.logg"),
			in("gehoer-lagring/nearly-full.told")} {
			_ = os.Remove(f) // from the round before
		}
		dry := ""
		look := func(what, wantLight string, want ...string) {
			t.Helper()
			_ = os.Remove(in("vakt.logg"))
			cmd := exec.Command("/bin/bash", "-c", set+
				"\nlogg() { echo \"$*\" >>\"$HOME/vakt.logg\"; }\n#"+
				block)
			cmd.Env = []string{"HOME=" + home, dry,
				"PATH=" + os.Getenv("PATH")}
			if out, err := cmd.CombinedOutput(); err != nil ||
				len(out) > 0 {
				t.Fatalf("%s, %s: %v: %s", set, what, err, out)
			}
			told, _ := os.ReadFile(in("vakt.logg"))
			var lines string
			for _, l := range want {
				lines += "gehoerlagringa: " + l + "\n"
			}
			if string(told) != lines {
				t.Errorf("%s, %s: told %q, want %q", set, what,
					told, lines)
			}
			got, _ := os.ReadFile(light)
			if wantLight != "" && !strings.HasSuffix(string(got),
				wantLight+"\n") {
				t.Errorf("%s, %s: the light is %q, want %q", set,
					what, got, wantLight)
			}
		}
		add := func(text string) {
			t.Helper()
			f, err := os.OpenFile(serverLog,
				os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
			if err == nil {
				_, err = f.WriteString(text + "\n")
				_ = f.Close()
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		const at = "2026/12/29 02:00:00 "
		one, two := "NEARLY FULL: an account's progress is now 4.1 MB",
			`NEARLY FULL: 5.0 MB; $(echo no) \n "quoted"`
		kept := func() (all string) {
			for _, f := range []string{light,
				in("gehoer-lagring/nearly-full.told")} {
				text, err := os.ReadFile(f)
				all += fmt.Sprintf("%q %v\n", text, err)
			}
			return all
		}
		// a dry run says the same, and what it says is new after it too
		dryLook := func(what, wantLight string, want ...string) {
			t.Helper()
			before := kept()
			dry = "TORR=1"
			look(what, wantLight, want...)
			dry = ""
			if after := kept(); after != before {
				t.Errorf("%s, %s: written in a dry run:\n%s%s", set,
					what, before, after)
			}
		}
		if err := os.RemoveAll(in("tilstand")); err != nil {
			t.Fatal(err)
		}
		dry = "TORR=1"
		look("dry, and no log yet", "")
		dry = ""
		if _, err := os.Stat(in("tilstand")); err == nil {
			t.Errorf("%s: a dry run makes a folder", set)
		}
		look("no log yet", "OK")
		add(at + "lagring svarar")
		add(at + "someone wrote NEARLY FULL: in a name")
		look("nothing", "OK")
		add(at + one)
		dryLook("the first, dry", "OK", one)
		look("the first", one, one)
		look("told already", one)
		add(at + two)
		add(at + one)
		dryLook("two at once, dry", one, two, one)
		look("two at once", one, two, one)
		if err := os.Remove(light); err != nil {
			t.Fatal(err)
		}
		look("read and taken away", "OK")
		// what the server says each time it starts (addedlines.go)
		start := "NEARLY FULL: at the start, accounts past 4 MB: 2. " +
			"The largest is 6.0 MB, and the limit is 8 MB"
		add(at + start)
		look("a start", "OK")
		add(at + start)
		look("one more start", "OK")
		if err := os.Remove(serverLog); err != nil {
			t.Fatal(err)
		}
		look("a log begun anew", "OK")
		add(at + one)
		look("the first in the new log", one, one)
	}
}

func (w *watched) run(script string) (string, error) {
	cmd := exec.Command("/bin/bash", "-c", script)
	cmd.Env = w.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// start runs the block, and waits until the server answers.
func (w *watched) start() (at string, stop func()) {
	w.t.Helper()
	if out, err := w.run(w.script); err != nil {
		w.t.Fatalf("the block: %v: %s", err, out)
	}
	for range 200 {
		res, err := http.Get("http://" + w.at + "/gehoer-lagring/")
		if err == nil {
			_ = res.Body.Close()
			return w.at, func() {
				out, err := w.run("tmux kill-session -t =gehoerlagring")
				if err != nil {
					w.t.Errorf("kill-session: %v: %s", err, out)
				}
				w.gone()
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	w.t.Fatalf("the server never came up: %s", w.log())
	return "", nil
}

// gone waits until the port is free.
func (w *watched) gone() {
	w.t.Helper()
	for range 200 {
		c, err := net.Dial("tcp", w.at)
		if err != nil {
			return
		}
		_ = c.Close()
		time.Sleep(10 * time.Millisecond)
	}
	w.t.Fatal("the server lives on without its session")
}

func (w *watched) log() string {
	text, _ := os.ReadFile(filepath.Join(w.home, "gehoer-lagring",
		"lagring.logg"))
	return string(text)
}

// server is the server's process id, its arguments and what it was handed.
func (w *watched) server() (pid, args, env string) {
	w.t.Helper()
	out, err := w.run("pgrep -f '^./lagring .*" +
		w.at[strings.LastIndex(w.at, ":")+1:] + "'")
	pid = strings.TrimSpace(out)
	if err != nil || strings.Contains(pid, "\n") {
		w.t.Fatalf("the server's process: %v: %q", err, out)
	}
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/" + pid + "/environ")
		if err != nil {
			w.t.Fatal(err)
		}
		env = strings.ReplaceAll(string(data), "\x00", " ")
	} else {
		env, _ = w.run("ps eww -o command= -p " + pid)
	}
	args, _ = w.run("ps -o args= -p " + pid)
	return pid, strings.TrimSpace(args), env
}

func TestStartLine(t *testing.T) {
	before, after, merging := startBlocks(t)
	for _, c := range []struct {
		name, block, choom string
		limit, merge       bool
	}{
		{"before", before, "", false, false},
		{"after", after, "", true, false},
		{"merging", merging, "", true, true},
		{"after, choom noted", merging, `echo "choom $*"`, true, true},
		{"after, choom fails", merging,
			"echo choom: failed >&2; exit 1", true, true},
		{"after, choom missing", merging, "exit 127", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWatched(t, c.block, t.TempDir(), c.choom)
			_, stop := w.start()
			pid, args, env := w.server()
			if strings.HasSuffix(args, " -merge") != c.merge {
				t.Errorf("it runs as %q", args)
			}
			for _, v := range []string{"GEHOER_DOMAIN=" +
				"gehoer.example.org", "GOMEMLIMIT=1GiB"} {
				want := c.limit || strings.HasPrefix(v, "GEHOER")
				if slices.Contains(strings.Fields(env), v) != want {
					t.Errorf("%s is handed on: %v, want %v", v,
						!want, want)
				}
			}
			if !strings.Contains(w.log(), "lagring svarar") {
				t.Errorf("the log: %q", w.log())
			}
			if c.name == "after, choom noted" {
				w.asksForItsParent(pid)
			}
			if c.name == "after" && runtime.GOOS == "linux" {
				score, err := os.ReadFile("/proc/" + pid +
					"/oom_score_adj")
				if s := strings.TrimSpace(string(score)); s != "500" {
					t.Errorf("oom_score_adj %q, %v; the log: %s", s,
						err, w.log())
				}
			}
			stop()
		})
	}
}

// asksForItsParent tells whether choom was given the shell that the server
// comes from.
func (w *watched) asksForItsParent(pid string) {
	w.t.Helper()
	var line []string
	for range 5 {
		out, _ := w.run("ps -o ppid= -p " + pid)
		if pid = strings.TrimSpace(out); pid == "" || pid == "1" {
			break
		}
		line = append(line, "choom -n 500 -p "+pid)
	}
	asked, _, _ := strings.Cut(w.log(), "\n")
	if !slices.Contains(line, asked) {
		w.t.Errorf("asked %q, and the server comes from %q", asked, line)
	}
}

// The watch ends the session and starts another in one breath, also in the
// middle of an upload. What is kept is whole.
func TestStartLineKilled(t *testing.T) {
	_, _, merging := startBlocks(t)
	x, first := newMerger(t)
	w := newWatched(t, merging, x.s.dir, "")
	killedOverAndOver(t, x, first, 8, w.start)
	// the old one has let go of the port when the new one asks for it
	last := ""
	for i := range 12 {
		w.start()
		time.Sleep(100 * time.Millisecond)
		pid, _, _ := w.server()
		if pid == last {
			t.Fatalf("start %d: the old server answers", i)
		}
		last = pid
	}
}
