package main_test

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Building, running and asking the program, for TestPin.

func buildProgram(t *testing.T) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "analyse")
	out, err := exec.Command("go", "build", "-o", program, ".").
		CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return program
}

// environment is what the program may see of this machine: a home made
// for the test, no real folder and no real phone. It is in Norway, as
// the server is, wherever the test is run.
func environment(home string) []string {
	return []string{"HOME=" + home, "TZ=" + norway,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"PATH=" + filepath.Join(home, "bin") + ":/usr/bin:/bin"}
}

// run runs the program to its end, and gives all it wrote.
func run(t *testing.T, program, home string, args ...string) string {
	t.Helper()
	cmd := exec.Command(program, args...)
	cmd.Env = environment(home)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%sexit %d\n", out,
		cmd.ProcessState.ExitCode())
}

// server is the program, answering.
type server struct {
	t       *testing.T
	address string
}

func startServer(t *testing.T, program string, args ...string) server {
	t.Helper()
	// a port that is free now: the program can't say which it got
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	free.Close()

	var log bytes.Buffer
	cmd := exec.Command(program, append(args, "-adresse", address)...)
	cmd.Env = environment(t.TempDir())
	cmd.Stderr = &log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait() // it was killed: always an error
		want := " Gehørsanalyse på http://" + address + "\n"
		got := log.String()
		if !strings.HasSuffix(got, want) ||
			strings.Count(got, "\n") != 1 {
			t.Errorf("logged %q, want only %q", got, want)
		}
	})
	s := server{t, "http://" + address}
	for range 200 {
		res, err := http.Get(s.address + "/pakka")
		if err == nil {
			res.Body.Close()
			return s
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no answer from the program")
	return s
}

type answer struct {
	status     int
	kind, body string
}

func (a answer) String() string {
	return fmt.Sprintf("%d %s\n%s", a.status, a.kind, a.body)
}

func (s server) get(path string) answer {
	s.t.Helper()
	res, err := http.Get(s.address + path)
	return s.read(res, err)
}

func (s server) post(path, body string) answer {
	s.t.Helper()
	res, err := http.Post(s.address+path, "application/x-ndjson",
		strings.NewReader(body))
	return s.read(res, err)
}

func (s server) read(res *http.Response, err error) answer {
	s.t.Helper()
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return answer{res.StatusCode, res.Header.Get("Content-Type"),
		string(body)}
}

// filesIn is every file in dir, with what it holds.
func filesIn(t *testing.T, dir string) string {
	t.Helper()
	var got strings.Builder
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry,
		err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		name, _ := filepath.Rel(dir, path)
		fmt.Fprintf(&got, "%s:\n%s\n", filepath.ToSlash(name),
			data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got.String()
}
