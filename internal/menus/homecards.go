package menus

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
)

// The home cards: how they are laid out and kept, how large their
// titles are set, and what each one says.

// homeSnapshot is the home cards' layout and texts, kept between
// frames, and what they were worked out from.
type homeSnapshot struct {
	valid         bool
	w, h, ts      float32
	portrait      bool
	homeGroup     int
	atPerformance bool
	tongue        *localization.Language
	progVer       int
	cardVer       int
	cardLen       int
	dueCount      int
	dueBucket     int64

	cards       []control.Button
	titleSize   float32
	textSize    float32
	sharedInset float32
	showAbout   []bool
	titleOwn    []float32
	abouts      []string
	statuses    []string
	passedRatio []float32
	reviewOff   bool
}

// layout returns the cached home-card geometry, font sizes, and card
// texts, rebuilding only when screen size, navigation state, language,
// progress, or due card status changes.
func (p *Home) layout() *homeSnapshot {
	now := drill.Now()
	due := p.Cards.DueCount(now)
	bucket := now.Unix() / 5
	if due > 0 {
		bucket = 0
	}
	s := &p.snap
	if !p.Frame.Arranging() && s.valid &&
		s.w == look.ScreenWidth && s.h == look.ScreenHeight &&
		s.ts == look.TextScale() && s.portrait == look.Portrait() &&
		s.homeGroup == p.HomeGroup &&
		s.atPerformance == p.AtPerformance && s.tongue == p.Tongue &&
		s.progVer == p.Progress.Version() &&
		s.cardVer == p.Cards.Version() &&
		s.cardLen == len(p.Cards.Cards) && s.dueCount == due &&
		s.dueBucket == bucket {
		return s
	}
	cards := p.Buttons()
	abouts := make([]string, len(cards))
	statuses := make([]string, len(cards))
	for i := range cards {
		abouts[i], statuses[i] = p.cardText(i)
	}
	fullTs := p.cardTitleSize(cards)
	ts, size, withAbout := fullTs, float32(21), false
	cardH := func(i int, b control.Button, ts, size float32,
		withAb bool) float32 {
		return p.cardContentHText(i, b, ts, size, abouts[i],
			statuses[i], withAb)
	}
	// the room below the title on card i, at the title size ts
	room := func(i int, b control.Button) float32 {
		return b.Rect.Height - p.cardBand(i) + p.CapOffset(ts)
	}
	fits := func(size float32, about bool) bool {
		for i, b := range cards {
			if cardH(i, b, ts, size, about) > room(i, b)-2*28 {
				return false
			}
		}
		return true
	}
	// the descriptions stay, on a small phone too: first the description
	// steps down, then the titles with it, as far as 0.6 of their size;
	// only cards too low even then (a phone's browser with its bars)
	// show the titles and the status alone
	for ; ts >= fullTs*0.6; ts-- {
		for size = 21; size > 12 && !fits(size, true); size-- {
		}
		withAbout = true
		for i, b := range cards {
			with := cardH(i, b, ts, size, true)
			if statuses[i] != "" ||
				with == cardH(i, b, ts, size, false) {
				// no description (the game), or a status
				// line, which comes first: such a card decides
				// for itself (aboutFits)
				continue
			}
			if room(i, b)-with < 2*cardMinMargin {
				withAbout = false
			}
		}
		if withAbout {
			break
		}
	}
	if !withAbout {
		ts, size = fullTs, 15
	}
	// same inner margin on every side of the card, concentric with its
	// corner; on a card too low for it the margin gives way, so the
	// content keeps cardMinMargin clear of the bottom. A card with a
	// status line too keeps its description only where both fit.
	inset := func(i int, b control.Button) (in float32, ab bool) {
		full := cardH(i, b, ts, size, true)
		ab = withAbout && room(i, b)-full >= 2*cardMinMargin
		if statuses[i] == "" {
			ab = withAbout
		}
		left := room(i, b) - cardH(i, b, ts, size, ab)
		return max(cardMinMargin, min(28, left-cardMinMargin)), ab
	}
	// one margin for all cards: the smallest any card needs
	shared := float32(28)
	showAbout := make([]bool, len(cards))
	for i, b := range cards {
		in, ab := inset(i, b)
		shared = min(shared, in)
		showAbout[i] = ab
	}
	// a half card's title steps down in size only where it must; the
	// two halves of one place take the smaller size, so they match
	fitTitle := func(c control.Button) float32 {
		s := ts
		for s > 12 && p.WidthIn(p.TitleFont, c.Label, s) >
			c.Rect.Width-2*shared {
			s--
		}
		return s
	}
	titleOwn := make([]float32, len(cards))
	for i, b := range cards {
		tsOwn := fitTitle(b)
		for j, c := range cards {
			if j != i && c.Rect.Y == b.Rect.Y &&
				c.Rect.Width == b.Rect.Width {
				tsOwn = min(tsOwn, fitTitle(c))
			}
		}
		titleOwn[i] = tsOwn
	}
	passedRatio := make([]float32, len(cards))
	for i := range cards {
		kind, prog := p.Kind(i)
		if kind == HomeProgram || kind == HomeLessons {
			progs := []int{prog}
			if kind == HomeProgram {
				progs = p.Groups[prog].Programs
			}
			passed, total := 0, 0
			for _, q := range progs {
				passed += p.Progress.Passed(p.Programs[q])
				total += len(p.Programs[q].Lessons)
			}
			if total > 0 {
				passedRatio[i] = float32(passed) /
					float32(total)
			}
		}
	}
	*s = homeSnapshot{
		valid:         true,
		w:             look.ScreenWidth,
		h:             look.ScreenHeight,
		ts:            look.TextScale(),
		portrait:      look.Portrait(),
		homeGroup:     p.HomeGroup,
		atPerformance: p.AtPerformance,
		tongue:        p.Tongue,
		progVer:       p.Progress.Version(),
		cardVer:       p.Cards.Version(),
		cardLen:       len(p.Cards.Cards),
		dueCount:      due,
		dueBucket:     bucket,
		cards:         cards,
		titleSize:     ts,
		textSize:      size,
		sharedInset:   shared,
		showAbout:     showAbout,
		titleOwn:      titleOwn,
		abouts:        abouts,
		statuses:      statuses,
		passedRatio:   passedRatio,
		reviewOff:     due == 0 && !p.Frame.WeeklyTestDue(),
	}
	return s
}

// cardGap is the room between the title, the description and the status.
const cardGap = cardMinMargin * look.MinorThird // a minor third: 14.3

// cardBand is the height of a home card's bar along its bottom edge, if any.
func (p *Home) cardBand(i int) float32 {
	switch kind, _ := p.Kind(i); kind {
	case HomeGame:
		return 14
	case HomeProgram, HomeLessons:
		return 10
	}
	return 0
}

// isGame reports whether home card i is the game's.
func (p *Home) isGame(i int) bool {
	k, _ := p.Kind(i)
	return k == HomeGame
}

// cardMinMargin is the least room a home card's content keeps from its edges.
const cardMinMargin = 12

// cardContentHText is the height of what stands on home card i.
// withAbout counts the description in.
// about and status are the card's texts (cardText), read once.
func (p *Home) cardContentHText(i int, b control.Button,
	titleSize, size float32, about, status string,
	withAbout bool) float32 {
	ts := look.TextScale()
	if p.isGame(i) {
		// the game: title and the rank's row
		return titleSize*ts + 14 + size*ts
	}
	if !withAbout {
		about = ""
	}
	h := titleSize * ts
	if about != "" {
		h += cardGap + float32(lineCount(about, size,
			b.Rect.Width-2*28))*size*1.3*ts
	}
	if kind, _ := p.Kind(i); kind == HomeCollection {
		// the medals' row, larger than a line (DrawMedalRow)
		return h + cardGap + MedalRowScale*size*ts
	}
	if status != "" {
		// one line, or more where a narrow card breaks it
		h += cardGap + size*ts + float32(lineCount(status, size,
			b.Rect.Width-2*28)-1)*size*1.3*ts
	}
	return h
}

// cardTitleSize is one size for the titles of all home cards: 30, or as
// much smaller as the widest title needs on narrow cards (two columns on a
// short phone screen). The game's title has its three hearts beside it.
func (p *Home) cardTitleSize(cards []control.Button) float32 {
	size := float32(30)
	for ; size > 18; size-- {
		fits := true
		for i, b := range cards {
			w := p.WidthIn(p.TitleFont, b.Label, size)
			if p.isGame(i) {
				r := 12 * look.TextScale()
				w += 18 + float32(p.Lives)*(2*r+8)
			}
			if b.Rect.Width < cards[0].Rect.Width*0.75 {
				// a half card fits its own title (Draw)
				continue
			}
			if w > b.Rect.Width-2*28 {
				fits = false
			}
		}
		if fits {
			break
		}
	}
	return size
}

// The home cards' kinds, in order: the game, gjentaking (what is
// learnt stays learnt: it comes second), the programs, free practice,
// statistics.
const (
	HomeGame = iota
	HomeReview
	HomeProgram // a group on the home screen
	HomeStats
	HomeCollection
	HomeLessons     // a program on its group's home
	HomeFree        // free practice on a group's home
	HomePerformance // on the home screen: opens Samling and Tal
)

// Kind is what home card i is, and for a group or a program which
// one.
func (p *Home) Kind(i int) (kind, program int) {
	if p.AtPerformance {
		if i == 0 {
			return HomeCollection, -1
		}
		return HomeStats, -1
	}
	if p.HomeGroup >= 0 {
		gr := p.Groups[p.HomeGroup]
		if i < len(gr.Subs) {
			return HomeProgram, gr.Subs[i] // a page of its own
		}
		if len(gr.Subs) == 0 && i < len(gr.Programs) {
			return HomeLessons, gr.Programs[i]
		}
		return HomeFree, -1
	}
	switch n := p.topGroups(); {
	case i == 0:
		return HomeGame, -1
	case i == 1:
		return HomeReview, -1
	case i-2 < n:
		return HomeProgram, i - 2 // a group
	}
	return HomePerformance, -1
}

// cardText is the description and the status line of home card i.
func (p *Home) cardText(i int) (about, status string) {
	kind, prog := p.Kind(i)
	switch kind {
	case HomeGame:
		return // the game card draws its own: rank, record and hearts
	case HomeReview:
		about = "Det du har lært, att før du gløymer det."
		total := p.Cards.Count()
		switch due := p.Cards.DueCount(drill.Now()); {
		case total == 0:
			status = "Ingen kort enno. Ta ein leksjon først."
		case p.Frame.WeeklyTestDue():
			// once a week the card calls for the test
			about, status = "", "Vekeprøva er klar"
		case due == 0:
			soonest, _ := p.Cards.Soonest()
			status = "Ingenting no. Neste kort " +
				drill.InWords(soonest) + "."
		default:
			// the count says enough: the card is the call
			about = ""
			status = fmt.Sprintf("%d kort er klare no", due)
		}
	case HomeCollection:
		about = "Medaljene dine."
		status = collectionStatus()
	case HomeStats:
		about = "Det du forvekslar oftast."
	case HomePerformance:
		about = "Medaljene dine og det du forvekslar oftast."
	case HomeLessons:
		about = p.Programs[prog].About
	case HomeFree:
		about = drill.FreeAbout[p.Groups[p.HomeGroup].Kind]
		if p.Groups[p.HomeGroup].Circle {
			about = drill.CircleFreeAbout
		}
	default:
		about = p.Groups[prog].About
	}
	return
}

// collectionStatus stands for the home card's line, for its height only:
// the line itself is drawn as the medals with their counts
// (DrawMedalRow).
func collectionStatus() string { return "0" }
