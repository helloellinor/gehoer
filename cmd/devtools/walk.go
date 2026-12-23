package main

// The walk through the screens where a frame has most to do, by touches,
// as a player goes: home, the statistics, the medals, a lesson's question
// while it sounds, the moment after a right answer, and Spel. Each is
// timed for a while (timedFor).
//
// The game tells the page which screen it opens (page.go, marks), so a
// touch that led nowhere stops the walk: it never times the wrong screen
// in silence. Where a screen's buttons are, the walk is told in places
// below; move a button in the game, and it must be told anew.

import (
	"fmt"
	"os"
	"time"
)

const (
	// how long each screen is timed, and the moment after an answer:
	// until the points have counted up and the words are said
	timedFor  = time.Second
	answerFor = 2 * time.Second
	// in the question, a key of the piano goes down after this long: the
	// piano is drawn anew only when a key moves
	keyAfter = 400 * time.Millisecond
	// a page that opens at a touch, with no mark, is there by then
	settle = 200 * time.Millisecond
	// how long a screen may take to open, or an answer to be taken
	openLimit = 5 * time.Second
	// a wrong answer is no use here: as many questions are tried
	mostQuestions = 8
)

// screens are the names of what is timed, in the order they are walked.
var screens = []string{"home", "statistics", "medals", "question",
	"answer", "Spel"}

// places is where the walk touches the screen, held one way.
type places struct {
	back        point // the button in the corner, on every page but home
	performance point // «Yting» on the home screen, and there
	statistics  point // «Tal»
	medals      point // «Samling»
	intervals   point // «Intervall» on the home screen, there
	trebleClef  point // «G-nøkkel», and in its list
	firstLesson point
	choices     [2]point // the lesson's answers
	key         point    // a white key of the piano
	next        point    // «Neste»
	spel        point    // on the home screen
}

var (
	uprightPlaces = places{
		back: point{37, 33}, performance: point{187, 630},
		statistics: point{187, 270}, medals: point{187, 130},
		intervals:  point{187, 290},
		trebleClef: point{187, 130}, firstLesson: point{150, 102},
		choices: [2]point{{130, 387}, {244, 387}},
		key:     point{45, 560}, next: point{278, 632},
		spel: point{187, 175},
	}
	lyingPlaces = places{
		back: point{37, 33}, performance: point{552, 325},
		statistics: point{330, 130}, medals: point{115, 130},
		intervals:  point{552, 137},
		trebleClef: point{115, 130}, firstLesson: point{40, 92},
		choices: [2]point{{450, 160}, {530, 160}},
		key:     point{180, 340}, next: point{606, 314},
		spel: point{115, 137},
	}
)

// spot is a screen with the phone held one way.
type spot struct {
	Screen string
	Lying  bool
}

func (s spot) String() string {
	if s.Lying {
		return s.Screen + ", lying"
	}
	return s.Screen + ", upright"
}

// spots are all that is timed, in the order the report has them.
func spots() []spot {
	var all []spot
	for _, lying := range []bool{false, true} {
		for _, s := range screens {
			all = append(all, spot{s, lying})
		}
	}
	return all
}

// lap walks through every screen, from the home screen and back, with
// the phone upright and then lying down, and gives each one's frames, in
// milliseconds. With pictures, each screen is drawn to a file as its time
// is up.
func (p *page) lap(pictures bool) map[spot][]float64 {
	timed := map[spot][]float64{}
	for _, lying := range []bool{false, true} {
		p.turn(!lying)
		time.Sleep(settle)
		at := uprightPlaces
		if lying {
			at = lyingPlaces
		}
		watch := func(screen string, from float64) {
			s := spot{screen, lying}
			span := timedFor
			if screen == "answer" {
				span = answerFor
			}
			timed[s] = p.framesFrom(from, span)
			if pictures {
				p.picture(pictureOf(s))
			}
		}
		watch("home", p.now())

		p.touch(at.performance)
		watch("statistics", p.open("stats", at.statistics))
		p.open("home", at.back)
		watch("medals", p.open("collection", at.medals))
		p.open("home", at.back)
		p.touch(at.back)

		p.touch(at.intervals)
		p.open("program", at.trebleClef)
		asked := p.open("exercise", at.firstLesson)
		time.Sleep(keyAfter)
		p.tap(at.key)
		watch("question", asked)
		watch("answer", p.answerRight(at))
		p.open("program", at.back)
		p.open("home", at.back)
		p.touch(at.back)

		watch("Spel", p.open("exercise", at.spel))
		p.open("home", at.back)
	}
	return timed
}

// pictureOf is the file a screen is drawn to.
func pictureOf(s spot) string {
	way := "upright"
	if s.Lying {
		way = "lying"
	}
	return "build/iphone8/" + s.Screen + "-" + way + ".png"
}

// touch taps a button that opens a page the game does not tell of.
func (p *page) touch(at point) {
	p.tap(at)
	time.Sleep(settle)
}

// open taps a button that opens a screen, and gives the time it opened.
func (p *page) open(screen string, at point) float64 {
	since := p.now()
	p.tap(at)
	m, ok := p.waitFor("screen:"+screen, since, openLimit)
	if !ok {
		p.lost(fmt.Sprintf("a touch at %d,%d did not open %q",
			at.x, at.y, screen))
	}
	return m.At
}

// answerRight answers the lesson's questions, with one choice and the
// other in turn, until an answer is right, and gives its time.
func (p *page) answerRight(at places) float64 {
	for n := range mostQuestions {
		choice := at.choices[1-n%2]
		since := p.now()
		var m mark
		answered := false
		// no answer is taken before the question has sounded
		end := time.Now().Add(openLimit)
		for !answered && time.Now().Before(end) {
			p.tap(choice)
			m, answered = p.waitFor("answer", since,
				100*time.Millisecond)
		}
		if !answered {
			p.lost("no answer was taken")
		}
		if m.Value == 1 {
			return m.At
		}
		p.touch(at.next)
	}
	p.lost("no answer was right")
	return 0
}

// lost ends the program: the screen is not the one the walk was to be
// on. What it is instead is drawn to a file.
func (p *page) lost(why string) {
	const file = "build/iphone8/lost.png"
	p.picture(file)
	for _, e := range p.errors() {
		fmt.Fprintln(os.Stderr, "error in the page:", e)
	}
	fail(fmt.Errorf("lost on the way: %s (the screen: %s; "+
		"the buttons' places: cmd/devtools/walk.go)", why, file))
}
