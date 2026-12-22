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
	// Freezes let a streak live over missed days until 2026-12-18. The
	// game has none now, but an old file may still say some.
	Freezes int `json:"freezes"`
}

// readProgress reads it. One that is missing or broken, or has a number
// no one can have won, says nothing: then nothing is won.
func readProgress(data []byte) progress {
	var p progress
	if json.Unmarshal(data, &p) != nil {
		return progress{}
	}
	for _, n := range []int{p.Stars, p.XP, p.BestLevel, p.StreakDays,
		p.Freezes} {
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
	Streak     int // the one that lives today, 0 when it is broken
	StreakDays int // the last one, broken or not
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
		p := s.player(name, now)
		p.count(l.answers[name])
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b player) int {
		return cmp.Or(b.LastPlayed.Compare(a.LastPlayed),
			cmp.Compare(a.Name, b.Name))
	})
	return out
}

// player is who the player is, and what the game says they have won.
func (s *store) player(name string, now time.Time) player {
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
	p.Streak, p.StreakDays = liveStreak(won, now), won.StreakDays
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

// liveStreak is the streak's days if it still lives, else 0. The game
// breaks a streak only when the player opens it again, so the file of
// one who has gone away says it goes on.
//
// It lives when its last day was today or yesterday, by the clock here,
// or longer ago with freezes. That is a guess at what the game will
// say: the game goes by the player's clock (drill.NoDayMissed), which is
// not known here.
func liveStreak(p progress, now time.Time) int {
	if p.StreakDays == 0 || p.StreakLast == "" {
		return 0
	}
	last, err := time.ParseInLocation("2006-01-02", p.StreakLast,
		now.Location())
	if err != nil {
		return 0
	}
	days := int(now.Sub(last).Hours() / 24)
	if days <= 1+p.Freezes {
		return p.StreakDays
	}
	return 0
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
