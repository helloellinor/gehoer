package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	macApp     = "/Applications/Gehør.app"
	program    = "Contents/MacOS/gehoer" // in the app
	macProgram = macApp + "/" + program
)

// saves is the folder of what is saved on this Mac.
func saves() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "gehoer"), err
}

// macVersion is the number of the Mac app at path, 0 when it has none.
func macVersion(path string) int {
	out, err := output("plutil", "-extract", "CFBundleVersion", "raw",
		filepath.Join(path, "Contents/Info.plist"))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(out)
	return n
}

// macPID is the process of the app in /Applications, 0 when it is closed.
// Those started from a build folder are others' and left alone.
func macPID() (int, error) {
	out, err := output("ps", "-axww", "-o", "pid=,command=")
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(out) {
		pid, path, _ := strings.Cut(strings.TrimSpace(line), " ")
		path = strings.TrimSpace(path)
		if path == macProgram ||
			strings.HasPrefix(path, macProgram+" ") {
			return strconv.Atoi(pid)
		}
	}
	return 0, nil
}

var (
	pidLine  = regexp.MustCompile(`"pid"=(\d+)`)
	idleLine = regexp.MustCompile(`"HIDIdleTime" = (\d+)`)
)

// macPlaying tells whether the player is at Gehør on the Mac: it is in
// front, and the keyboard or mouse was used in the last two minutes.
func macPlaying() (bool, error) {
	pid, err := macPID()
	if err != nil || pid == 0 {
		return false, err
	}
	front, err := output("lsappinfo", "front")
	if err != nil {
		return false, err
	}
	info, err := output("lsappinfo", "info", "-only", "pid", front)
	if err != nil {
		return false, err
	}
	m := pidLine.FindStringSubmatch(info)
	if m == nil || m[1] != strconv.Itoa(pid) {
		return false, nil
	}
	idle, err := output("ioreg", "-c", "IOHIDSystem")
	if err != nil {
		return false, err
	}
	m = idleLine.FindStringSubmatch(idle)
	if m == nil {
		return true, nil // not known: take care
	}
	ns, _ := strconv.ParseInt(m[1], 10, 64)
	return time.Duration(ns) < 2*time.Minute, nil
}

// Waiting for the player to be done.
const (
	waitLong = 10 * time.Minute
	waitLook = 5 * time.Second
)

// waitWhile waits as long as playing says so, unless now is set, and gives
// up in the end.
func waitWhile(playing func() (bool, error), now bool, where string) error {
	for began := time.Now(); !now; time.Sleep(waitLook) {
		is, err := playing()
		if err != nil || !is {
			return err
		}
		if time.Since(began) > waitLong {
			return errors.New("the player is still playing, so " +
				"nothing is installed. Run it again later, " +
				"or with -now")
		}
		if time.Since(began) < waitLook {
			fmt.Printf("%s: the player is playing. Waiting for up "+
				"to %v.\n", where, waitLong)
		}
	}
	return nil
}

// quitScript asks a process to quit, as the Mac's own menu does.
const quitScript = `ObjC.import("AppKit");
$.NSRunningApplication.runningApplicationWithProcessIdentifier(%d).terminate`

// quit asks an app to quit and waits till it has. It is never forced: it
// may be saving.
func quit(pid int) error {
	_, err := output("osascript", "-l", "JavaScript", "-e",
		fmt.Sprintf(quitScript, pid))
	if err != nil {
		return err
	}
	for range 50 {
		if syscall.Kill(pid, 0) != nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New("the game is open and did not quit when asked, so " +
		"nothing is installed")
}

// installMac puts the app built here in place of the one in /Applications,
// and opens it again if it was open.
func installMac(b build, now bool) (string, error) {
	if err := waitWhile(macPlaying, now, "Mac"); err != nil {
		return "", err
	}
	if v := macVersion(macApp); v >= b.number {
		return "", fmt.Errorf("1.0.%d was put there meanwhile, which "+
			"is newer: nothing is installed", v)
	}
	pid, err := macPID()
	if err != nil {
		return "", err
	}
	if pid != 0 {
		if err := quit(pid); err != nil {
			return "", err
		}
	}
	// it is never to be taken for a release, not even if this stops half
	// way
	if err := noteTry(b.number); err != nil {
		return "", err
	}
	err = replaceApp(builtApp, macApp)
	if pid != 0 { // the new one, or the old if that failed
		_, opened := output("open", macApp)
		err = errors.Join(err, opened)
	}
	if err != nil {
		return "", err
	}
	if v := macVersion(macApp); v != b.number {
		return "", fmt.Errorf("the app there is 1.0.%d", v)
	}
	if _, err := output("codesign", "--verify", macApp); err != nil {
		return "", err
	}
	if pid != 0 {
		return fmt.Sprintf("1.0.%d is in place, and open again",
			b.number), nil
	}
	return fmt.Sprintf("1.0.%d is in place", b.number), nil
}

// replaceApp puts a copy of the app from in place of the one at to. It is
// copied whole beside it first, so there is never half an app there, and
// the old one comes back if the new cannot be put in place.
func replaceApp(from, to string) error {
	dir, name := filepath.Split(to)
	fresh := filepath.Join(dir, "."+name+".new")
	old := filepath.Join(dir, "."+name+".old")
	if err := os.RemoveAll(fresh); err != nil {
		return err
	}
	if _, err := os.Stat(to); errors.Is(err, os.ErrNotExist) {
		// a try that was cut off left the old one aside
		if os.Rename(old, to) == nil {
			fmt.Println("Mac: put back the app from a try cut off.")
		}
	}
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if _, err := output("ditto", from, fresh); err != nil {
		return err
	}
	had := true
	if err := os.Rename(to, old); errors.Is(err, os.ErrNotExist) {
		had = false
	} else if err != nil {
		return err
	}
	if err := os.Rename(fresh, to); err != nil {
		if had {
			err = errors.Join(err, os.Rename(old, to))
		}
		return err
	}
	return os.RemoveAll(old)
}
