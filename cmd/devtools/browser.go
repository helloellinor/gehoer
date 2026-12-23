package main

// A browser of our own: started here, spoken to by nobody else, and
// closed here. Several checks may run on one Mac at the same time, so
// nothing is taken for ours that we did not start:
//
//   - the profile is a new, empty folder each time;
//   - the port is one the system finds free. The browser is asked for
//     port 0 and writes the one it was given in a file in that folder,
//     so the port can only be our own browser's. A set port (it was
//     9333) may be another's, and then we steer theirs;
//   - the browser and the helpers it starts are a process group of
//     their own, so all of them, and no others, can be ended at once.

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// how long the browser may take to open its port: a busy Mac is slow
const portLimit = 30 * time.Second

// how long it may take to end by itself before it is killed
const closeLimit = 5 * time.Second

// own is the browser running now, if any. The lock is held while one is
// started or ended, so an interrupt never comes in the middle.
var own struct {
	sync.Mutex
	cmd     *exec.Cmd
	profile string
}

// closeWhenInterrupted closes our browser when this program is stopped
// from outside: by Ctrl-C, by kill, or by its terminal closing. (kill -9
// gives a program no last word: then the browser is left running.)
func closeWhenInterrupted() {
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-stopped
		own.Lock() // never let go: no new one is started from here on
		endOwn()
		os.Exit(130) // what a shell gives for Ctrl-C
	}()
}

// startBrowser starts Chromium, or Chrome, headless and silent, and sets
// addr to its debugging socket. closeBrowser ends it.
func startBrowser() {
	bin := ""
	for _, b := range []string{
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/usr/bin/google-chrome", // GitHub's Linux machines
	} {
		if _, err := os.Stat(b); err == nil {
			bin = b
			break
		}
	}
	if bin == "" {
		fail(fmt.Errorf("found neither Chromium nor Chrome"))
	}
	if err := launch(bin); err != nil {
		fail(err)
	}
	port, err := ownPort()
	if err != nil {
		fail(err)
	}
	addr = "127.0.0.1:" + port // Chromium listens on IPv4 only
}

// launch starts the browser at bin with a new profile, and notes it as
// our own.
func launch(bin string) error {
	own.Lock()
	defer own.Unlock()
	profile, err := os.MkdirTemp("", "gehoer-devtools-")
	if err != nil {
		return err
	}
	flags := []string{"--headless=new",
		"--remote-debugging-port=0",
		"--user-data-dir=" + profile,
		"--no-first-run", "--no-default-browser-check",
		"--autoplay-policy=no-user-gesture-required",
		// the sound still runs, as on the phone, but not out loud:
		// the user may be playing on this Mac (Sak 269)
		"--mute-audio",
		// the page as one the player looks at, never as one hidden:
		// macOS puts what is hidden on its slow cores
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
		"--disable-background-timer-throttling",
		// no copy of the whole app in the system's temporary folder,
		// and nothing fetched but the page
		"--disable-features=MacAppCodeSignClone",
		"--disable-component-update",
		"--disable-background-networking",
	}
	if runtime.GOOS == "linux" {
		// GitHub's machines have no graphics card: Chrome draws WebGL
		// on the processor, which it does only when asked
		flags = append(flags, "--enable-unsafe-swiftshader")
	}
	cmd := exec.Command(bin, append(flags, "about:blank")...)
	// what it does lay in a temporary folder goes with the profile
	cmd.Env = append(os.Environ(), "TMPDIR="+profile)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		os.RemoveAll(profile)
		return err
	}
	own.cmd, own.profile = cmd, profile
	return nil
}

// ownPort waits for our browser to write which port it was given: the
// first line of DevToolsActivePort in its profile.
func ownPort() (string, error) {
	file := filepath.Join(own.profile, "DevToolsActivePort")
	for end := time.Now().Add(portLimit); time.Now().Before(end); {
		b, err := os.ReadFile(file)
		port, _, whole := strings.Cut(string(b), "\n")
		if err == nil && whole {
			return port, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return "", fmt.Errorf("the browser opened no port in %v", portLimit)
}

// closeBrowser ends the browser we started, if one is running.
func closeBrowser() {
	own.Lock()
	defer own.Unlock()
	endOwn()
}

// endOwn ends our browser with all its helpers and throws its profile
// away. The caller holds the lock.
func endOwn() {
	if own.cmd == nil {
		return
	}
	// asked to end, so that Chrome can tidy up; killed only if it is slow
	socket, _ := os.Readlink(filepath.Join(own.profile, "SingletonSocket"))
	pid := own.cmd.Process.Pid
	_ = own.cmd.Process.Signal(syscall.SIGTERM)
	ended := make(chan struct{})
	go func() {
		_ = own.cmd.Wait() // tells only how it was ended
		close(ended)
	}()
	limit := time.Now().Add(closeLimit)
	select {
	case <-ended:
	case <-time.After(closeLimit):
	}
	// a minus before the number means the whole process group; signal 0
	// only asks whether any of it is left
	for syscall.Kill(-pid, 0) == nil && time.Now().Before(limit) {
		time.Sleep(20 * time.Millisecond)
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	<-ended
	// The socket lies outside the profile, in a folder of its own in the
	// system's temporary folder, and Chrome leaves it there. The link in
	// our profile says which one is ours. Only its two files are removed,
	// and the folder only when that empties it.
	if socket != "" {
		dir := filepath.Dir(socket)
		_ = os.Remove(socket)
		_ = os.Remove(filepath.Join(dir, "SingletonCookie"))
		_ = os.Remove(dir)
	}
	// a helper may be writing its last file still
	for i := 0; i < 20 && os.RemoveAll(own.profile) != nil; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	own.cmd, own.profile = nil, ""
}
