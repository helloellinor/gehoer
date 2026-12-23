//go:debug randseednop=0

package game

// A made-up player, who plays the game's own code for eleven days. Run by
// TestMain, in place of the tests:
//
//	SAVES_RUN=play    plays, and leaves the files in SAVES
//	SAVES_RUN=go-on   opens SAVES at SAVES_AT, answers SAVES_ANSWERS
//	                  questions right, and leaves the files there
//	SAVES_RUN=show    only opens them
//
// Each writes to SAVES_SHOWN what the game shows of the files, opened at
// each of the times in SAVES_AT, a line of JSON for each.

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/rhythm"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func init() { runtime.LockOSThread() } // raylib wants the main thread

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func TestMain(m *testing.M) {
	os.Unsetenv("XDG_CONFIG_HOME")
	home, err := os.MkdirTemp("", "player")
	check(err)
	os.Setenv("HOME", home)
	saves := os.Getenv("SAVES")
	os.Chdir("../..") // the assets lie at the project's root
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "player")
	FitScreen()
	g := New(new(fakePlatform).Platform())
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		panic("the sound would be heard")
	}
	p := &player{g: g, now: 100, dice: rand.New(rand.NewSource(7))}
	look.Seconds = func() float64 { return p.now }
	drill.Now = func() time.Time { return p.clock }
	luckDraw = func() float64 { return 0.5 }

	times := strings.Split(os.Getenv("SAVES_AT"), ",")
	switch os.Getenv("SAVES_RUN") {
	case "play":
		p.play()
		copySaves(savedIn(home), saves)
	case "go-on":
		copySaves(saves, savedIn(home))
		n, err := strconv.Atoi(os.Getenv("SAVES_ANSWERS"))
		check(err)
		p.open(times[0])
		p.free(n, true)
		copySaves(savedIn(home), saves)
	}
	var out strings.Builder
	for i, at := range times {
		look := filepath.Join(home, fmt.Sprint(i))
		copySaves(saves, savedIn(look))
		os.Setenv("HOME", look)
		p.open(at)
		line, err := json.Marshal(show(g))
		check(err)
		out.WriteString(string(line) + "\n")
	}
	check(os.WriteFile(os.Getenv("SAVES_SHOWN"), []byte(out.String()),
		0o644))
	os.Exit(0)
}

func savedIn(home string) string {
	return filepath.Join(home, ".config", "gehoer")
}

func copySaves(from, to string) {
	check(os.MkdirAll(to, 0o755))
	files, err := os.ReadDir(from)
	check(err)
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(from, f.Name()))
		check(err)
		check(os.WriteFile(filepath.Join(to, f.Name()), data, 0o644))
	}
}

type player struct {
	g     *Game
	now   float64   // the game's clock, in seconds
	clock time.Time // the time of day
	dice  *rand.Rand
}

func (p *player) pass(seconds float64) {
	p.now += seconds
	p.clock = p.clock.Add(time.Duration(seconds * float64(time.Second)))
}

func (p *player) waitTill(at float64) { p.pass(max(0, at-p.now)) }

// open opens the game anew at a time on the player's clock.
func (p *player) open(at string) {
	var err error
	p.clock, err = time.ParseInLocation("2006-01-02 15:04", at, time.Local)
	check(err)
	p.pass(60)
	rand.Seed(int64(crc32.ChecksumIEEE([]byte(at)))) //nolint:staticcheck
	p.g.Voice.Hush()
	p.g.Screen = commons.ScreenHome
	openSaves(p.g)
}

// knows reports whether the player hears what is asked: nearly always,
// but some shapes are hard.
func (p *player) knows() bool {
	g := p.g
	switch shape := g.lesson.Choices[rightChoice(g)]; {
	case shape%5 == 2:
		return p.dice.Float64() < 0.55
	case shape%5 == 1:
		return p.dice.Float64() < 0.85
	}
	return p.dice.Float64() < 0.97
}

// answer answers the question asked, and names the hidden tone if there
// is one: in time, late, wrong or not at all.
func (p *player) answer(right bool) {
	g := p.g
	g.syncChoiceButtons()
	p.waitTill(g.unlockAt)
	p.pass(0.4 + p.dice.Float64()*1.2)
	weekly := onWeekly(g)
	if g.mode != modeBlitz && !weekly && p.dice.Intn(12) == 0 {
		g.replayQuestion()
		p.pass(4)
		p.waitTill(g.unlockAt)
	}
	choice, n := rightChoice(g), len(g.lesson.Choices)
	if !right {
		choice = (choice + 1 + p.dice.Intn(n-1)) % n
	}
	g.answer(choice)
	if !weekly && !g.answered {
		panic("the answer was not taken")
	}
	if name, open := bonusOpen(g); open && !weekly {
		wrong := "c"
		if name == "c" {
			wrong = "d"
		}
		p.pass(1.5)
		switch p.dice.Intn(6) {
		case 0:
			p.pass(4)
			typeBonus(g, name)
		case 1:
			typeBonus(g, wrong)
		case 2:
			typeBonus(g, "")
		default:
			typeBonus(g, name)
		}
		g.sendBonus(p.now)
	}
	p.pass(1.2)
	g.Voice.Hush()
}

func (p *player) program(id string) int {
	for i, prog := range p.g.Programs {
		if prog.ID == id {
			return i
		}
	}
	panic("no program " + id)
}

// lesson takes a lesson until it is passed.
func (p *player) lesson(id string, n int) {
	g, prog := p.g, p.program(id)
	if !g.LessonOpen(prog, n) {
		panic(fmt.Sprintf("%s %d is not open", id, n))
	}
	for try := range 6 {
		sure := try > 0 // practice helps
		g.startLesson(prog, n)
		for g.Screen == commons.ScreenExercise {
			p.answer(p.knows() || sure && p.dice.Intn(3) > 0)
			g.next()
		}
		for g.Screen == commons.ScreenRhythm {
			p.strike(sure || p.dice.Intn(5) > 0)
		}
		best, _ := g.Progress.BestScore(id, n)
		if best >= drill.PassPercent {
			return
		}
	}
	fmt.Println("never passed:", id, n)
}

// pressing is the frame round the rhythm page, with Return pressed. The
// old versions ask KeyHit, and main may ask Enter.
type pressing struct{ rhythm.Frame }

func (pressing) KeyHit(k int32) bool { return k == rl.KeyEnter }
func (pressing) Enter() bool         { return true }

// strike strikes the bar asked, and goes on.
func (p *player) strike(right bool) {
	g := p.g
	p.waitTill(g.rhythmPage.Strike(right))
	p.pass(1)
	frame := g.rhythmPage.Frame
	g.rhythmPage.Frame = pressing{frame}
	g.updateRhythm()
	g.rhythmPage.Frame = frame
}

// rhythmTempo opens a rhythm lesson, sets its tempo and leaves it.
func (p *player) rhythmTempo(id string, bpm float64) {
	p.g.startLesson(p.program(id), 0)
	p.g.rhythmPage.Tempo(bpm)
	p.g.Screen = commons.ScreenProgram
}

func (p *player) ladder(lesson, n int) {
	p.g.startLesson(p.program("tonestige"), lesson)
	for range n {
		p.pass(2)
		answerLadder(p.g, p.dice.Intn(5) > 0)
		p.pass(2)
		nextLadder(p.g)
	}
	p.g.Voice.Hush()
}

func (p *player) keys(lesson, n int) {
	p.g.startLesson(p.program("forteikn"), lesson)
	for range n {
		p.pass(2)
		answerKey(p.g, p.dice.Intn(5) > 0)
		p.pass(3)
		nextKey(p.g)
	}
	p.g.Voice.Hush()
}

// free answers n questions of free practice, in intervals.
func (p *player) free(n int, right bool) {
	p.g.Group = 0
	p.g.startLesson(-1, 0)
	for range n {
		p.answer(right || p.knows())
		p.g.next()
	}
	p.g.leave()
}

// spel plays the game until the lives are gone, which from the last'th
// question on goes fast. One question is left too long.
func (p *player) spel(last int) {
	g := p.g
	g.startBlitz()
	for n := 1; g.Screen == commons.ScreenExercise; n++ {
		switch {
		case n == 7:
			p.waitTill(g.deadline() + 0.1)
			g.timeOut(p.now)
			p.pass(3)
			g.Voice.Hush()
		case n >= last:
			p.answer(false)
		default:
			p.answer(p.dice.Intn(12) > 0 || livesLeft(g) == 1)
		}
		g.next()
	}
}

// review takes gjentaking; the first in a week is the Vekeprøve.
func (p *player) review() {
	g := p.g
	g.startReview()
	for {
		switch g.Screen {
		case commons.ScreenExercise:
			weekly := onWeekly(g)
			p.answer(p.knows())
			if !weekly {
				g.next()
			}
		case commons.ScreenRhythm:
			p.strike(p.dice.Intn(5) > 0)
		default:
			return
		}
	}
}

// settings turns off what SAVES_OFF names, and sets the language
// SAVES_LANG, or none.
func (p *player) settings() {
	pr := p.g.Progress
	p.g.Tongue = localization.Nynorsk
	switch os.Getenv("SAVES_LANG") {
	case "nn":
	case "nb":
		p.g.Tongue = localization.Bokmal
	case "en":
		p.g.Tongue = localization.English
	default:
		pr.Save()
		return
	}
	pr.Lang = p.g.Tongue.Name
	for _, s := range strings.Fields(os.Getenv("SAVES_OFF")) {
		switch s {
		case "voice":
			pr.VoiceOff = true
		case "buzz":
			pr.BuzzOff = true
		case "remind":
			pr.RemindOff = true
		case "keyNames":
			pr.KeyNamesOff = true
		case "compare":
			pr.CompareOff = true
		default:
			panic(s)
		}
	}
	pr.Save()
}

// play is the eleven days: three, four days off that break the streak,
// and eight in a row. At noon the date is the same in Norway, in New
// York and in UTC.
func (p *player) play() {
	var rhythms []string
	for _, prog := range p.g.Programs {
		if prog.Kind == drill.KindRhythm {
			rhythms = append(rhythms, prog.ID)
		}
	}
	days := []struct {
		date string
		play func()
	}{
		{"2026-11-24", func() {
			p.settings()
			p.lesson("intervall", 0)
			p.spel(15)
		}},
		{"2026-11-25", func() {
			p.lesson("intervall", 1)
			p.ladder(0, 6)
			p.lesson("akkordar", 0)
		}},
		{"2026-11-26", func() {
			p.review()
			p.review()
		}},
		{"2026-12-01", func() {
			p.lesson("intervall", 2)
			p.lesson("bass", 0)
			p.lesson(rhythms[0], 0)
		}},
		{"2026-12-02", func() {
			p.lesson("skalaer", 0)
			p.keys(0, 6)
			p.spel(30)
		}},
		{"2026-12-03", func() {
			p.review()
			p.review()
			p.lesson("intervall-stille", 0)
		}},
		{"2026-12-04", func() {
			p.lesson("tonetrinn", 0)
			p.lesson("kvintsirkel", 0)
			p.lesson("tonekjonn", 0)
			p.rhythmTempo(rhythms[0], 66)
			p.lesson(rhythms[0], 1)
		}},
		{"2026-12-05", func() {
			p.lesson("intervall", 3)
			p.lesson("akkordar", 1)
			p.free(10, false)
		}},
		{"2026-12-06", func() {
			p.spel(60)
			p.review()
		}},
		{"2026-12-07", func() {
			p.lesson("bass", 1)
			p.lesson(rhythms[0], 2)
			p.rhythmTempo(rhythms[1], 72)
			p.lesson("tonekjonn-treklang", 0)
			p.bassMedal()
		}},
		{"2026-12-08", func() {
			p.review()
			p.lesson("intervall", 4)
			p.free(12, false)
		}},
	}
	for _, d := range days {
		p.open(d.date + " 12:00")
		if d.date == days[0].date {
			// a new player
			if len(p.g.Cards.Cards) > 0 {
				panic("not a new player")
			}
		}
		d.play()
		fmt.Println(d.date, "played till", p.clock.Format("15:04"))
	}
}

// bassMedal goes on in the bass clef until its medal is won, if
// SAVES_BASS asks for it.
func (p *player) bassMedal() {
	if os.Getenv("SAVES_BASS") == "" {
		return
	}
	record := medalRecord{&p.g.core}
	lessons := len(p.g.Programs[p.program("bass")].Lessons)
	for n := 2; n < lessons; n++ {
		p.lesson("bass", n)
	}
	for range 40 {
		if record.BassMedal() > 0 {
			return
		}
		p.lesson("bass", lessons-1)
	}
	fmt.Println("the bass clef's medal was never won")
}
