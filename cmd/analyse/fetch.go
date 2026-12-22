package main

// `analyse hent`: from the Mac's game and the phone's to the page on
// heim. The web game needs none of this, for its server has the logs.

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// domain is heim's, baked in at build time
// (go build -ldflags "-X main.domain=$GEHOER_DOMAIN")
var domain string

// heim is where `hent` sends to when -til is not given: Gehørsanalyse on
// heim, by the domain baked in, or else by GEHOER_DOMAIN; "": none.
func heim() string {
	d := domain
	if d == "" {
		d = os.Getenv("GEHOER_DOMAIN")
	}
	if d == "" {
		return ""
	}
	return "http://" + d + ":8440"
}

// fetch sends the logs that are found, all of each file every time: the
// receiver passes over the lines it has (store.add). One that is not on
// this Mac is passed over in silence, and one that can't be had from the
// phone is told of.
func fetch(to, player string) {
	for _, file := range []string{answersFile, tonesFile, progressFile} {
		if data, err := fromMac(file); err == nil {
			send(to, player, file, "mac", data)
		}
		if data, ok := fromPhone(file); ok {
			send(to, player, file, "telefon", data)
		} else {
			fmt.Printf("telefon  %-14s ikkje å nå\n", file)
		}
	}
}

// fromMac reads a file of the game on this Mac.
func fromMac(file string) ([]byte, error) {
	config, _ := os.UserConfigDir()
	return os.ReadFile(filepath.Join(config, "gehoer", file))
}

// fromPhone reads a file of the game on a phone plugged in, by adb. An
// app's files are its own, so adb must run as the app, which Android
// allows for a debug build only.
func fromPhone(file string) (data []byte, ok bool) {
	data, err := exec.Command(adb(), "exec-out", "run-as", "no.gehoer",
		"cat", "files/gehoer/"+file).Output()
	// run-as may say what went wrong where the file should have been
	refused := strings.Contains(string(data), "run-as:")
	return data, err == nil && len(data) > 0 && !refused
}

// adb is the path of adb, also when it is not in PATH: Android Studio
// puts it in the home folder.
func adb() string {
	if path, err := exec.LookPath("adb"); err == nil {
		return path
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home,
		"Library/Android/sdk/platform-tools/adb")
}

// send posts one file (site.receive), and prints how many lines were
// new, or what the receiver had against it.
func send(to, player, file, device string, data []byte) {
	address := to + "/svar?" + url.Values{
		"spelar": {player},
		"fil":    {file},
		"eining": {device},
	}.Encode()
	reply, err := http.Post(address, "application/x-ndjson",
		bytes.NewReader(data))
	if err != nil {
		fmt.Printf("%-8s %-14s feil: %v\n", device, file, err)
		return
	}
	defer reply.Body.Close()
	text, _ := io.ReadAll(reply.Body)
	fmt.Printf("%-8s %-14s %s\n", device, file,
		strings.TrimSpace(string(text))+" nye")
}
