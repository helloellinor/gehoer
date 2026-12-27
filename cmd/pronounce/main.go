// pronounce is a tool for finding how the voice should be given the interval
// names, so they come out right: a page with a row for every recording of
// an interval name or a word of one. Play the one the game has, try other
// spellings (an accent, a sentence round it: «Det var ein | oktav.» keeps
// only what comes after the bar), and keep the one that sounds right: it
// goes into packaging/uttale.json, which cmd/voicelines reads, and the
// recording in assets/stemme is made again from it at once.
//
// Run from the project folder: go run ./cmd/pronounce  (then open
// http://localhost:8621). Not part of the game.
//
// Two more things it does:
//
//   - http://localhost:8621/nye plays the new recordings one after another,
//     once «Klar» is pressed, and marks the wrong ones (new.go).
//   - go run ./cmd/pronounce -azure makes the recordings that are missing,
//     with the pronunciation in IPA (make.go, azure.go). With -dry it only
//     prints what it would ask for.
package main

import (
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"gehoer/internal/drill"
	"gehoer/internal/game"
	"gehoer/internal/voice"
)

//go:embed page.html
var side []byte

const chosenFile = "packaging/uttale.json"

type row struct {
	Slug string `json:"slug"`
	Text string `json:"tekst"`
}

var mu sync.Mutex // one writer of uttale.json at a time

// chosen is what uttale.json holds; none while it is missing. A broken
// one is an error, so it is not written over.
func chosen() (map[string]string, error) {
	m := map[string]string{}
	data, err := os.ReadFile(chosenFile)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", chosenFile, err)
	}
	return m, nil
}

// rows are the lines that name intervals: their words, all of them
// interval words, once the frame round a falling word is taken off.
func rows() ([]row, error) {
	words := voice.IntervalWords()
	pick, err := chosen()
	if err != nil {
		return nil, err
	}
	var out []row
	for _, l := range game.VoiceLines() {
		slug, text, _ := strings.Cut(l, "\t")
		if t, ok := pick[slug]; ok {
			text = t
		}
		bare := text
		if _, after, ok := strings.Cut(bare, " | "); ok {
			bare = after
		}
		ws := strings.Fields(strings.ToLower(bare))
		all := len(ws) > 0 && len(ws) <= 2
		for _, w := range ws {
			if !words[strings.TrimRight(w, ".,!?")] {
				all = false
			}
		}
		if all {
			out = append(out, row{slug, text})
		}
	}
	return out, nil
}

// say has the voice say text into out (packaging/stemme.py --prov).
func say(text, out string) error {
	tmp := out + ".ny.mp3"
	cmd := exec.Command("uv", "run", "--quiet", "--with", "edge-tts",
		"python", "packaging/stemme.py", "--prov", text, tmp)
	if b, err := cmd.CombinedOutput(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("%v: %s", err, b)
	}
	return os.Rename(tmp, out)
}

func main() {
	port := flag.Int("port", 8621, "")
	since := flag.String("since", "origin/main",
		"/nye plays the recordings made after this commit")
	record := flag.Bool("azure", false,
		"make the missing recordings through Azure Speech, and stop")
	dry := flag.Bool("dry", false,
		"with -azure: print what would be asked, and ask nothing")
	flag.Parse()
	drill.BuildShapes()
	if *record {
		if err := recordMissing(*dry); err != nil {
			log.Fatal(err)
		}
		return
	}
	serveNew(*since)
	tries, _ := os.MkdirTemp("", "uttale")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(side) // a page gone away needs no more
	})
	http.HandleFunc("/rader", func(w http.ResponseWriter,
		r *http.Request) {
		rs, err := rows()
		if err != nil {
			http.Error(w, err.Error(),
				http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(rs) // as for the page
	})
	// the recording the game has now
	http.HandleFunc("/opptak/", func(w http.ResponseWriter, r *http.Request) {
		slug := filepath.Base(strings.TrimPrefix(r.URL.Path, "/opptak/"))
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join("assets/stemme", slug))
	})
	// a try: made once per spelling, kept while the tool runs
	http.HandleFunc("/prov", func(w http.ResponseWriter, r *http.Request) {
		text := r.FormValue("tekst")
		sum := sha1.Sum([]byte(text))
		name := hex.EncodeToString(sum[:8]) + ".mp3"
		out := filepath.Join(tries, name)
		if _, err := os.Stat(out); err != nil {
			if err := say(text, out); err != nil {
				http.Error(w, err.Error(),
					http.StatusBadGateway)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, out)
	})
	// keep a spelling: into uttale.json, and the game's recording made from it
	http.HandleFunc("/bruk", func(w http.ResponseWriter, r *http.Request) {
		slug, text := filepath.Base(r.FormValue("slug")), r.FormValue("tekst")
		if slug == "" || text == "" {
			http.Error(w, "slug og tekst", 400)
			return
		}
		out := filepath.Join("assets/stemme", slug+".mp3")
		if err := say(text, out); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		m, err := chosen()
		if err != nil {
			http.Error(w, err.Error(),
				http.StatusInternalServerError)
			return
		}
		m[slug] = text
		data, _ := json.MarshalIndent(m, "", "  ")
		err = os.WriteFile(chosenFile, append(data, '\n'), 0o644)
		if err != nil {
			http.Error(w, err.Error(),
				http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	log.Printf("pronounce: http://localhost:%d and /nye", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", *port), nil))
}
