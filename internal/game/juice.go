package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score of a run, as it shows: the points (internal/praise) rise,
// the combo grows, and a wrong answer breaks it. Each lesson, free
// practice and repetition keep their own record.

const (
	// seconds a right answer shows before the next question
	advanceRight = 0.5
	advanceTone  = 1.2 // the same, after a wrong name of the hidden tone
)

// buzzOff is the setting that keeps the phone still.
var buzzOff bool

func buzz(kind int) {
	if !buzzOff && platform.Haptic != nil {
		platform.Haptic(kind)
	}
}

const (
	hapticTick  = iota // a right answer
	hapticHeavy        // the combo grows, a star, a record
	hapticWrong        // a wrong answer
)

// juice is the run's score, and how its chip and buttons show it. What
// flies and flashes over the screen is g.stage (effects.Stage).
type juice struct {
	praise.Run         // the score, and the record it is to beat
	shown      float32 // the score as drawn, rolling up to Score
	key        string  // where the record is kept
	xpStart    int     // the total points when the run began
	bestCombo  int     // the longest combo in the run, for its board
	// when points were last added: the score chip swells
	gainAt    float64
	rightAt   float64 // when the last answer was right: its button swells
	gainLevel int     // the luck of the points being gained: their mood
	chipLevel int     // the mood of the last points, for the score chip
	// the combo a frame ago (tickCombo): to see it grow or break
	comboSeen   int
	comboAt     float64 // when the combo last grew: its pill beats
	comboLostAt float64 // when a wrong answer broke it: the note goes red
	advanceAt   float64 // when to go on to the next question; 0 for never
	// when the last won star lands in the bank: its chip swells
	starLandAt float64
	// a star was won in this run: the gold frame round the piano is not
	// needed
	starWon bool
	// by shape: right in a row in this run, so its name need not be said
	// each time
	known    map[int]int
	electric bool // «Du er elektrisk!» has been said in this run
}

// combo is the multiplier now (praise.Combo).
func (g *Game) combo() int { return praise.Combo(g.streak) }

// scoreKey names the record of what is being played.
func (g *Game) scoreKey() string {
	switch {
	case g.mode == modeBlitz:
		return "spel"
	case g.mode == modeReview:
		return "repetisjon"
	case g.program < 0:
		return "fri"
	}
	return drill.LessonKey(g.Programs[g.program].ID, g.lessonNo)
}

// startRun clears the score for a new lesson or session.
func (g *Game) startRun() {
	key := g.scoreKey()
	g.juice = juice{Run: praise.Run{Best: g.Progress.Scores[key]},
		key: key, xpStart: g.Progress.XP}
	g.stage = effects.Stage{}
	// a Vekeprøve left half way is not taken: it waits for the next
	// gjentaking, and nothing else is answered as it
	g.weeklyTest = run.WeeklyTest{}
	// the pencil of free practice is out: lit, it would take every press
	// on an answer
	g.editing = false
}

// gain adds points, shows them rising from (x, y), keeps the record, and
// says what there is to say of it.
func (g *Game) gain(points int, x, y float32, now float64) {
	st := voice.Style{Color: look.Star, Size: 40, Down: 70}
	switch g.gainQuiet(points, x, y, now) {
	case praise.NewRecord:
		// in the mood it has as a lead, and with its sparks
		l := effects.LeadLooks[praise.LeadRecord]
		st.Size, st.Level = l.Size, l.Level
		g.speak("Ny rekord!", st, func() { g.cheer(l, rl.Vector2{}) })
	case praise.RecordNear:
		g.speak("Rekordjakt", st)
	}
}

// gainQuiet adds points as gain does, but leaves it to the caller to say
// what they have to tell of the record.
func (g *Game) gainQuiet(points int, x, y float32,
	now float64) praise.News {
	j := &g.juice
	news := j.Gain(points, g.mode == modeBlitz)
	j.gainAt = now
	g.Progress.XP += points
	// the points rise in the mood of their luck (set by onRight)
	lv := j.gainLevel
	j.chipLevel = lv // and the score chip beats in it
	g.stage.Rise(fmt.Sprintf("+%d", points), rl.NewVector2(x, y), now, lv,
		&g.Kit)
	if !g.Progress.RecordScore(j.key, j.Score) {
		g.Progress.Save()
	}
	return news
}

// buttonCentre is the middle of an answer button.
func (g *Game) buttonCentre(choice int) (float32, float32) {
	if choice < 0 || choice >= len(g.buttons) {
		return look.ScreenWidth / 2, look.ScreenHeight / 2
	}
	r := g.buttons[choice].Rect
	return r.X + r.Width/2, r.Y + r.Height/2
}

// staffCentre is the middle of the staff, where the combo is shown.
func (g *Game) staffCentre() (float32, float32) {
	if look.Touch {
		s := g.phoneLayoutNow().Staff
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	st := g.macStaff()
	return st.X + st.Width/2, st.Y + st.Height/2
}

// starCentre is where the stars are counted.
func (g *Game) starCentre() (float32, float32) {
	if look.Touch {
		r := g.chips().StarRect(g.headerNow(g.mode == modeFree).Stars)
		return r.X + r.Width/2, r.Y + r.Height/2
	}
	return g.macStarCentre()
}

// cheer throws the sparks of a lead now, as it is said, with the buzz that
// goes with it. button is the middle of the button answered.
func (g *Game) cheer(l effects.LeadLook, button rl.Vector2) {
	g.stage.Cheer(l, button, look.Seconds(), &g.Kit)
	if l.Heavy {
		buzz(hapticHeavy)
	}
}

// flashBurst throws n sparks from the last flash, now, with a pop and a
// heavy buzz.
func (g *Game) flashBurst(n int, colours ...rl.Color) {
	g.stage.Burst(g.stage.FlashCentre, n, colours, look.Seconds(), g.Pop)
	buzz(hapticHeavy)
}
