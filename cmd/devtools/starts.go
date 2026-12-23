package main

// -starts: does the game start at all. A build can be whole, every file
// in place, and still never draw: once the sound asked Chrome for
// something it refuses, and the page stood still (renderSizeHint,
// 2026-12-22). Only opening the page shows it, so the browser build's CI
// does that (.github/workflows/wasm.yml):
//
//	go run ./cmd/devtools -starts build/tinyweb-trad-ut-touch \
//		build/tinyweb-trad-ut
//
// Each build is opened once, in a browser of its own: the one for fingers
// as an iPhone 8, the other as a computer. It must draw its first frame,
// go on for a while after it, and put no error on the console. Nothing is
// timed: a machine that is shared says little about speed.
//
// Exit 0: every build started. Exit 1: one did not, or had an error, and
// what the page said is written out.

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	// To the first frame of a bare build: a machine with no graphics
	// card, and no baked pictures, has much to work out before it.
	bareStartLimit = 5 * time.Minute
	// how long the game must go on after it with no error
	goesOnFor = 5 * time.Second
	// when something is wrong: how long to wait for the rest of it
	restOfErrors = 2 * time.Second
)

// starts opens the build in each folder, says how it went, and gives the
// program's exit code.
func starts(folders []string) int {
	answerLimit = bareStartLimit
	code := 0
	for _, folder := range folders {
		ms, errors := startOf(folder)
		if ms > 0 {
			fmt.Printf("%s: first frame after %.0f ms\n",
				folder, ms)
		} else {
			fmt.Printf("%s: THE GAME DID NOT START\n", folder)
		}
		for _, e := range errors {
			fmt.Println("  error in the page:", e)
		}
		if ms == 0 || len(errors) > 0 {
			code = 1
		}
	}
	return code
}

// startOf opens one build and gives when its first frame was drawn, in
// milliseconds, 0 if it never was, and what went wrong in the page.
func startOf(folder string) (firstFrame float64, errors []string) {
	startBrowser()
	defer closeBrowser()
	p := emptyPage()
	if strings.HasSuffix(strings.TrimSuffix(folder, "/"), "-touch") {
		p.asPhone()
	}
	// what Chrome itself puts on the console, such as a file not found;
	// what the page's own scripts do is kept by the page (pageHook)
	var logged []string
	p.ws.heard = func(message []byte) {
		if e := loggedError(message); e != "" {
			logged = append(logged, e)
		}
	}
	p.do("Log.enable", map[string]any{})
	p.visit(serve(folder, madeUp{}), madeUp{})

	for end := time.Now().Add(bareStartLimit); time.Now().Before(end); {
		first, ok := p.waitFor("first frame", 0, time.Second)
		if ok {
			firstFrame = first.At
			time.Sleep(goesOnFor)
			break
		}
		if len(p.errors()) > 0 {
			time.Sleep(restOfErrors)
			break
		}
	}
	// the page is asked first: what Chrome logged comes with the answer
	inPage := p.errors()
	if len(inPage)+len(logged) > 0 || firstFrame == 0 {
		p.picture("build/starts.png")
		fmt.Fprintln(os.Stderr, "the page: build/starts.png")
	}
	return firstFrame, slices.Concat(inPage, logged)
}

// loggedError is what a message from Chrome says went wrong, or nothing
// when it is of something else.
func loggedError(message []byte) string {
	var m struct {
		Method string
		Params struct {
			Entry struct{ Level, Text, URL string }
		}
	}
	if json.Unmarshal(message, &m) != nil ||
		m.Method != "Log.entryAdded" {
		return ""
	}
	e := m.Params.Entry
	// the reports to the server we block ourselves (visit), and the
	// tab's picture is the published page's, not the bare build's
	if e.Level != "error" ||
		strings.Contains(e.Text, "ERR_BLOCKED_BY_CLIENT") ||
		strings.HasSuffix(e.URL, "/favicon.ico") {
		return ""
	}
	return strings.TrimSpace(e.Text + " " + e.URL)
}
