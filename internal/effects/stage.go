package effects

import (
	"math"
	"math/rand"
	"slices"

	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Stage is all that plays over the screen for a moment: words that flash,
// points just won, sparks, stars that fly, and the picture's own shake
// and jump. It is given every place as a point on the canvas, and knows
// nothing of what stands there.
//
// Tick moves it on by a frame and plays its sounds; Draw only shows it.
// The zero Stage is empty and ready to use. Its lists are open to be read
// (the game's tests do); they are filled by the methods.
type Stage struct {
	Popups []Popup    // the words and the points, the oldest first
	Sparks []Spark    // the confetti
	Stars  []Star     // stars on their way to the bank
	Due    []DueSound // confetti still to come, its sound with it
	// FlashCentre is the middle of the last flash, where its sparks fly
	// from.
	FlashCentre rl.Vector2
	ShakeAt     float64 // when the picture was last shaken; 0: never
	JoltAt      float64 // when it last jumped; 0: never
	// burning is the picture of the words now burnt into the piano
	burning burning
}

// Spark is one piece of confetti: where it was thrown from, how fast it
// went, in canvas units a second, how large it is, and when it was thrown.
type Spark struct {
	X, Y, VX, VY, R float32
	At              float64
	Colour          rl.Color
}

// DueSound is a sound to be played when the confetti it goes with comes.
type DueSound struct {
	At   float64
	Clip *sound.Clip
}

// Star is a won star on its way to where the stars are kept.
type Star struct {
	From, To rl.Vector2
	At       float64
}

// Burst throws n sparks out from a point, at the time given, now or a
// little later. Their sound is played as they fly; with nil they are
// quiet.
func (s *Stage) Burst(from rl.Vector2, n int, colours []rl.Color,
	at float64, clip *sound.Clip) {
	switch {
	case clip == nil:
	case at <= look.Seconds()+0.01:
		clip.Play()
	default:
		s.Due = append(s.Due, DueSound{at, clip})
	}
	for range n {
		a := rand.Float64() * 2 * math.Pi
		v := 200 + rand.Float32()*300
		s.Sparks = append(s.Sparks, Spark{
			X: from.X, Y: from.Y,
			VX: v * float32(math.Cos(a)),
			VY: v*float32(math.Sin(a)) - 260,
			R:  3 + rand.Float32()*3, At: at,
			Colour: colours[rand.Intn(len(colours))],
		})
	}
}

// flightTime is how long a star takes to fly to the bank.
const flightTime = 0.7

// Fly sends a star from one point to another, and tells when it lands.
func (s *Stage) Fly(from, to rl.Vector2, at float64) (lands float64) {
	s.Stars = append(s.Stars, Star{From: from, To: to, At: at})
	return at + flightTime
}

// Clear takes the words and the sparks away at once.
func (s *Stage) Clear() { s.Popups, s.Sparks = nil, nil }

// Reset empties the stage, as it was at first. The picture of burnt words is
// kept, to be drawn over: it lives on the graphics card, and a lesson begun
// would leave one behind.
func (s *Stage) Reset() { *s = Stage{burning: s.burning} }

// ClearBefore takes away the words shown before the time at: those of a
// screen that was left, which has other things where they stand.
func (s *Stage) ClearBefore(at float64) {
	s.Popups = slices.DeleteFunc(s.Popups,
		func(p Popup) bool { return p.At < at })
}

// Tick plays the sounds now due, and drops the sparks, the words and the
// stars whose time is over.
func (s *Stage) Tick(now float64) {
	s.PlayDue(now)
	s.Sparks = slices.DeleteFunc(s.Sparks,
		func(p Spark) bool { return p.over(now) })
	s.Popups = slices.DeleteFunc(s.Popups,
		func(p Popup) bool { return p.over(now) })
	s.Stars = slices.DeleteFunc(s.Stars,
		func(f Star) bool { return f.over(now) })
}

// PlayDue plays the confetti's sounds whose moment has come.
func (s *Stage) PlayDue(now float64) {
	waiting := s.Due[:0]
	for _, d := range s.Due {
		if d.At <= now {
			d.Clip.Play()
		} else {
			waiting = append(waiting, d)
		}
	}
	s.Due = waiting
}

// Draw draws it all: the sparks, the words over them, and the stars over
// everything. The clock may have gone on a little since Tick, so what is
// over by now is passed by here too.
func (s *Stage) Draw(k *kit.Kit, now float64) {
	s.drawSparks(now)
	for i := range s.Popups {
		p := &s.Popups[i]
		if t := now - p.At; t >= 0 && !p.over(now) {
			p.draw(k, &s.burning, now)
		}
	}
	s.drawStars(now)
}

// Offset is how far the whole picture is moved now: from side to side for
// a moment after a shake, up and back after a jump.
func (s *Stage) Offset(now float64) rl.Vector2 {
	return rl.NewVector2(s.shake(now), -s.lift(now))
}

func (s *Stage) shake(now float64) float32 {
	const length = 0.4
	since := now - s.ShakeAt
	if s.ShakeAt == 0 || since > length {
		return 0
	}
	f := float32(1 - since/length)
	return 6 * f * float32(math.Sin(since*60))
}

func (s *Stage) lift(now float64) float32 {
	const length = 0.45
	since := now - s.JoltAt
	if s.JoltAt == 0 || since > length {
		return 0
	}
	t := since / length
	return float32(14 * math.Sin(t*math.Pi*3) * (1 - t))
}

// sparkLife is how long a spark flies, in seconds.
const sparkLife = 0.75

func (p Spark) over(now float64) bool {
	return float32(now-p.At) > sparkLife
}

func (s *Stage) drawSparks(now float64) {
	const gravity = 1400
	for _, p := range s.Sparks {
		t := float32(now - p.At)
		if t < 0 || p.over(now) {
			continue
		}
		x, y := p.X+p.VX*t, p.Y+p.VY*t+gravity*t*t/2
		c := p.Colour
		c.A = uint8(255 * (1 - t/sparkLife))
		AddSpark(x, y, p.R*(1-t/sparkLife*0.5), c)
	}
	DrawSparks()
}

// over reports whether the star has landed.
func (f Star) over(now float64) bool {
	return float32((now-f.At)/flightTime) >= 1
}

// drawStars draws the stars in flight: up in an arc, larger in the middle,
// gone when they land. They come into the bank from below, never down from
// above, where they would fall behind the title (the user, 2026-12-08).
func (s *Stage) drawStars(now float64) {
	for _, f := range s.Stars {
		t := float32((now - f.At) / flightTime)
		if t < 0 || f.over(now) {
			continue
		}
		e := 1 - (1-t)*(1-t) // fast off, soft landing
		// a curve bent under the bank: off on a slant, in straight
		// from below
		cx, cy := f.To.X, (f.From.Y+f.To.Y)/2
		x := (1-e)*(1-e)*f.From.X + 2*(1-e)*e*cx + e*e*f.To.X
		y := (1-e)*(1-e)*f.From.Y + 2*(1-e)*e*cy + e*e*f.To.Y
		r := 16 + 14*float32(math.Sin(float64(t)*math.Pi))
		material.DrawSugarStar(x, y, r, true)
	}
}
