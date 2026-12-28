package game

import (
	"errors"
	"fmt"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// syncing keeps the progress in step with the player's account, where
// they have signed in (Platform.Account, drill.Sync). It is asked for as
// the game starts, after each round, and when the player turns to another
// window or app and comes back.
//
// The net is asked on a thread of its own, one time at once, and the game
// never waits for it. What comes back is made ready there too, and is put
// in place only where no round is on: at home, and in the list of
// lessons. Without net nothing happens, and nothing is said; the next
// round asks again.
type syncing struct {
	account string // who is signed in; "" until it is asked
	// signedIn is the sign-in itself: the same player may sign in anew
	signedIn drill.Account
	// leaving is when the row was pressed, and shows «Logg ut»
	leaving time.Time
	refused string    // the account that no longer knows this device
	last    time.Time // when it last was in step
	due     bool
	// notTaken is when it last would not have what was sent
	// (drill.ErrRefused), and zero once it does
	notTaken time.Time
	under    chan synced  // the one under way, or nil
	fresh    *drill.Fresh // come back, and not put in place yet

	playing, away bool // as of the last frame
}

// synced is what one exchange came to.
type synced struct {
	account string
	fresh   *drill.Fresh // nil when there is nothing to put in place
	err     error
}

// askAgain is how long the game waits when what it sends is refused. It
// is most often too much, and then all of it goes over the net in vain.
const askAgain = time.Hour

// mayAsk tells whether the account may be asked now.
func (s *syncing) mayAsk() bool {
	return s.refused != s.account && (s.notTaken.IsZero() ||
		time.Since(s.notTaken) > askAgain)
}

// accountState is how it is with the account, for its row in the
// settings. Without net nothing is said: only the time stands.
func (g *Game) accountState() (menus.AccountState, bool) {
	s := &g.syncing
	if s.account == "" {
		return menus.AccountState{SignedOut: true},
			platform.SignIn != nil
	}
	ended := s.refused == s.account
	return menus.AccountState{Synced: s.last,
		Refused:   ended || !s.notTaken.IsZero(),
		SignedOut: ended,
		Leaving:   time.Since(s.leaving) < leavingShows}, true
}

const (
	// leavingShows is how long the row says «Logg ut» once pressed.
	leavingShows = 4 * time.Second
	// leavingAfter keeps a double tap from signing out.
	leavingAfter = 500 * time.Millisecond
)

// accountPressed is the account's row pressed. Signed out, the player signs
// in. Signed in, the account is asked at once, and the row says «Logg ut»
// for a little while: pressed again then, it does.
func (g *Game) accountPressed() {
	s := &g.syncing
	since := time.Since(s.leaving)
	switch {
	case s.account == "" || s.refused == s.account:
		if platform.SignIn != nil {
			platform.SignIn(g.Tongue.Code())
		}
	case since >= leavingShows:
		if platform.SignOut != nil {
			s.leaving = time.Now()
		}
		g.syncAgain()
	case since >= leavingAfter:
		s.leaving = time.Time{}
		platform.SignOut()
	}
}

// syncAgain asks at once, for the player pressed the account's row.
func (g *Game) syncAgain() {
	s := &g.syncing
	s.due = true
	if !s.notTaken.IsZero() {
		// still refused until it is taken
		s.notTaken = time.Now().Add(-2 * askAgain)
	}
}

// windowAway tells whether the player has turned to something else.
var windowAway = func() bool { return !rl.IsWindowFocused() }

// startSync puts another account's files in place, if that was cut off,
// and asks to be told when the player leaves. It is called before
// anything saved is read.
func (g *Game) startSync() {
	if platform.Account == nil {
		return
	}
	if platform.OnLeave != nil {
		platform.OnLeave(g.syncLeaving)
	}
	g.settingsPage.Account = g.accountState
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
			s.under = nil
			g.syncedNow(got)
		default:
			return
		}
	}
	account := platform.Account()
	if account == nil {
		s.dropFresh()
		s.account, s.refused, s.notTaken = "", "", time.Time{}
		s.signedIn, s.leaving = nil, time.Time{}
		return
	}
	if account != s.signedIn {
		s.signedIn, s.refused, s.due = account, "", true
	}
	if id := account.ID(); id != s.account {
		s.dropFresh() // it was another's
		s.account, s.refused, s.due = id, "", true
		s.notTaken, s.last = time.Time{}, time.Time{}
		if saved, err := drill.SavedSync(); err == nil {
			s.last = saved.Synced(id)
		}
	}
	if s.fresh != nil {
		if g.resting() {
			g.placeFresh()
		}
		return
	}
	if s.due && s.mayAsk() {
		s.start(account, nil)
	}
}

// syncLeaving is called as the player leaves the app, on a platform where
// the game then stands still until they are back. What is sent now still
// goes: only the game's own thread is stopped. It is between two frames,
// so all that was played is saved.
func (g *Game) syncLeaving() {
	account := platform.Account()
	s := &g.syncing
	if account == nil || account.ID() != s.account || !s.mayAsk() {
		return
	}
	s.dropFresh() // the account gives it again
	s.start(account, s.under)
	s.due = true // and again when they are back
}

// start asks the account, when the one under way before it is done.
func (s *syncing) start(account drill.Account, before chan synced) {
	saved, err := drill.SavedSync()
	if err != nil {
		return // nothing is saved here
	}
	s.due = false
	under := make(chan synced, 1)
	s.under = under
	go func() {
		if before != nil {
			if old := <-before; old.fresh != nil {
				old.fresh.Drop()
			}
		}
		fresh, err := exchange(saved, account)
		under <- synced{account.ID(), fresh, err}
	}()
}

func exchange(saved drill.Sync, account drill.Account) (*drill.Fresh,
	error) {
	fresh, err := saved.SignIn(account.ID())
	if err != nil || fresh != nil {
		return fresh, err
	}
	sent, err := saved.Gather(account.ID(), account.Device())
	if err != nil {
		return nil, err
	}
	reply, err := account.Exchange(sent.Document)
	if err != nil {
		return nil, err
	}
	return saved.Prepare(sent, reply, account.Device())
}

func (s *syncing) dropFresh() {
	if s.fresh != nil {
		s.fresh.Drop()
		s.fresh = nil
	}
}

// syncedNow takes what an exchange came to.
func (g *Game) syncedNow(got synced) {
	s := &g.syncing
	s.fresh = got.fresh
	if got.account != s.account {
		s.dropFresh()
		return
	}
	switch {
	case got.err == nil:
		if got.fresh != nil && got.fresh.Switched() {
			break // it was not asked yet
		}
		s.last, s.notTaken = time.Now(), time.Time{}
	case errors.Is(got.err, drill.ErrRefused):
		s.notTaken = time.Now()
		tellSync(got.err)
	case errors.Is(got.err, drill.ErrPlayed):
		s.due = true // all is sent again, and joined there
	case errors.Is(got.err, drill.ErrSignedOut):
		s.refused = s.account
		tellSync(got.err)
	default:
		tellSync(got.err) // the next round asks again
	}
}

// placeFresh puts what came back in place.
func (g *Game) placeFresh() {
	s := &g.syncing
	fresh := s.fresh
	s.fresh = nil
	err := fresh.Place(g.Progress, g.Cards)
	if errors.Is(err, drill.ErrPlayed) {
		s.due = true
		return
	}
	if err != nil {
		tellSync(err)
		return
	}
	s.due = s.due || fresh.Switched()
	g.mastery, g.DayBegan = fresh.Mastery, fresh.DayBegan
	g.scheduleReminder()
}
