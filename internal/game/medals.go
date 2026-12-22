package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The medals: every interval, chord and scale earns a medal as it is
// learnt, bronze, silver and gold. A medal is won by right answers to
// that very shape, wherever it was asked, and is never lost again.
// The rules are in internal/drill (mastery.go). Here answers are
// counted as they are given, and a new medal is said. The collection
// page that shows them is internal/menus, which reads the record
// through medalRecord.

// medalLooks is how each medal is said: its name, and the colour of the
// words.
var medalLooks = [...]struct {
	name   string
	colour rl.Color // set by colourMedals
}{
	drill.MedalBronze: {name: "Bronse"},
	drill.MedalSilver: {name: "Sølv"},
	drill.MedalGold:   {name: "Gull"},
}

// colourMedals gives each medal's words the colour of its metal: what a
// chip of it averages to. It is reckoned from a picture of the chip, so
// it is done once, as the game starts.
func colourMedals() {
	for i, name := range material.FaceMetals {
		medalLooks[drill.MedalBronze+i].colour =
			material.ChipColour(name)
	}
}

// readAnswers reads the answer log, once, as the game starts, for all
// that is counted from it: how well each shape is known, when today
// began, and the last right answers, which the streak may need. Shapes
// answered in the bass clef before it had cards get theirs.
func (g *Game) readAnswers() {
	answers := g.Cards.Answers()
	g.mastery = drill.CountMastery(answers)
	g.DayBegan = drill.DayBegan(answers)
	g.Progress.RightAt(drill.LastRight(answers)...)
	g.Cards.IntroduceBass(answers)
}

// masteryOf is what is known of shape as asked now; nil before its
// first answer.
func (g *Game) masteryOf(shape int) *drill.Mastery {
	return g.mastery[drill.MedalKey(g.kind, shape, g.bass())]
}

// struggledWith reports whether shape, as asked now, is usually got
// wrong.
func (g *Game) struggledWith(shape int) bool {
	m := g.masteryOf(shape)
	return m != nil && m.Struggled()
}

// gradeUp is the shape's new grade if a right answer now lifts it; else
// 0 (drill.Mastery.GradeUp).
func (g *Game) gradeUp(shape int) int {
	m := g.masteryOf(shape)
	if m == nil {
		return 0
	}
	return m.GradeUp()
}

// medal is the medal shape has, kept in the progress: never lower than
// it once was.
func (g *core) medal(k drill.Kind, shape int, bass bool) int {
	key := drill.MedalKey(k, shape, bass)
	level := g.Progress.Medals[key]
	if m := g.mastery[key]; m != nil {
		level = max(level, m.Medal())
	}
	return level
}

// countMastery counts an answer to the shape asked, and when it wins a
// new medal, keeps it and says so.
func (g *Game) countMastery(k drill.Kind, shape int, bass, right bool) {
	if g.mastery == nil {
		g.mastery = map[string]*drill.Mastery{}
	}
	if shape >= len(drill.HeardOf(k)) {
		return // read, not heard: no medal
	}
	key := drill.MedalKey(k, shape, bass)
	if g.mastery[key] == nil {
		g.mastery[key] = &drill.Mastery{}
	}
	before := g.medal(k, shape, bass)
	clefBefore := g.bassMedal()
	g.mastery[key].Add(right)
	after := g.mastery[key].Medal()
	if after <= before {
		return
	}
	if g.Progress.Medals == nil {
		g.Progress.Medals = map[string]int{}
	}
	g.Progress.Medals[key] = after
	g.Progress.Save()
	if !bass {
		g.sayMedal(after, drill.HeardOf(k)[shape].Name)
		return
	}
	// in the bass clef the medal is the clef's own, for all its
	// intervals: it rises when the last of them does
	if clef := g.bassMedal(); clef > clefBefore {
		g.sayMedal(clef, "F-nøkkel")
	}
}

// sayMedal says that a new medal is won: the medal's name and what it is
// for, sparks in its colour and the star's glass ring.
func (g *Game) sayMedal(level int, name string) {
	r := medalLooks[level]
	// in Rått's mood, dancing, in the medal's own colour
	st := voice.Style{Color: r.colour, Size: 48, Level: 3}
	g.speak("Ny medalje!", st, func() {
		c := g.juice.flashCentre
		colours := []rl.Color{r.colour, look.Shade(r.colour, 1.3),
			look.Star}
		g.burstWith(c.X, c.Y, 32, colours, look.Seconds(), g.Twinkle)
		buzz(hapticHeavy)
	})
	g.speak(r.name+": "+name,
		voice.Style{Color: r.colour, Size: 36, Mute: true})
}

// bassMedal is the bass clef's one medal: the lowest any interval has
// won in it, so it is won by all of them.
func (g *core) bassMedal() int {
	level := drill.MedalGold
	for s := range drill.HeardOf(drill.KindInterval) {
		level = min(level, g.medal(drill.KindInterval, s, true))
	}
	return level
}

// medalRecord is the record of medals as the menu pages read it
// (menus.Medals): the medal each shape has, and the bass clef's.
type medalRecord struct{ *core }

// Medal is the medal a shape has won (medal).
func (r medalRecord) Medal(k drill.Kind, shape int, bass bool) int {
	return r.medal(k, shape, bass)
}

// BassMedal is the bass clef's one medal (bassMedal).
func (r medalRecord) BassMedal() int { return r.bassMedal() }

// PreviewCollection opens the collection with some medals won.
func (g *Game) PreviewCollection() {
	medals := map[string]int{}
	won := map[drill.Kind][]int{
		drill.KindInterval: {3, 3, 2, 3, 1, 0, 3, 2, 1, 0, 0, 3},
		drill.KindChord:    {3, 2, 1, 0, 1},
		drill.KindScale:    {2, 1},
	}
	for k, levels := range won {
		for s, l := range levels {
			if l > 0 {
				medals[drill.MedalKey(k, s, false)] = l
			}
		}
	}
	for s := range drill.HeardOf(drill.KindInterval) {
		// the bass clef's: bronze for all
		key := drill.MedalKey(drill.KindInterval, s, true)
		medals[key] = drill.MedalBronze
	}
	g.Progress.Medals = medals
	g.Screen = commons.ScreenCollection
}
