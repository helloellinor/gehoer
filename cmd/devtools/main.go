// Devtools opens the Gehør page in a browser of its own and times it, or
// asks a browser already running about the page.
//
//	go run ./cmd/devtools -iphone8      does the page open, and how
//	                                    fast are its screens, on an
//	                                    iPhone 8 (iphone8.go)
//	go run ./cmd/devtools -iphone8 -against <folder> <folder>
//	                                    is one build slower than
//	                                    another (against.go)
//	go run ./cmd/devtools -iphone8 -answers 30000
//	                                    the same for a player who has
//	                                    answered much (answers.go)
//	go run ./cmd/devtools -starts <folder> …
//	                                    does the game start in each of
//	                                    these builds, with no error;
//	                                    nothing is timed (starts.go)
//
// It also signs the Mac app's updates (updates.go).
//
// A browser it did not start is asked only when -attach says where its
// debugging socket is. Chrome on the phone's, brought here by
// `adb forward tcp:9222 localabstract:chrome_devtools_remote`:
//
//	A=localhost:9222
//	go run ./cmd/devtools -attach $A 'document.fullscreenElement'
//	                                    evaluates in the page
//	go run ./cmd/devtools -attach $A -image file.png
//	                                    the page as Chrome draws it
//
// Only the standard library: the WebSocket is spoken by hand.
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// addr is the browser's debugging socket: our own browser's (browser.go),
// or the one -attach names
var addr string

func main() {
	picture := flag.String("image", "",
		"write the page as a PNG to this file")
	phone := flag.Bool("iphone8", false, "open the page as an iPhone 8 "+
		"would, and time it (iphone8.go)")
	var player madeUp
	flag.IntVar(&player.answers, "answers", 1000, "with -iphone8 on a "+
		"local page: a player who has given so `many` answers")
	base := flag.String("against", "", "with -iphone8: is the build "+
		"slower than the one in this `folder` (against.go)")
	flag.BoolVar(&player.packed, "packed", false,
		"with -answers: the answers lie packed")
	attach := flag.String("attach", "", "ask the browser already "+
		"running with its debugging socket at this `address`")
	open := flag.Bool("starts", false, "open the builds in the folders "+
		"given, and fail if the game does not start (starts.go)")
	var signing updates
	signing.flags(flag.CommandLine)
	flag.Parse()
	modes := 0
	for _, asked := range []bool{*phone, *open, *attach != "",
		signing.asked()} {
		if asked {
			modes++
		}
	}
	if modes != 1 || *open && flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "devtools: give one of -iphone8, "+
			"-starts <folder> and -attach")
		flag.Usage()
		os.Exit(2)
	}
	if signing.asked() {
		if err := signing.run(os.Stdout); err != nil {
			fail(err)
		}
		return
	}
	addr = *attach
	if *open {
		closeWhenInterrupted()
		os.Exit(starts(flag.Args()))
	}
	if *phone {
		closeWhenInterrupted()
		target := "build/tinyweb-side"
		if flag.NArg() > 0 {
			target = flag.Arg(0)
		}
		if *base != "" {
			os.Exit(against(*base, target, player))
		}
		iphone8(target, player)
		return
	}
	// the browser is someone's own, with other pages open in it too
	ws, err := dial(findPage("gehoer"))
	if err != nil {
		fail(err)
	}
	if *picture != "" {
		var r struct{ Data string }
		ws.call("Page.captureScreenshot", map[string]any{}, &r)
		png, _ := base64.StdEncoding.DecodeString(r.Data)
		if err := os.WriteFile(*picture, png, 0o644); err != nil {
			fail(err)
		}
		return
	}
	var r struct {
		Result           struct{ Value any }
		ExceptionDetails json.RawMessage
	}
	ws.call("Runtime.evaluate", map[string]any{
		"expression":    strings.Join(flag.Args(), " "),
		"returnByValue": true,
		"awaitPromise":  true,
		"userGesture":   true, // full screen is let only on a press
	}, &r)
	if r.ExceptionDetails != nil {
		fail(fmt.Errorf("%s", r.ExceptionDetails))
	}
	out, _ := json.MarshalIndent(r.Result.Value, "", "  ")
	fmt.Println(string(out))
}

// failCode is the program's exit code when it fails. A comparison sets
// its own: there 1 means that it was made, and something is slower.
var failCode = 1

// fail says what went wrong and ends the program, our browser with it:
// os.Exit runs no deferred calls.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "devtools:", err)
	closeBrowser()
	os.Exit(failCode)
}

// findPage is the WebSocket address of the browser's first page with part
// in its address; "" is in every one.
func findPage(part string) string {
	res, err := http.Get("http://" + addr + "/json")
	if err != nil {
		fail(err)
	}
	defer res.Body.Close()
	var tabs []struct {
		Type, URL, WebSocketDebuggerURL string
	}
	if err := json.NewDecoder(res.Body).Decode(&tabs); err != nil {
		fail(err)
	}
	for _, t := range tabs {
		if t.Type == "page" && strings.Contains(t.URL, part) {
			return t.WebSocketDebuggerURL
		}
	}
	fail(fmt.Errorf("the browser has no page open with %q in "+
		"its address", part))
	return ""
}

// answerLimit is how long the browser may take to answer a command: a
// page that loads anew never does, and then we give up, not hang. -starts
// sets its own: a page at work answers nothing till it is done.
var answerLimit = 20 * time.Second

type socket struct {
	c  net.Conn
	r  *bufio.Reader
	id int
	// heard is given what the browser says between the answers, if set
	heard func(message []byte)
}

// dial opens the WebSocket: an HTTP upgrade, then frames.
func dial(url string) (*socket, error) {
	path := strings.TrimPrefix(url, "ws://"+addr)
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	if err := c.SetDeadline(time.Now().Add(answerLimit)); err != nil {
		return nil, err
	}
	key := make([]byte, 16)
	rand.Read(key)
	fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\n"+
		"Connection: Upgrade\r\nSec-WebSocket-Key: %s\r\n"+
		"Sec-WebSocket-Version: 13\r\n\r\n",
		path, addr, base64.StdEncoding.EncodeToString(key))
	r := bufio.NewReader(c)
	res, err := http.ReadResponse(r, nil)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 101 {
		return nil, fmt.Errorf("the browser's answer: %s", res.Status)
	}
	return &socket{c: c, r: r}, nil
}

// call sends one command and waits for its answer, past any events.
func (s *socket) call(method string, params, result any) {
	// fails only on a closed socket, and then the write does too
	_ = s.c.SetDeadline(time.Now().Add(answerLimit))
	s.id++
	msg, _ := json.Marshal(map[string]any{
		"id": s.id, "method": method, "params": params,
	})
	if err := s.write(msg); err != nil {
		fail(err)
	}
	for {
		b, err := s.read()
		if err != nil {
			fail(err)
		}
		var a struct {
			ID     int
			Result json.RawMessage
			Error  json.RawMessage
		}
		if json.Unmarshal(b, &a) != nil || a.ID != s.id {
			if s.heard != nil {
				s.heard(b)
			}
			continue
		}
		if a.Error != nil {
			fail(fmt.Errorf("%s: %s", method, a.Error))
		}
		if err := json.Unmarshal(a.Result, result); err != nil {
			fail(fmt.Errorf("%s: %v", method, err))
		}
		return
	}
}

// write sends one text frame; a client's frames are masked.
func (s *socket) write(p []byte) error {
	h := []byte{0x81}
	switch n := len(p); {
	case n < 126:
		h = append(h, 0x80|byte(n))
	case n < 1<<16:
		h = append(h, 0x80|126, byte(n>>8), byte(n))
	default:
		h = append(h, 0x80|127)
		h = binary.BigEndian.AppendUint64(h, uint64(n))
	}
	var mask [4]byte
	rand.Read(mask[:])
	h = append(h, mask[:]...)
	for i, b := range p {
		h = append(h, b^mask[i%4])
	}
	_, err := s.c.Write(h)
	return err
}

// read gives the next whole message, its fragments put together.
func (s *socket) read() ([]byte, error) {
	var msg []byte
	for {
		var h [2]byte
		if _, err := io.ReadFull(s.r, h[:]); err != nil {
			return nil, err
		}
		n := uint64(h[1] & 0x7f)
		switch n {
		case 126:
			var l [2]byte
			if _, err := io.ReadFull(s.r, l[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(l[:]))
		case 127:
			var l [8]byte
			if _, err := io.ReadFull(s.r, l[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(l[:])
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(s.r, p); err != nil {
			return nil, err
		}
		switch h[0] & 0x0f {
		case 0, 1, 2: // a part of a message
			msg = append(msg, p...)
			if h[0]&0x80 != 0 {
				return msg, nil
			}
		case 8:
			return nil, io.EOF
		}
	}
}
