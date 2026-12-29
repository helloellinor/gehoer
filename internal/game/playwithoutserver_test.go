package game

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// illAccount is an account whose server is ill: it says nothing, or fails
// at once. The game asks it on a thread of its own.
type illAccount struct {
	ill    chan struct{} // closed when the server is well again
	silent bool
	asked  chan struct{} // one for each question
	taken  chan []byte   // what was sent once it was well
}

func (a *illAccount) ID() string     { return "anna" }
func (a *illAccount) Device() string { return "test" }

func (a *illAccount) Exchange(document []byte) (drill.Reply, error) {
	a.asked <- struct{}{}
	select {
	case <-a.ill:
		a.taken <- document
		return drill.Reply{}, nil
	default:
	}
	if a.silent {
		select {
		case <-a.ill:
		case <-time.After(2 * time.Minute): // the app's own limit
		}
	}
	return drill.Reply{}, errors.New("the server is gone")
}

// playedRound is how a start and a round went.
type playedRound struct {
	start, middle, longest time.Duration // of the frames, but for start
}

// playsWithoutServer opens the whole game, plays a round in it and goes
// home, signed out and with a server that is ill. The start and the frames
// take as long in both, the points are kept, and they are sent when the
// server is well. It needs a window, and TestMain runs it on the main
// thread.
func playsWithoutServer() string {
	without, fault := playRound(nil)
	if fault != "" {
		return "signed out: " + fault
	}
	for _, silent := range []bool{true, false} {
		name := "a server that fails"
		if silent {
			name = "a server that never answers"
		}
		with, fault := playRound(&illAccount{silent: silent,
			ill:   make(chan struct{}),
			asked: make(chan struct{}, 1000),
			taken: make(chan []byte, 1000)})
		if fault != "" {
			return name + ": " + fault
		}
		fmt.Printf("%s: start %v, frames %v, longest %v;"+
			" signed out: %v, %v, %v\n", name, with.start, with.middle,
			with.longest, without.start, without.middle,
			without.longest)
		// the machine may be busy, but a wait would be of minutes
		const busy = 2 * time.Second
		if with.start > without.start+busy ||
			with.longest > without.longest+busy ||
			with.middle > 2*without.middle+20*time.Millisecond {
			return name + ": the game waits for it"
		}
	}
	return ""
}

// playRound plays with account a, or signed out where it is nil.
func playRound(a *illAccount) (went playedRound, fault string) {
	p := new(fakePlatform).Platform()
	if a != nil {
		p.Account = func() drill.Account { return a }
		p.Device = func() (string, error) { return a.Device(), nil }
	}
	begun := time.Now()
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return went, fault
	}
	FitScreen()
	went.start = time.Since(begun)

	seconds, wasAway := look.Seconds, windowAway
	defer func() {
		look.Seconds, windowAway, syncNow = seconds, wasAway, time.Now
	}()
	now := 100.0
	look.Seconds = func() float64 { return now }
	windowAway = func() bool { return false }
	var frames []time.Duration
	frame := func() {
		now += 1.0 / 30
		begun := time.Now()
		g.Update()
		g.Draw()
		frames = append(frames, time.Since(begun))
	}

	for range 10 {
		frame()
	}
	before := g.Progress.XP
	g.startBlitz()
	answered := 0
	for range 1500 { // under a minute, as the player counts
		frame()
		open := g.q.unlockAt > 0 && now > g.q.unlockAt+0.3
		switch {
		case !g.q.answered && open:
			g.answer(g.q.Choice)
			answered++
		case g.q.answered && len(g.Timeline.Events) == 0 &&
			g.Voice.Until < now:
			g.next()
		}
		if answered == 2 {
			break
		}
	}
	g.StopTones()
	g.Screen = commons.ScreenHome
	for range 10 {
		frame()
	}
	slices.Sort(frames)
	went.middle, went.longest = frames[len(frames)/2],
		frames[len(frames)-1]

	won := g.Progress.XP
	if answered < 2 || won <= before {
		return went, fmt.Sprintf("%d answers, from %d points to %d",
			answered, before, won)
	}
	if kept := drill.LoadProgress().XP; kept != won {
		return went, fmt.Sprintf("%d points are kept of %d", kept, won)
	}
	if a == nil {
		return went, ""
	}
	return went, a.wellAgain(g, won)
}

// wellAgain makes the server well: with no press, what was won is sent.
func (a *illAccount) wellAgain(g *Game, won int) string {
	if len(a.asked) == 0 {
		return "it was never asked"
	}
	close(a.ill)
	later := time.Now()
	syncNow = func() time.Time { return later }
	points := fmt.Appendf(nil, `\"xp\": %d`, won)
	for range 1000 {
		// longer than any wait there is between two questions
		later = later.Add(2 * latest)
		g.Update()
		select {
		case document := <-a.taken:
			if bytes.Contains(document, points) {
				return ""
			}
			return fmt.Sprintf("%d points were not in what was sent",
				won)
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	return "nothing was sent when the server was well again"
}

// playsWithoutServerOrExit is for TestMain.
func playsWithoutServerOrExit() {
	if fault := playsWithoutServer(); fault != "" {
		fmt.Println("FAIL playsWithoutServer:", fault)
		os.Exit(1)
	}
}
