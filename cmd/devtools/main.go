// Devtools asks Chrome on the phone about the Gehør page, over its
// debugging socket:
// `adb forward tcp:9222 localabstract:chrome_devtools_remote`.
// With -iphone8 it starts a Chromium of its own on this machine instead.
//
//	go run ./cmd/devtools 'document.fullscreenElement'
//	                                        evaluates in the page
//	go run ./cmd/devtools -image fil.png    the page as Chrome draws it
//	go run ./cmd/devtools -iphone8          does the page open, and how
//	                                        fast, on an iPhone 8
//	                                        (iphone8.go)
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

// Chrome's debugging socket: the phone's, through adb, unless -iphone8
// starts a Chromium of its own
var addr = "localhost:9222"

func main() {
	picture := flag.String("image", "",
		"write the page as a PNG to this file")
	phone := flag.Bool("iphone8", false, "open the page as an iPhone 8 "+
		"would, and time it (iphone8.go)")
	flag.Parse()
	if *phone {
		target := "build/tinyweb-side"
		if flag.NArg() > 0 {
			target = flag.Arg(0)
		}
		iphone8(target)
		return
	}
	ws, err := dial(pageURL())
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

func fail(err error) {
	fmt.Fprintln(os.Stderr, "devtools:", err)
	os.Exit(1)
}

// pageURL finds the Gehør tab among Chrome's pages.
func pageURL() string {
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
		if t.Type == "page" && strings.Contains(t.URL, "gehoer") {
			return t.WebSocketDebuggerURL
		}
	}
	fail(fmt.Errorf("inga Gehør-side open i Chrome"))
	return ""
}

type socket struct {
	c  net.Conn
	r  *bufio.Reader
	id int
}

// dial opens the WebSocket: an HTTP upgrade, then frames.
func dial(url string) (*socket, error) {
	path := strings.TrimPrefix(url, "ws://"+addr)
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	// a page that loads anew never answers: give up, do not hang
	if err := c.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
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
		return nil, fmt.Errorf("svaret frå Chrome: %s", res.Status)
	}
	return &socket{c: c, r: r}, nil
}

// call sends one command and waits for its answer, past any events.
func (s *socket) call(method string, params, result any) {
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
