package main

// Guests who got an account, counted once.
//
// The browser sends a guest's logs under a random id, and an account's
// under the account. One who gets an account takes the logs along, and
// the guest's document stays as it was that day:
//
//	guest     1 2 3
//	account   1 2 3 4 5
//
// Nothing says that the two are one. But the lines are the same, to the
// millisecond, and no two people have such a line in common. So a line
// that lies in an account is not counted for a guest too, and a guest
// with no other lines is that account, and no player of their own.
//
// Two things follow. One who has signed out and plays on is a guest
// again, with the new lines alone. And a guest who only played what is
// not logged (key signatures, whole and half steps) can't be known again.

import (
	"slices"
	"strings"
)

// lineMark is what tells a line from all others, whoever has it.
type lineMark struct {
	nanos                             int64
	kind, shape, chosen, root, millis int
}

func (a answer) mark() lineMark {
	return lineMark{a.Time.UnixNano(), a.Kind, a.Shape, a.Chosen,
		a.Root, a.Millis}
}

// mark has a kind that no answer has.
func (r toneRound) mark() lineMark {
	return lineMark{r.Time.UnixNano(), -1, r.Shape, 0, r.Root, r.Millis}
}

// countOnce takes the lines that an account has too from the guests, and
// the guests who have no other. Their documents are not touched.
func (l *logs) countOnce() {
	inAccount := map[lineMark]bool{}
	for player, list := range l.answers {
		if strings.HasPrefix(player, accountMark) {
			for _, a := range list {
				inAccount[a.mark()] = true
			}
		}
	}
	for player, list := range l.tones {
		if strings.HasPrefix(player, accountMark) {
			for _, r := range list {
				inAccount[r.mark()] = true
			}
		}
	}
	for player := range l.answers {
		if !strings.HasPrefix(player, guestMark) {
			continue
		}
		before := len(l.answers[player]) + len(l.tones[player])
		l.answers[player] = slices.DeleteFunc(l.answers[player],
			func(a answer) bool { return inAccount[a.mark()] })
		l.tones[player] = slices.DeleteFunc(l.tones[player],
			func(r toneRound) bool { return inAccount[r.mark()] })
		left := len(l.answers[player]) + len(l.tones[player])
		if before > 0 && left == 0 {
			l.gotAccount[player] = true
			delete(l.answers, player)
			delete(l.tones, player)
			delete(l.unread, player) // the account has them too
		}
	}
}
