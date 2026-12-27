package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	appID    = "no.gehoer"
	activity = appID + "/.GehoerActivity"
)

// phone is a phone that adb reaches.
type phone struct{ adb, serial string }

// findPhone is the one phone there is, or the one ANDROID_SERIAL names.
// Emulators are passed over.
func findPhone() (phone, error) {
	sdk := os.Getenv("ANDROID_HOME")
	if sdk == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return phone{}, err
		}
		sdk = filepath.Join(home, "Library/Android/sdk")
	}
	p := phone{adb: filepath.Join(sdk, "platform-tools/adb"),
		serial: os.Getenv("ANDROID_SERIAL")}
	if p.serial != "" {
		return p, nil
	}
	out, err := command(20*time.Second, nil, p.adb, "devices")
	if err != nil {
		return p, err
	}
	all := phonesIn(out)
	if len(all) != 1 {
		return p, fmt.Errorf("%d phones are connected and ready, not "+
			"one. -mac is for the Mac only; ANDROID_SERIAL says "+
			"which phone", len(all))
	}
	p.serial = all[0]
	return p, nil
}

// phonesIn are the phones in what adb devices says that are ready.
func phonesIn(devices string) (all []string) {
	for line := range strings.Lines(devices) {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == "device" &&
			!strings.HasPrefix(f[0], "emulator-") {
			all = append(all, f[0])
		}
	}
	return all
}

func (p phone) run(limit time.Duration, args ...string) (string, error) {
	out, err := command(limit, nil, p.adb,
		append([]string{"-s", p.serial}, args...)...)
	return strings.TrimSpace(out), err
}

func (p phone) shell(args ...string) (string, error) {
	return p.run(20*time.Second, append([]string{"shell"}, args...)...)
}

var (
	versionCode = regexp.MustCompile(`versionCode=(\d+)`)
	installedAt = regexp.MustCompile(`firstInstallTime=(.*)`)
	volumeLine  = regexp.MustCompile(`volume is (\d+) in range`)
	inFront     = regexp.MustCompile(`topResumedActivity=.* (\S+)/\S+ `)
	homeApp     = regexp.MustCompile(`(?m)^(\S+)/\S+$`)
)

// found is what the first group of re finds in s, "" when nothing.
func found(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// version is the number of the app on the phone, 0 when there is none.
func (p phone) version() int {
	out, _ := p.shell("dumpsys", "package", appID)
	n, _ := strconv.Atoi(found(versionCode, out))
	return n
}

// screen is what the phone shows: the app in front, "" when it is locked
// or dark.
func (p phone) screen() (string, error) {
	power, err := p.shell("dumpsys", "power")
	if err != nil {
		return "", err
	}
	window, err := p.shell("dumpsys", "window")
	if err != nil {
		return "", err
	}
	if !strings.Contains(power, "mWakefulness=Awake") ||
		strings.Contains(window, "isKeyguardShowing=true") {
		return "", nil
	}
	out, err := p.shell("dumpsys", "activity", "activities")
	return found(inFront, out), err
}

func (p phone) playing() (bool, error) {
	front, err := p.screen()
	return front == appID, err
}

// mayStart tells whether the app may be started to see that it does: when
// the player had it open, or the phone lies unused at its home screen and
// would make no sound, for the app's loading picture plays a scale.
func (p phone) mayStart(front string) (bool, error) {
	if front == appID {
		return true, nil
	}
	home, err := p.shell("cmd", "package", "resolve-activity", "--brief",
		"-a", "android.intent.action.MAIN",
		"-c", "android.intent.category.HOME")
	if err != nil || front == "" || front != found(homeApp, home) {
		return false, err
	}
	volume, err := p.shell("cmd", "media_session", "volume",
		"--stream", "3", "--get")
	return found(volumeLine, volume) == "0", err
}

func (p phone) pid() string {
	pid, _ := p.shell("pidof", appID) // fails when there is none
	if _, err := strconv.Atoi(pid); err != nil {
		return ""
	}
	return pid
}

// start opens the app, and fails unless it is still the same process and in
// front some seconds later.
func (p phone) start() error {
	_, err := p.shell("am", "start", "-W", "-n", activity)
	if err != nil {
		return err
	}
	first := p.pid()
	for range 5 {
		time.Sleep(time.Second)
		if pid := p.pid(); pid == "" || pid != first {
			why, _ := p.run(20*time.Second, "logcat", "-b", "crash",
				"-d", "-t", "40")
			return fmt.Errorf("the new version is installed, but "+
				"does not keep running:\n%s", why)
		}
	}
	return nil
}

// installPhone puts the app built here over the one on the phone, which
// keeps what is saved there.
func installPhone(b build, now bool) (string, error) {
	p, err := findPhone()
	if err != nil {
		return "", err
	}
	if err := waitWhile(p.playing, now, "phone"); err != nil {
		return "", err
	}
	front, err := p.screen()
	if err != nil {
		return "", err
	}
	before, err := p.shell("dumpsys", "package", appID)
	if err != nil {
		return "", err
	}
	if v := p.version(); v >= b.number {
		return "", fmt.Errorf("1.0.%d was put there meanwhile, which "+
			"is newer: nothing is installed", v)
	}
	// not incremental: then the app would start before all of it is there,
	// and need the cable for the rest
	out, err := p.run(2*time.Minute, "install", "-r", "--no-incremental",
		builtAPK)
	if err != nil || !strings.Contains(out, "Success") {
		return "", fmt.Errorf("the phone did not take it. NEVER "+
			"uninstall Gehør to get past this: that deletes the "+
			"player's progress.\n%w\n%s", err, out)
	}
	after, err := p.shell("dumpsys", "package", appID)
	if err != nil {
		return "", err
	}
	if v := found(versionCode, after); v != strconv.Itoa(b.number) {
		return "", fmt.Errorf("the app there is 1.0.%s", v)
	}
	if was := found(installedAt, before); was != "" &&
		was != found(installedAt, after) {
		return "", errors.New("the phone counts it as installed anew, " +
			"so the player's progress may be gone")
	}
	said := fmt.Sprintf("1.0.%d is in place", b.number)
	start, err := p.mayStart(front)
	if err != nil {
		return "", err
	}
	if !start {
		return said + ". It was not started, since the phone is in " +
			"use, dark or not silent: whether it starts is seen " +
			"when it is next opened", nil
	}
	if err := p.start(); err != nil {
		return "", err
	}
	if front != appID { // as it was
		_, err = p.shell("input", "keyevent", "KEYCODE_HOME")
	}
	return said + ", and it starts and keeps running", err
}
