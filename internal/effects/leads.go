package effects

import (
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/praise"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// LeadLook is how the lead of a right answer's praise is shown as it is
// said. What it says is the game's (reward.go).
type LeadLook struct {
	Colour rl.Color
	Size   float32
	Down   float32 // how far under the middle of its place it stands
	Level  int     // its mood, from 0, still, to 4, in every colour
	Clouds []Cloud // the sparks thrown as it flashes
	// the sparks fly from the button answered, and not from the flash
	FromButton bool
	Jolt       bool // the picture jumps
	Heavy      bool // a heavy buzz goes with it
}

// Cloud is sparks thrown together.
type Cloud struct {
	N       int
	Colours []rl.Color
	After   float64 // seconds after the lead begins
	Glass   bool    // it rings like glass in place of the pop
}

// Cheer throws the sparks of a lead, and lets the picture jump if it is to.
// button is the middle of the button answered.
func (s *Stage) Cheer(l LeadLook, button rl.Vector2, now float64,
	k *kit.Kit) {
	if l.Jolt {
		s.JoltAt = now
	}
	from := s.FlashCentre
	if l.FromButton {
		from = button
	}
	for _, c := range l.Clouds {
		clip := k.Pop
		if c.Glass {
			clip = k.Twinkle
		}
		s.Burst(from, c.N, c.Colours, now+c.After, clip)
	}
}

// The sparks' colours. A spark's is drawn by its place in the list, so
// the order is a part of the golden trace.
var (
	starLight = look.Shade(look.Star, 1.3)
	starDark  = look.Shade(look.Star, 0.8)
	blueLight = look.Shade(look.Blue, 1.4)
	greens    = []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
	jackpot   = []rl.Color{look.Star, starLight, look.Right, look.Blue,
		look.Wrong}
)

// cloud is one cloud of n sparks, thrown at once.
func cloud(n int, colours ...rl.Color) []Cloud {
	return []Cloud{{N: n, Colours: colours}}
}

// LeadLooks is the look of each lead. All but the rhyme, «Gull!» and
// «Rekordjakt» stand in the middle of the flash spot; the larger the
// rarer.
var LeadLooks = [...]LeadLook{
	praise.LeadNone: {},
	// in Jackpot's mood: every colour, and the picture jumps
	praise.LeadRecord: {Colour: look.Star, Size: 56, Level: 4,
		Clouds: cloud(24, look.Star, look.Shade(look.Star, 1.25)),
		Jolt:   true, Heavy: true},
	// right at last on one usually got wrong
	praise.LeadAtLast: {Colour: look.Right, Size: 54,
		Clouds: cloud(28, greens[0], greens[1], look.Star),
		Heavy:  true},
	// this answer lifts the shape's grade
	praise.LeadGradeUp: {Colour: look.Right, Size: 48,
		Clouds: cloud(20, greens...), Heavy: true},
	// ×10: the biggest, in every colour, a moment later in gold, and the
	// picture jumps
	praise.LeadJackpot: {Colour: look.Star, Size: 66, Level: 4,
		Clouds: []Cloud{
			{N: 60, Colours: jackpot, Glass: true},
			{N: 40, Colours: []rl.Color{look.Star, starDark},
				After: 0.25},
		},
		Jolt: true, Heavy: true},
	// the combo has just reached gold: the box turns to gold now, and the
	// sparks fly from the button
	praise.LeadGold: {Colour: look.Star, Size: 40, Down: -60,
		Clouds:     cloud(24, look.Star, starLight, starDark),
		FromButton: true, Heavy: true},
	// rare: a long run, answered in a flash; once a run
	praise.LeadElectric: {Colour: look.Blue, Size: 52,
		Clouds: cloud(36, look.Blue, blueLight, look.Star),
		Heavy:  true},
	// ×5: blue and gold, a big cloud of sparks, the letters dance
	praise.LeadFive: {Colour: look.Blue, Size: 60, Level: 3,
		Clouds: cloud(44, look.Blue, blueLight, look.Star, starLight),
		Heavy:  true},
	// ×3: gold, sparks
	praise.LeadTriple: {Colour: look.Star, Size: 54, Level: 2,
		Clouds: cloud(28, look.Star, starLight, look.Right),
		Heavy:  true},
	// ×2: a bigger gold word, a few sparks, no buzz
	praise.LeadDouble: {Colour: look.Star, Size: 48, Level: 1,
		Clouds: cloud(10, look.Star, starLight)},
	// a fast answer, or right on one missed last time
	praise.LeadEarned: {Colour: look.Right, Size: 52,
		Clouds: cloud(16, greens...), Heavy: true},
	// ×1: a word rhyming with the name, when the name is said
	praise.LeadRhyme: {Colour: look.Right, Size: 40, Down: -60},
	praise.LeadChase: {Colour: look.Star, Size: 40, Down: -60},
	praise.LeadMilestone: {Colour: look.Right, Size: 52,
		Clouds: cloud(16, greens...), Heavy: true},
}
