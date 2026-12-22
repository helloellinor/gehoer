package main

// Where the logs lie. They come two ways:
//
//   - a folder of our own (-data), one folder for each player who sends
//     logs from the Mac's game and the phone's (`analyse hent`);
//   - the folder of the game's server (-lagring), with a document for
//     each account and each guest (documents.go). It is only read.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"sync"
)

// store is all the folders the program reads.
type store struct {
	folder string // -data
	server string // -lagring; "" when there is none
	visits string // -besok, a file; "" when there is none

	mu sync.Mutex // held while the logs in folder are read or written
}

// localName is what a player in our own folder can be called. The name
// is a folder's name as well, so it can't lead out of ours.
var localName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// localPlayers are those in our own folder.
func (s *store) localPlayers() []string {
	entries, _ := os.ReadDir(s.folder)
	var out []string
	for _, e := range entries {
		if e.IsDir() && localName.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// allPlayers are the local ones, the accounts and the guests.
func (s *store) allPlayers() []string {
	return append(s.localPlayers(), s.serverPlayers()...)
}

// known reports whether there is a player of this name. The names that
// come with a request are looked up so, and never made into a path.
func (s *store) known(player string) bool {
	return slices.Contains(s.allPlayers(), player)
}

// logs are the lines of the players' two logs, by the player's name.
type logs struct {
	answers map[string][]answer
	tones   map[string][]toneRound
	unread  int // lines that could not be counted (parseLog)
}

func (l *logs) add(player string, answers, tones []byte) {
	a, badAnswers := parseLog[answer](answers)
	t, badTones := parseLog[toneRound](tones)
	for i := range a {
		a[i].Midi = nil // nothing here asks for it
	}
	l.answers[player], l.tones[player] = a, t
	l.unread += badAnswers + badTones
}

// read gives the logs of one player, or of all when player is "". A
// player who is not there is not in the maps.
//
// One person may be several players: the same one with the Mac's game,
// with an account, and as a guest before signing in. Their guest's
// document stays when they get an account, and has the same answers up
// to then, so for all players together those count twice.
func (s *store) read(player string) logs {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := logs{answers: map[string][]answer{},
		tones: map[string][]toneRound{}}
	for _, name := range s.localPlayers() {
		if player != "" && name != player {
			continue
		}
		dir := filepath.Join(s.folder, name)
		answers, _ := os.ReadFile(filepath.Join(dir, answersFile))
		tones, _ := os.ReadFile(filepath.Join(dir, tonesFile))
		out.add(name, answers, tones)
	}
	for _, name := range s.serverPlayers() {
		if player != "" && name != player {
			continue
		}
		if d, ok := s.document(name); ok {
			out.add(name, d.file(answersFile), d.file(tonesFile))
		}
	}
	return out
}

// received is what came of a log that was sent.
type received struct {
	added  int // new lines
	unread int // lines that could not be read, and were not kept
}

// add writes the new lines of a log a player sends. Lines that are there
// already are passed over, so it is safe to send the whole log again.
// device is written on those that do not say where they are from.
//
// The progress is not a log: it is written over, and counts as one line.
func (s *store) add(player, file string, data []byte,
	device string) (received, error) {
	if !localName.MatchString(player) {
		return received{}, fmt.Errorf("ugyldig spelarnamn")
	}
	switch device {
	case "", "mac", "telefon", "nett":
	default:
		return received{}, fmt.Errorf("ukjend eining %q", device)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.folder, player, file)
	switch file {
	case answersFile:
		return addLines[answer](path, data, device)
	case tonesFile:
		return addLines[toneRound](path, data, device)
	case progressFile:
		if !json.Valid(data) {
			return received{}, fmt.Errorf("ugyldig framgang")
		}
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err != nil {
			return received{}, err
		}
		return received{added: 1}, os.WriteFile(path, data, 0o644)
	}
	return received{}, fmt.Errorf("ukjend fil %q", file)
}

// addLines writes those of the lines in data that the log at path does
// not have, at its end. They are written plain, also when they came
// packed.
func addLines[T logLine](path string, data []byte,
	device string) (received, error) {
	kept, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return received{}, err // it must not get the same lines again
	}
	seen := map[string]bool{}
	old, _ := parseLog[T](kept)
	for _, line := range old {
		seen[line.key()] = true
	}
	var added bytes.Buffer
	var out received
	lines, unread := parseLog[T](data)
	out.unread = unread
	for _, line := range lines {
		if seen[line.key()] {
			continue
		}
		seen[line.key()] = true
		text, _ := json.Marshal(line.from(device))
		added.Write(append(text, '\n'))
		out.added++
	}
	if out.added == 0 {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return received{}, err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644)
	if err != nil {
		return received{}, err
	}
	_, err = f.Write(added.Bytes())
	return out, errors.Join(err, f.Close())
}
