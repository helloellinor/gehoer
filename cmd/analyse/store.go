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
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

// read gives the logs of one player, or of all when player is "", each
// by the player's name. A player who is not there is not in the maps.
//
// One person may be several players: the same one with the Mac's game,
// with an account, and as a guest before signing in. Their guest's
// document stays when they get an account, and has the same answers up
// to then, so for all players together those count twice.
func (s *store) read(player string) (map[string][]answer,
	map[string][]toneRound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	answers := map[string][]answer{}
	tones := map[string][]toneRound{}
	for _, name := range s.localPlayers() {
		if player != "" && name != player {
			continue
		}
		dir := filepath.Join(s.folder, name)
		answers[name] = readLines[answer](
			filepath.Join(dir, answersFile))
		tones[name] = readLines[toneRound](
			filepath.Join(dir, tonesFile))
	}
	for _, name := range s.serverPlayers() {
		if player != "" && name != player {
			continue
		}
		if d, ok := s.document(name); ok {
			answers[name] = parseLines[answer](d.file(answersFile))
			tones[name] = parseLines[toneRound](d.file(tonesFile))
		}
	}
	return answers, tones
}

// add writes the new lines of a log a player sends, and tells how many
// they were. Lines that are there already are passed over, so it is
// safe to send the whole log again. device is written on those that do
// not say where they are from.
//
// The progress is not a log: it is written over, and counts as one.
func (s *store) add(player, file string, data []byte,
	device string) (int, error) {
	if !localName.MatchString(player) {
		return 0, fmt.Errorf("ugyldig spelarnamn")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.folder, player, file)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	var added bytes.Buffer
	n := 0
	switch file {
	case answersFile:
		for _, a := range readLines[answer](path) {
			seen[a.key()] = true
		}
		for _, a := range parseLines[answer](data) {
			if seen[a.key()] || a.Time.IsZero() {
				continue
			}
			if a.Device == "" {
				a.Device = device
			}
			seen[a.key()] = true
			line, _ := json.Marshal(a)
			added.Write(append(line, '\n'))
			n++
		}
	case tonesFile:
		for _, r := range readLines[toneRound](path) {
			seen[r.key()] = true
		}
		for _, r := range parseLines[toneRound](data) {
			if seen[r.key()] || r.Time.IsZero() {
				continue
			}
			if r.Device == "" {
				r.Device = device
			}
			seen[r.key()] = true
			line, _ := json.Marshal(r)
			added.Write(append(line, '\n'))
			n++
		}
	case progressFile:
		if !json.Valid(data) {
			return 0, fmt.Errorf("ugyldig framgang")
		}
		return 1, os.WriteFile(path, data, 0o644)
	default:
		return 0, fmt.Errorf("ukjend fil %q", file)
	}
	if n == 0 {
		return 0, nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	_, err = f.Write(added.Bytes())
	return n, err
}
