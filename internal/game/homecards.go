package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/menus"
)

// The home cards: how they are laid out and kept, how large their
// titles are set, and what each one says.

// homeLayout returns the cached home-card geometry, font sizes, and card texts,
// rebuilding only when screen size, navigation state, language, progress, or
// due card status changes.
func (g *core) homeLayout() *homeSnapshot {
	now := drill.Now()
	due := g.Cards.DueCount(now)
	bucket := now.Unix() / 5
	if due > 0 {
		bucket = 0
	}
	s := &g.homeSnap
	if !Arranging && s.valid &&
		s.w == look.ScreenWidth && s.h == look.ScreenHeight &&
		s.ts == look.TextScale() && s.portrait == look.Portrait() &&
		s.homeGroup == g.HomeGroup &&
		s.atPerformance == g.AtPerformance && s.tongue == g.Tongue &&
		s.progVer == g.Progress.Version() &&
		s.cardVer == g.Cards.Version() &&
		s.cardLen == len(g.Cards.Cards) && s.dueCount == due &&
		s.dueBucket == bucket {
		return s
	}
	cards := g.homeCards()
	abouts := make([]string, len(cards))
	statuses := make([]string, len(cards))
	for i := range cards {
		abouts[i], statuses[i] = g.cardText(i)
	}
	fullTs := g.cardTitleSize(cards)
	ts, size, withAbout := fullTs, float32(21), false
	cardH := func(i int, b control.Button, ts, size float32,
		withAb bool) float32 {
		return g.cardContentHText(i, b, ts, size, abouts[i],
			statuses[i], withAb)
	}
	// the room below the title on card i, at the title size ts
	room := func(i int, b control.Button) float32 {
		return b.Rect.Height - g.cardBand(i) + g.CapOffset(ts)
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
			if statuses[i] != "" || with == cardH(i, b, ts, size, false) {
				// no description (the game), or a status line, which comes
				// first: such a card decides for itself (aboutFits)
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
		for s > 12 && g.WidthIn(g.TitleFont, c.Label, s) >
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
		kind, prog := g.homeKind(i)
		if kind == homeProgram || kind == homeLessons {
			progs := []int{prog}
			if kind == homeProgram {
				progs = g.Groups[prog].Programs
			}
			passed, total := 0, 0
			for _, q := range progs {
				passed += g.Progress.Passed(g.Programs[q])
				total += len(g.Programs[q].Lessons)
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
		homeGroup:     g.HomeGroup,
		atPerformance: g.AtPerformance,
		tongue:        g.Tongue,
		progVer:       g.Progress.Version(),
		cardVer:       g.Cards.Version(),
		cardLen:       len(g.Cards.Cards),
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
		reviewOff:     due == 0 && !g.weeklyTestDue(),
	}
	return s
}

// cardGap is the room between the title, the description and the status.
const cardGap = cardMinMargin * look.MinorThird // a minor third: 14.3

// cardBand is the height of a home card's bar along its bottom edge, if any.
func (g *core) cardBand(i int) float32 {
	switch kind, _ := g.homeKind(i); kind {
	case homeGame:
		return 14
	case homeProgram, homeLessons:
		return 10
	}
	return 0
}

// isGame reports whether home card i is the game's.
func (g *core) isGame(i int) bool {
	k, _ := g.homeKind(i)
	return k == homeGame
}

// cardMinMargin is the least room a home card's content keeps from its edges.
const cardMinMargin = 12

// cardContentH is the height of what stands on home card i.
// withAbout counts the description in.
// about and status are the card's texts (cardText), read once.
func (g *core) cardContentHText(i int, b control.Button,
	titleSize, size float32, about, status string,
	withAbout bool) float32 {
	ts := look.TextScale()
	if g.isGame(i) {
		return titleSize*ts + 14 + size*ts // the game: title and the rank's row
	}
	if !withAbout {
		about = ""
	}
	h := titleSize * ts
	if about != "" {
		h += cardGap + float32(subLines(about, size,
			b.Rect.Width-2*28))*size*1.3*ts
	}
	if kind, _ := g.homeKind(i); kind == homeCollection {
		// the medals' row, larger than a line (menus.DrawMedalRow)
		return h + cardGap + menus.MedalRowScale*size*ts
	}
	if status != "" {
		// one line, or more where a narrow card breaks it
		h += cardGap + size*ts + float32(subLines(status, size,
			b.Rect.Width-2*28)-1)*size*1.3*ts
	}
	return h
}

// cardTitleSize is one size for the titles of all home cards: 30, or as
// much smaller as the widest title needs on narrow cards (two columns on a
// short phone screen). The game's title has its three hearts beside it.
func (g *core) cardTitleSize(cards []control.Button) float32 {
	size := float32(30)
	for ; size > 18; size-- {
		fits := true
		for i, b := range cards {
			w := g.WidthIn(g.TitleFont, b.Label, size)
			if g.isGame(i) {
				r := 12 * look.TextScale()
				w += 18 + float32(maxLives)*(2*r+8)
			}
			if b.Rect.Width < cards[0].Rect.Width*0.75 {
				continue // a half card fits its own title (drawHome)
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

// The home cards, in order: the game, gjentaking (what is learnt stays
// learnt: it comes second), the programs, free practice, statistics.
const (
	homeGame = iota
	homeReview
	homeProgram // a group on the home screen
	homeStats
	homeCollection
	homeLessons     // a program on its group's home
	homeFree        // free practice on a group's home
	homePerformance // on the home screen: opens Samling and Tal
)

// homeKind is what home card i is, and for a group or a program which
// one.
func (g *core) homeKind(i int) (kind, program int) {
	if g.AtPerformance {
		if i == 0 {
			return homeCollection, -1
		}
		return homeStats, -1
	}
	if g.HomeGroup >= 0 {
		gr := g.Groups[g.HomeGroup]
		if i < len(gr.Subs) {
			return homeProgram, gr.Subs[i] // a page of its own
		}
		if len(gr.Subs) == 0 && i < len(gr.Programs) {
			return homeLessons, gr.Programs[i]
		}
		return homeFree, -1
	}
	switch n := g.topGroups(); {
	case i == 0:
		return homeGame, -1
	case i == 1:
		return homeReview, -1
	case i-2 < n:
		return homeProgram, i - 2 // a group
	}
	return homePerformance, -1
}

// cardText is the description and the status line of home card i.
func (g *core) cardText(i int) (about, status string) {
	kind, p := g.homeKind(i)
	switch kind {
	case homeGame:
		return // the game card draws its own: rank, record and hearts
	case homeReview:
		about = "Det du har lært, att før du gløymer det."
		total := g.Cards.Count()
		switch due := g.Cards.DueCount(drill.Now()); {
		case total == 0:
			status = "Ingen kort enno. Ta ein leksjon først."
		case g.weeklyTestDue():
			// once a week the card calls for the test
			about, status = "", "Vekeprøva er klar"
		case due == 0:
			soonest, _ := g.Cards.Soonest()
			status = "Ingenting no. Neste kort " + drill.InWords(soonest) + "."
		default:
			// the count says enough: the card is the call
			about, status = "", fmt.Sprintf("%d kort er klare no", due)
		}
	case homeCollection:
		about = "Medaljene dine."
		status = g.collectionStatus()
	case homeStats:
		about = "Det du forvekslar oftast."
	case homePerformance:
		about = "Medaljene dine og det du forvekslar oftast."
	case homeLessons:
		about = g.Programs[p].About
	case homeFree:
		about = drill.FreeAbout[g.Groups[g.HomeGroup].Kind]
		if g.Groups[g.HomeGroup].Circle {
			about = drill.CircleFreeAbout
		}
	default:
		about = g.Groups[p].About
	}
	return
}

// collectionStatus stands for the home card's line, for its height only:
// the line itself is drawn as the medals with their counts
// (menus.DrawMedalRow).
func (g *core) collectionStatus() string { return "0" }
