// Package signature is Faste forteikn (Sak 183): the key signature of
// every key, and the relative minor that shares it (Norwegian:
// «parallell»).
//
// By turns the question goes both ways: the signs are shown and the key is
// named on the circle, or the key is named and its place, the number of
// signs, is chosen. The answer lights the major key and its relative minor
// together, one place on the circle, and the scale sounds.
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. What it needs of the game round it
// comes in through Frame. The questions and answers are in this file, the
// circle's discs and the drawing in draw.go. Which signs a key has is in
// internal/gamut.
package signature

import (
	"math/rand"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Page is the screen of key signatures: the state every screen shares, the
// frame the game draws round it, and the question that stands on it.
//
// The game keeps one Page and fills in State and Frame once, before the
// first frame.
type Page struct {
	// State is what every screen shares. It is embedded, so p.Player
	// and p.Tongue reach it directly.
	*commons.State

	// Frame is what the game around the page provides.
	Frame Frame

	// Question is the question on the screen. It is kept when the page
	// is left, so the key asked last does not come first the next time.
	Question Question

	lesson int // the lesson open, counted from 0
	places layout.Kept[layout.SignatureIn, layout.Signature]
}

// Frame is what the page needs from the game around it. An interface
// keeps the dependency one way: game knows signature, signature knows
// only this.
type Frame interface {
	// BackPressed reports whether the way back is asked: esc, or the
	// back button.
	BackPressed() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
	// Counted makes an answer count towards the day, as every answer in
	// the app does.
	Counted(right bool)
	// StaffRoom is the room a staff stands in: area on a phone, and on
	// the Mac the staff's own room, the same on every screen.
	StaffRoom(area rl.Rectangle) rl.Rectangle
}

// Question is a key, asked for by its signs or by its name.
type Question struct {
	Asked      bool // a key has been asked; before that, Place is no key
	Place      int  // the key's place on the circle: 0 is C
	Minor      bool // the minor key of that place is asked
	ToSign     bool // the name is shown, the signs are asked
	Shown      bool // answered: the truth is shown
	Chosen     int  // the place answered
	ChoseMinor bool // and its ring: the minor keys'
}

// maxSigns is the most signs the keys of each lesson have.
var maxSigns = [...]int{1, 3, 5, 6}

// Start opens the page and asks the first question of lesson n, either
// way.
func (p *Page) Start(n int) {
	p.lesson = n
	p.Screen = commons.ScreenKeySig
	p.Question.ToSign = rand.Intn(2) == 0 // Ask turns it the other way
	p.Ask()
}

// Holds reports whether the keys at a place are among the lesson's.
func (p *Page) Holds(place int) bool {
	n := gamut.Signs(place)
	return max(n, -n) <= maxSigns[p.lesson]
}

// Ask draws a key of the lesson, turning the question round. No key comes
// twice in a row; the first may be any of them.
func (p *Page) Ask() {
	q := &p.Question
	var places []int
	for place := range 12 {
		again := q.Asked && place == q.Place
		if p.Holds(place) && !again {
			places = append(places, place)
		}
	}
	q.Asked = true
	q.Place = places[rand.Intn(len(places))]
	q.Minor = rand.Intn(2) == 0
	q.ToSign = !q.ToSign
	q.Shown = false
	p.StopTones()
}

// KeyName is the name of the key asked: «Ess-dur», «c-moll».
func (p *Page) KeyName() string {
	major, minor := p.Tongue.CircleNames()
	if p.Question.Minor {
		return minor[p.Question.Place] + "-moll"
	}
	return major[p.Question.Place] + "-dur"
}

// Answer takes the place tapped and shows the truth. A question is
// answered once: a second answer would count to the day again.
func (p *Page) Answer(place int, minor bool) {
	q := &p.Question
	if q.Shown {
		return
	}
	q.Shown, q.Chosen, q.ChoseMinor = true, place, minor
	// right is the place: the key and its relative share it (Mood)
	p.Frame.Counted(place == q.Place)
	p.PlayScale()
}

// PlayScale sounds the asked key's scale, upwards.
func (p *Page) PlayScale() {
	p.StopTones()
	tonic := 60 + p.Question.Place*7%12 // seven half steps a place
	steps := []int{0, 2, 4, 5, 7, 9, 11, 12}
	if p.Question.Minor {
		tonic -= 3 // the relative minor: a minor third under
		steps = []int{0, 2, 3, 5, 7, 8, 10, 12}
	}
	if tonic > 66 {
		tonic -= 12 // round the middle of the keys
	}
	for i, s := range steps {
		p.PlayLater(tonic+s, 0.15+float64(i)*0.3)
	}
}

// Layout is where the parts of the page stand now. It is lent: look, and
// change nothing in it.
func (p *Page) Layout() *layout.Signature {
	in := layout.SignatureIn{Canvas: p.Canvas(),
		StaffW: layout.PageStaffW}
	if look.Touch {
		return p.places.From(in, layout.LaySignaturePhone)
	}
	in.Staff = p.Frame.StaffRoom(rl.Rectangle{}) // the Mac's own
	return p.places.From(in, layout.LaySignatureMac)
}

// Update takes a tap or a key: back, an answer, replay, or the next.
func (p *Page) Update() {
	p.PumpLater()
	if p.Frame.BackPressed() {
		p.StopTones()
		p.Screen = commons.ScreenProgram
		return
	}
	l := p.Layout()
	if !p.Question.Shown {
		for i, b := range p.Discs() {
			if p.Holds(i%12) && control.Pressed(b) {
				p.Answer(i%12, i >= 12)
				return
			}
		}
		return
	}
	if p.Frame.KeyHit(rl.KeySpace) || control.Pressed(l.Replay) {
		p.PlayScale()
	}
	if p.Frame.KeyHit(rl.KeyEnter) || p.Frame.KeyHit(rl.KeyKpEnter) ||
		control.Pressed(l.Next) {
		p.Ask()
	}
}
