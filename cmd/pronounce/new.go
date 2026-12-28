package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gehoer/internal/game"
)

// The page /nye: the new recordings, played one after another once the
// listener is ready, each with a mark for one that is said wrong. The
// marks are kept in badFile, for whoever makes the recordings again.

//go:embed new.html
var newPage []byte

// badFile is in build/, which git leaves out: the marks are of use only
// till the recordings are made again.
const badFile = "build/bad-lines.json"

// newLine is a new recording, as the page has it.
type newLine struct {
	Slug     string `json:"slug"`
	Text     string `json:"text"`
	Language string `json:"language"` // nn, nb or en
	// Print is of the recording's sound: made again, it is another
	Print string `json:"print"`
	Bad   bool   `json:"bad"`
}

// git runs git and gives the lines it prints.
func git(args ...string) ([]string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

// newLines are the lines whose recording is not among those of the commit
// since. A recording is known by its content, so one that has only got
// another name is not new.
func newLines(since string) ([]newLine, error) {
	known := map[string]bool{}
	tree, err := git("ls-tree", since, recordings+"/")
	if err != nil {
		return nil, err
	}
	for _, l := range tree {
		// mode, «blob», the content's hash, and after a tab the path
		if f := strings.Fields(l); len(f) >= 3 {
			known[f[2]] = true
		}
	}
	files, err := filepath.Glob(recordings + "/*.mp3")
	if err != nil || len(files) == 0 {
		return nil, errors.Join(err, errors.New("no recordings: "+
			"run this from the project folder"))
	}
	prints, err := git(append([]string{"hash-object", "--"}, files...)...)
	if err != nil {
		return nil, err
	}
	fresh := map[string]string{} // the content's hash, by the slug
	for i, f := range files {
		if !known[prints[i]] {
			slug := strings.TrimSuffix(filepath.Base(f), ".mp3")
			fresh[slug] = prints[i]
		}
	}
	bad, err := readBad()
	if err != nil {
		return nil, err
	}
	out := []newLine{} // none is [] on the page, not null
	for _, l := range game.VoiceLines() {
		slug, text, _ := strings.Cut(l, "\t")
		print, ok := fresh[slug]
		if !ok {
			continue
		}
		text, _, _ = strings.Cut(text, " <| ")
		if _, last, ok := strings.Cut(text, " | "); ok {
			text = last
		}
		text, _ = written(text)
		out = append(out, newLine{Slug: slug, Text: text,
			Language: languageOf(slug), Print: print,
			Bad: bad[slug] == print})
	}
	return out, nil
}

// languageOf is the language of a line, by its file's name.
func languageOf(slug string) string {
	switch {
	case strings.HasPrefix(slug, "en-"):
		return "en"
	case strings.HasPrefix(slug, "fr-"):
		return "fr"
	case strings.HasPrefix(slug, "bm-"):
		return "nb"
	}
	return "nn"
}

// readBad gives the marked recordings: the sound's print by the slug, so a
// recording made again is not marked for what the old one had wrong.
func readBad() (map[string]string, error) {
	bad := map[string]string{}
	data, err := os.ReadFile(badFile)
	if errors.Is(err, fs.ErrNotExist) {
		return bad, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &bad); err != nil {
		return nil, fmt.Errorf("%s: %w", badFile, err)
	}
	return bad, nil
}

// markBad sets or takes away the mark on a recording.
func markBad(slug, print string, on bool) error {
	mu.Lock()
	defer mu.Unlock()
	bad, err := readBad()
	if err != nil {
		return err
	}
	if on {
		bad[slug] = print
	} else {
		delete(bad, slug)
	}
	data, err := json.MarshalIndent(bad, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(badFile), 0o755); err != nil {
		return err
	}
	return os.WriteFile(badFile, append(data, '\n'), 0o644)
}

// serveNew puts the page and what it asks for on the server.
func serveNew(since string) {
	fail := func(w http.ResponseWriter, err error) {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	http.HandleFunc("GET /nye", func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(newPage) // a page gone away needs no more
	})
	http.HandleFunc("GET /nye/lines", func(w http.ResponseWriter,
		_ *http.Request) {
		lines, err := newLines(since)
		if err != nil {
			fail(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(lines) // as for the page
	})
	http.HandleFunc("POST /nye/mark", func(w http.ResponseWriter,
		r *http.Request) {
		err := markBad(r.FormValue("slug"), r.FormValue("print"),
			r.FormValue("bad") == "true")
		if err != nil {
			fail(w, err)
		}
	})
}
