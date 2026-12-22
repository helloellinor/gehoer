package main

// `analyse hent`: from the Mac's game and the phone's to the page on
// heim. The web game needs none of this, for its server has the logs.

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// domain is heim's, baked in at build time
// (go build -ldflags "-X main.domain=$GEHOER_DOMAIN")
var domain string

// heim is where `hent` sends to when -til is not given: Gehørsanalyse on
// heim, by the domain baked in, or else by GEHOER_DOMAIN; "": none.
func heim() string {
	d := cmp.Or(domain, setting("GEHOER_DOMAIN"))
	if d == "" {
		return ""
	}
	return "http://" + d + ":8440"
}

// setting is a setting from the environment, or else from its line in
// .env in the folder the program is run from, as the scripts read it; ""
// when it is in neither.
func setting(name string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	data, _ := os.ReadFile(".env")
	for line := range strings.Lines(string(data)) {
		line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
		if value, ok := strings.CutPrefix(line, name+"="); ok {
			return strings.Trim(value, `"'`)
		}
	}
	return ""
}

// fetch sends the logs that are found, all of each file every time: the
// receiver passes over the lines it has (store.add). One that is not on
// this Mac is passed over in silence, and one that can't be had from the
// phone is told of.
//
// The logs are only read, so a refusal costs nothing: they are there to
// be sent the next time. It is not tried again by itself. ok is false
// when anything found was not taken.
func fetch(to, player string) (ok bool) {
	ok = true
	for _, file := range []string{answersFile, tonesFile, progressFile} {
		if data, err := fromMac(file); err == nil {
			ok = send(to, player, file, "mac", data) && ok
		}
		if data, found := fromPhone(file); found {
			ok = send(to, player, file, "telefon", data) && ok
		} else {
			fmt.Printf("telefon  %-14s ikkje å nå\n", file)
		}
	}
	return ok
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

// send sends one file, a long log in parts, and prints how many lines
// were new, or what the receiver had against it. Parts that were taken
// before one was refused are kept there, and passed over the next time.
func send(to, player, file, device string, data []byte) (ok bool) {
	address := to + "/svar?" + url.Values{
		"spelar": {player},
		"fil":    {file},
		"eining": {device},
	}.Encode()
	parts := [][]byte{data} // the progress is one piece of JSON
	if file != progressFile {
		parts = inParts(data, largestLog/2)
	}
	var sum received
	for _, part := range parts {
		got, err := post(address, part)
		if err != nil {
			fmt.Printf("%-8s %-14s feil: %v\n", device, file, err)
			return false
		}
		sum.added += got.added
		sum.unread += got.unread
	}
	result := fmt.Sprintf("%d nye", sum.added)
	if sum.unread > 0 {
		result += fmt.Sprintf(", %d uleselege", sum.unread)
	}
	fmt.Printf("%-8s %-14s %s\n", device, file, result)
	return true
}

// inParts parts a log at the ends of its lines, in parts of at most size
// bytes. A line that is longer is a part by itself.
func inParts(log []byte, size int) [][]byte {
	var parts [][]byte
	for len(log) > size {
		end := bytes.LastIndexByte(log[:size], '\n') + 1
		if end == 0 {
			end = bytes.IndexByte(log, '\n') + 1
		}
		if end == 0 {
			break
		}
		parts = append(parts, log[:end])
		log = log[end:]
	}
	return append(parts, log)
}

// post sends one part (site.receive). Any answer but 200 is an error,
// with what the receiver said.
func post(address string, data []byte) (received, error) {
	reply, err := http.Post(address, "application/x-ndjson",
		bytes.NewReader(data))
	if err != nil {
		return received{}, err
	}
	defer reply.Body.Close()
	body, err := io.ReadAll(io.LimitReader(reply.Body, 1000))
	text := strings.TrimSpace(string(body))
	if reply.StatusCode != http.StatusOK {
		return received{}, fmt.Errorf("%s (%s)", text, reply.Status)
	}
	var got received
	if err == nil {
		got.added, err = strconv.Atoi(text)
	}
	// left out when there are none
	got.unread, _ = strconv.Atoi(reply.Header.Get(unreadHeader))
	return got, err
}
