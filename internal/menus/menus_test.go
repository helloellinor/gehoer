package menus

import (
	"math"
	"slices"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// homeOf is the home screen with the game's own programs and groups, at
// the home of group (-1 for the home screen itself).
func homeOf(group int) *Home {
	programs := drill.BuildPrograms()
	return &Home{State: &commons.State{Programs: programs,
		Groups: drill.BuildGroups(programs), HomeGroup: group}}
}

// Every card on the home screen leads where its title says. The titles
// (labels) and where they lead (Kind) are two lists reckoned apart: were
// they to slip by one, a card would open its neighbour's page.
func TestHomeCardsLeadWhereTheySay(t *testing.T) {
	p := homeOf(-1)
	want := map[string]int{"Spel": HomeGame, "Gjentaking": HomeReview,
		"Yting": HomePerformance}
	for i, label := range p.labels() {
		kind, group := p.Kind(i)
		own, ok := want[label]
		if !ok { // every other card is a group's
			own = HomeProgram
		}
		if kind != own {
			t.Errorf("%s leads to %d, want %d", label, kind, own)
		} else if !ok && p.Groups[group].Title != label {
			t.Errorf("%s leads to the group %s",
				label, p.Groups[group].Title)
		}
	}
	p.AtPerformance = true
	first, _ := p.Kind(0)
	second, _ := p.Kind(1)
	if first != HomeCollection || second != HomeStats {
		t.Errorf("%v lead to %d and %d", p.labels(), first, second)
	}
}

// The same on each group's own home: its pages or its programs, in order,
// and free practice last.
func TestGroupCardsLeadWhereTheySay(t *testing.T) {
	for g, group := range homeOf(-1).Groups {
		p := homeOf(g)
		for i, label := range p.labels() {
			kind, at := p.Kind(i)
			title := ""
			switch kind {
			case HomeProgram: // a page of its own
				title = p.Groups[at].Title
			case HomeLessons:
				k := slices.Index(group.Programs, at)
				title = group.Headings[k]
			case HomeFree:
				title = "Fri øving"
			}
			if title != label {
				t.Errorf("%s: %q leads to %q",
					group.Title, label, title)
			}
		}
	}
}

// lowCards is a snapshot of the first two home cards, h high: the game,
// and the review with a status line.
func lowCards(h float32) *homeSnapshot {
	card := control.Button{Rect: rl.NewRectangle(0, 0, 700, h)}
	return &homeSnapshot{
		cards:       []control.Button{card, card},
		titleSize:   30,
		textSize:    15,
		sharedInset: cardMinMargin,
		showAbout:   make([]bool, 2),
		showStatus:  make([]bool, 2),
		abouts:      make([]string, 2),
		statuses:    []string{"", "5 kort er klare no"},
	}
}

// The small text under a card's title is shown whole or not at all: on
// cards from very low to high, wherever the line is shown, it ends above
// the card's foot and the bar along it. On a high card it is shown.
func TestStatusShownWholeOrNotAtAll(t *testing.T) {
	p := homeOf(-1)
	p.Tongue = localization.Nynorsk
	// no window, so no fonts: one with a single letter, ten high, its
	// ink beginning two down
	p.TitleFont = rl.Font{BaseSize: 10, CharsCount: 1,
		Recs: &rl.Rectangle{}, Chars: &rl.GlyphInfo{OffsetY: 2}}
	for h := float32(30); h <= 200; h++ {
		s := lowCards(h)
		p.fitStatuses(s)
		end := p.underTitle(s) + rankGap + s.textSize*look.TextScale()
		for i, shown := range s.showStatus {
			foot := h - p.cardBand(i)
			if shown && end > foot {
				t.Errorf("card %d: a line to %v, foot at %v",
					i, end, foot)
			}
			if h == 200 && !shown {
				t.Errorf("card %d, %v high: no line", i, h)
			}
		}
	}
}

// The room set aside for a card's description is for the lines it is drawn
// in. They are broken in the language shown, where a text is seldom as
// long as the one in the code: reckoned from that one, the line under the
// description stood too high or too low.
func TestRoomForTheLinesDrawn(t *testing.T) {
	was := kit.MeasureText
	defer func() { kit.MeasureText = was; kit.ForgetLines() }()
	p := homeOf(-1)
	p.TitleFont = rl.Font{BaseSize: 10, CharsCount: 1,
		Recs: &rl.Rectangle{}, Chars: &rl.GlyphInfo{OffsetY: 2}}
	// every letter as wide as the next, in the language shown, as
	// Kit.TextWidth measures
	kit.MeasureText = func(s string, _ float32) float32 {
		return 10 * float32(len([]rune(p.Tr(s))))
	}
	for _, p.Tongue = range localization.Languages {
		kit.ForgetLines()
		wrong := 0
		for _, group := range p.Groups {
			for width := float32(200); width <= 600; width += 10 {
				if !roomIsRight(p, group.About, width) {
					wrong++
				}
			}
		}
		if wrong > 0 {
			t.Errorf("%s: wrong room for a description %d times",
				p.Tongue.Name, wrong)
		}
	}
}

// roomIsRight reports whether a card whose words are width wide has room
// for about in as many lines as it is drawn in, both where its height is
// reckoned and where the line under it is placed.
func roomIsRight(p *Home, about string, width float32) bool {
	const card, margin = 1, 28
	s := lowCards(200)
	s.cards[card].Rect.Width = width + 2*margin
	s.sharedInset = margin
	s.abouts[card], s.statuses[card] = about, ""
	s.showAbout[card] = true

	lines := len(kit.WrapLines(p.Tr(about), s.textSize, width))
	want := cardGap + float32(lines)*s.textSize*1.3*look.TextScale()
	height := p.contentHeight(s, card, true) -
		p.contentHeight(s, card, false)
	placed := p.statusTop(s, card) - p.underTitle(s) - cardGap
	return math.Abs(float64(height-want)) < 0.01 &&
		math.Abs(float64(placed-want)) < 0.01
}

// medals is a record of medals where every shape has the same one.
type medals struct{ each, bass int }

func (m medals) Medal(drill.Kind, int, bool) int { return m.each }
func (m medals) BassMedal() int                  { return m.bass }

// The collection counts a better medal as the lesser ones too, and the
// bass clef as one shape more. When everything is won, the count is full:
// a player who has it all must not read 40 of 41.
func TestMedalCount(t *testing.T) {
	drill.BuildShapes()
	const none, bronze = drill.MedalNone, drill.MedalBronze
	const silver, gold = drill.MedalSilver, drill.MedalGold
	_, all := medalCount(medals{}, gold)
	if all < 2 {
		t.Fatalf("only %d medals to be won", all)
	}
	for _, c := range []struct {
		what  string
		won   medals
		level int
		want  int
	}{
		{"nothing won", medals{}, bronze, 0},
		{"all gold, counted as gold", medals{gold, gold}, gold, all},
		{"all gold, counted as bronze",
			medals{gold, gold}, bronze, all},
		{"all silver, counted as gold",
			medals{silver, silver}, gold, 0},
		{"only the bass clef won", medals{none, bronze}, bronze, 1},
	} {
		have, of := medalCount(c.won, c.level)
		if have != c.want || of != all {
			t.Errorf("%s: %d of %d, want %d of %d",
				c.what, have, of, c.want, all)
		}
	}
}

// settingsPage is a settings page in nynorsk with the progress pr, which
// has no file, so nothing is saved.
func settingsPage(pr drill.Progress) *Settings {
	p := &Settings{State: &commons.State{Progress: &pr}}
	p.Tongue = localization.Nynorsk
	return p
}

// Each row shows its own setting: with one turned off, its row says «Av»
// and every other row «På».
func TestSettingsShowTheirOwnValue(t *testing.T) {
	off := map[int]drill.Progress{
		SettingVoice:    {VoiceOff: true},
		SettingBuzz:     {BuzzOff: true},
		SettingReminder: {RemindOff: true},
		SettingCompare:  {CompareOff: true},
		SettingKeyNames: {KeyNamesOff: true},
	}
	for turned, progress := range off {
		p := settingsPage(progress)
		for row := range off {
			want := "På"
			if row == turned {
				want = "Av"
			}
			if got := p.value(row); got != want {
				t.Errorf("%d is off: row %d says %s",
					turned, row, got)
			}
		}
	}
}

// The account has a row where there is one: the time it was last in step,
// or the date when that is not today.
func TestAccountRow(t *testing.T) {
	p := settingsPage(drill.Progress{})
	if slices.Contains(p.settings(), SettingAccount) {
		t.Error("a row where the game has no accounts")
	}
	state, there := AccountState{}, false
	p.Account = func() (AccountState, bool) { return state, there }
	if slices.Contains(p.settings(), SettingAccount) {
		t.Error("a row with no account")
	}
	there = true
	if !slices.Contains(p.settings(), SettingAccount) {
		t.Error("no row for the account")
	}

	now := time.Date(2026, 12, 28, 20, 0, 0, 0, time.Local)
	for _, c := range []struct {
		state AccountState
		says  string
		green bool
	}{
		{AccountState{}, "–", false},
		{AccountState{Synced: now.Add(-358 * time.Minute)}, "14.02", true},
		{AccountState{Synced: now.AddDate(0, 0, -4)}, "24/12", true},
		{AccountState{Synced: now.AddDate(0, 0, -4), Refused: true},
			"24/12", false},
		{AccountState{Synced: now, SignedOut: true}, "Logg inn", false},
		{AccountState{Synced: now, Leaving: true}, "Logg ut", false},
	} {
		state = c.state
		if got := state.text(now); got != c.says {
			t.Errorf("%+v says %s, want %s", c.state, got, c.says)
		}
		if p.on(SettingAccount) != c.green {
			t.Errorf("%+v: green is not %v", c.state, c.green)
		}
	}
}

// The voice can be turned off in every language.
func TestVoiceRowInEveryLanguage(t *testing.T) {
	p := settingsPage(drill.Progress{})
	for _, l := range localization.Languages {
		p.Tongue = l
		if !slices.Contains(p.settings(), SettingVoice) {
			t.Errorf("%s: no row for the voice", l.Name)
		}
	}
}

// Pressing the language goes through every language and comes back to the
// first, and the choice is put where it will be saved.
func TestToggleLangGoesRound(t *testing.T) {
	p := settingsPage(drill.Progress{})
	seen := map[*localization.Language]bool{}
	for range localization.Languages {
		p.toggleLang()
		seen[p.Tongue] = true
		if p.Progress.Lang != p.Tongue.Name {
			t.Errorf("shown in %s, but %s is saved",
				p.Tongue.Name, p.Progress.Lang)
		}
	}
	if len(seen) != len(localization.Languages) {
		t.Errorf("only %d languages were shown", len(seen))
	}
	if p.Tongue != localization.Nynorsk {
		t.Errorf("came back to %s, not nynorsk", p.Tongue.Name)
	}
}

// The home cards are laid out anew when the room for them changes, also
// where the screen is as large as before: a phone turned upside down has
// its camera hole at the other end.
func TestHomeFollowsCameraHole(t *testing.T) {
	if !look.Touch {
		t.Skip("a Mac's window has no camera hole")
	}
	old := look.SetDisplay(look.Display{
		WindowSize: func() (float32, float32) { return 1080, 2392 }})
	w, h := look.ScreenWidth, look.ScreenHeight
	defer func() {
		look.SetDisplay(old)
		look.ScreenWidth, look.ScreenHeight = w, h
	}()
	look.ScreenWidth, look.ScreenHeight = 800, 800*2392/1080.0
	// deeper than the header is high, so the header grows round it
	hole := [4]float32{519, 47, 562, 200}
	p := homeOf(-1)
	p.Cutout = func() [4]float32 { return hole }
	p.Progress, p.Cards = &drill.Progress{}, &drill.CardStore{}
	was := p.layoutKey()
	if p.layoutKey() != was {
		t.Error("laid out anew with nothing changed")
	}
	hole = [4]float32{519, 2192, 562, 2345} // no longer at the top
	if p.layoutKey() == was {
		t.Error("the room moved, and the cards were kept")
	}
}

// newerFrame counts how often it is asked for a newer version. The other
// calls of a HomeFrame are not made here.
type newerFrame struct {
	HomeFrame
	asked int
}

func (f *newerFrame) NewerVersion() bool {
	f.asked++
	return true
}

// Whether there is a newer version is asked at most once a second, and
// not every frame; in between, the answer is remembered.
func TestNewerVersionAskedOnceASecond(t *testing.T) {
	was := look.Seconds
	defer func() { look.Seconds = was }()
	now := 5.0
	look.Seconds = func() float64 { return now }
	f := &newerFrame{}
	p := &Home{Frame: f}
	for range 60 { // frames, a hundredth of a second apart
		if !p.newerAvailable() {
			t.Fatal("the newer version was forgotten")
		}
		now += 0.01
	}
	if f.asked != 1 {
		t.Errorf("asked %d times in 0.6 seconds, want once", f.asked)
	}
	now += 1
	p.newerAvailable()
	if f.asked != 2 {
		t.Errorf("asked %d times after a second more, want 2", f.asked)
	}
}
