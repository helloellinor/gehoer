package main

// The list of players: who they are, what the game says they have won,
// and how much they have played.

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// progress is what the list needs of framgang.json, which the game
// writes (drill.Progress).
type progress struct {
	Stars      int    `json:"stars"`
	XP         int    `json:"xp"`
	BestLevel  int    `json:"bestLevel"`
	StreakDays int    `json:"streakDays"`
	StreakLast string `json:"streakLast"` // the last day, YYYY-MM-DD
}

// readProgress reads it. One that is missing or broken, or has a number
// no one can have won, says nothing: then nothing is won.
func readProgress(data []byte) progress {
	var p progress
	if json.Unmarshal(data, &p) != nil {
		return progress{}
	}
	for _, n := range []int{p.Stars, p.XP, p.BestLevel, p.StreakDays} {
		if n < 0 || n > 1e9 {
			return progress{}
		}
	}
	return p
}

// player is one line in the list.
type player struct {
	Name      string // as in the addresses: ola, @<id> or ~<id>
	ShortName string // as shown
	Guest     bool
	Made      time.Time // when the account was; zero for the others

	// from the progress, as the game last wrote it
	StreakDays int  // of the last streak, broken or not
	InStreak   bool // it goes on, by the player's own clock
	Unsure     bool // it may, but that clock is not known
	Stars      int
	XP         int
	Level      int

	// counted from the answers in the log. Exercises that are not
	// logged (key signatures, whole and half steps) are not in it.
	Answers    share
	Days       int // with at least one answer
	LastPlayed time.Time
}

// listPlayers is every player, the one who played last first, and those
// who never did by name. l is the logs of all of them.
func (s *store) listPlayers(l logs) []player {
	now := time.Now()
	var out []player
	for _, name := range s.allPlayers() {
		if l.gotAccount[name] {
			continue // is there already, as the account
		}
		p := s.player(name, l.clocks[name], now)
		p.count(l.answers[name])
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b player) int {
		return cmp.Or(b.LastPlayed.Compare(a.LastPlayed),
			cmp.Compare(a.Name, b.Name))
	})
	return out
}

// player is who the player is, and what the game says they have won. c is
// their clock.
func (s *store) player(name string, c playerClock, now time.Time) player {
	d, onServer := s.document(name)
	p := player{Name: name, ShortName: shownName(name, d)}
	saved := d.file(progressFile)
	if !onServer {
		saved, _ = os.ReadFile(
			filepath.Join(s.folder, name, progressFile))
	} else if id, ok := strings.CutPrefix(name, accountMark); ok {
		p.Made = s.accountMade(id)
	} else {
		p.Guest = true
	}

	won := readProgress(saved)
	streak := streakAt(won, c, now)
	p.InStreak, p.Unsure = streak == streakAlive, streak == streakUnsure
	p.StreakDays = won.StreakDays
	p.Stars, p.XP, p.Level = won.Stars, won.XP, won.BestLevel
	return p
}

// count is what the player's answers say of them.
func (p *player) count(answers []answer) {
	days := map[string]bool{}
	for _, a := range answers {
		p.Answers.add(a.right())
		days[a.date()] = true
		if a.Time.After(p.LastPlayed) {
			p.LastPlayed = a.Time
		}
	}
	p.Days = len(days)
}

// shownName is what the page calls a player: the name they have chosen,
// which is in their document, or else shortName. A guest can send a name
// of any length, so only the start of a long one is shown.
func shownName(name string, d document) string {
	if d.Name == "" {
		return shortName(name)
	}
	if letters := []rune(d.Name); len(letters) > longestName {
		return string(letters[:longestName]) + "…"
	}
	return d.Name
}

const longestName = 40

// shortName is the start of an account's or a guest's long id. A local
// player's name is short already.
func shortName(name string) string {
	_, marked := documentFolders[name[:min(1, len(name))]]
	if marked && len(name) > 7 {
		return name[:7]
	}
	return name
}
