package game

import (
	"errors"
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// syncing keeps the progress in step with the player's account, where
// they have signed in (Platform.Account, drill.Sync). It is asked for as
// the game starts, after each round, and when the player turns to another
// window or app and comes back.
//
// The net is asked on a thread of its own, one time at once, and the game
// never waits for it. What comes back is put in place only where no round
// is on: at home, and in the list of lessons. Without net nothing
// happens, and nothing is said; the next round asks again.
type syncing struct {
	account string // whose the files are; "" until it is asked
	refused string // the account that no longer knows this device
	due     bool
	under   chan synced // the one under way, or nil
	got     *synced     // come back, and not put in place yet

	playing, away bool // as of the last frame
}

// synced is what one exchange came to.
type synced struct {
	account drill.Account
	sent    drill.Sent
	reply   drill.Reply
	err     error
}

// windowAway tells whether the player has turned to something else.
var windowAway = func() bool { return !rl.IsWindowFocused() }

// finishSync puts another account's files in place, if that was cut off.
// It is called before anything saved is read.
func finishSync() {
	if platform.Account == nil {
		return
	}
	s, err := drill.SavedSync()
	if err == nil {
		err = s.Finish()
	}
	tellSync(err)
}

// tellSync tells the log of an error; the player is not told.
func tellSync(err error) {
	if err != nil {
		rl.TraceLog(rl.LogWarning, "%s",
			fmt.Sprintf("GEHOER: account: %v", err))
	}
}

// resting tells whether the screen is one where the progress may be
// replaced.
func (g *Game) resting() bool {
	return g.Screen == commons.ScreenHome ||
		g.Screen == commons.ScreenProgram
}

// inRound tells whether the screen is one that is played on.
func (g *Game) inRound() bool {
	switch g.Screen {
	case commons.ScreenExercise, commons.ScreenRhythm,
		commons.ScreenStep, commons.ScreenKeySig:
		return true
	}
	return false
}

// syncAccount is called at the start of each frame, before the frame's
// batch: all that was played is then saved.
func (g *Game) syncAccount() {
	if platform.Account == nil {
		return
	}
	s := &g.syncing
	playing, away := g.inRound(), windowAway()
	if s.playing && !playing || away != s.away {
		s.due = true
	}
	s.playing, s.away = playing, away

	if s.under != nil {
		select {
		case got := <-s.under:
			s.under, s.got = nil, &got
		default:
			return
		}
	}
	saved, err := drill.SavedSync()
	if err != nil {
		return // nothing is saved here
	}
	account := platform.Account()
	if account == nil {
		s.account, s.refused, s.got = "", "", nil
		return
	}
	if id := account.ID(); id != s.account {
		s.got = nil // it was another's
		if !g.resting() {
			return
		}
		g.signedIn(saved, id)
	}
	if s.got != nil {
		if g.resting() {
			got := *s.got
			s.got = nil
			g.takeIn(saved, got)
		}
		return
	}
	if s.due && s.refused != s.account {
		s.due = false
		s.under = make(chan synced, 1)
		go exchange(saved, account, s.under)
	}
}

// signedIn makes the files the account's.
func (g *Game) signedIn(saved drill.Sync, id string) {
	s := &g.syncing
	s.account, s.refused, s.due = id, "", true
	changed, err := saved.SignedIn(id)
	if err != nil {
		tellSync(err)
		s.refused = id // till the next start
	}
	if changed {
		g.readAnew()
	}
}

func exchange(saved drill.Sync, account drill.Account, to chan<- synced) {
	r := synced{account: account}
	r.sent, r.err = saved.Gather(account.ID(), account.Device())
	if r.err == nil {
		r.reply, r.err = account.Exchange(r.sent.Document)
	}
	to <- r
}

// takeIn puts what came back in place.
func (g *Game) takeIn(saved drill.Sync, r synced) {
	if errors.Is(r.err, drill.ErrSignedOut) {
		g.syncing.refused = g.syncing.account
	}
	if r.err != nil {
		tellSync(r.err)
		return // the next round asks again
	}
	changed, err := saved.TakeIn(r.sent, r.reply, r.account.Device())
	if errors.Is(err, drill.ErrPlayed) {
		g.syncing.due = true // all is sent again, and joined there
		return
	}
	tellSync(err)
	if changed {
		g.readAnew()
	}
}

// readAnew reads the progress and the cards from their files, and counts
// anew what is counted from them.
func (g *Game) readAnew() {
	g.Progress.Reload()
	g.Cards.Reload()
	g.readAnswers()
	g.scheduleReminder()
}
