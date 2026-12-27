package menus

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The home cards: how they are laid out and kept, how large their
// titles are set, and what each one says.

// homeKey is all that the home cards' layout and texts depend on. While
// it stays the same, so do they. Every field can be compared, so two keys
// can be, with ==.
type homeKey struct {
	w, h, ts float32 // the screen, and the text's scale
	// area is the room under a page's title: it moves with the camera
	// hole when the phone is turned upside down, though w and h stay
	area          rl.Rectangle
	portrait      bool
	homeGroup     int
	atPerformance bool
	tongue        *localization.Language
	progVer       int // counts up when the progress is saved
	cardVer       int // and when a review card changes
	cardLen       int
	dueCount      int // the cards due now
	// dueBucket changes every five seconds while no card is due, as
	// the review card then says how long it is to the next; and else
	// once a minute, as the weekly test may have fallen due.
	dueBucket int64
}

// homeSnapshot is the home cards' layout and texts, kept between
// frames, and the key they were worked out for. The slices have one
// entry for each card.
type homeSnapshot struct {
	valid bool // false until the first time
	key   homeKey

	cards       []control.Button
	titleSize   float32 // the titles' size, the same on all cards
	textSize    float32 // the size of all words under the titles
	sharedInset float32 // from a card's edge to what stands on it
	// showAbout is whether the card has room for its description.
	showAbout []bool
	// showStatus is whether it has room for the line under that, or on
	// the game's card for the rank and the record.
	showStatus []bool
	// titleOwn is titleSize, or less where the card's title is too
	// wide.
	titleOwn    []float32
	abouts      []string  // the descriptions
	statuses    []string  // the status lines
	passedRatio []float32 // the share of the lessons passed (passedOn)
	reviewOff   bool      // nothing to review now
}

// layout is the home cards' layout and texts. They are worked out anew
// only when something they depend on has changed (homeKey), or while the
// layout tool is open, which moves things without the key knowing.
//
// The order counts: the sizes are found from the texts, the margin from
// the sizes, and the width of a title from the margin.
func (p *Home) layout() *homeSnapshot {
	key := p.layoutKey()
	s := &p.snap
	if s.valid && s.key == key && !p.Frame.Arranging() {
		return s
	}
	cards := p.Buttons()
	n := len(cards)
	*s = homeSnapshot{
		valid:       true,
		key:         key,
		cards:       cards,
		showAbout:   make([]bool, n),
		showStatus:  make([]bool, n),
		titleOwn:    make([]float32, n),
		abouts:      make([]string, n),
		statuses:    make([]string, n),
		passedRatio: make([]float32, n),
		reviewOff:   key.dueCount == 0 && !p.Frame.WeeklyTestDue(),
	}
	for i := range cards {
		s.abouts[i], s.statuses[i] = p.cardText(i)
		s.passedRatio[i] = p.passedOn(i)
	}
	withAbout := p.fitText(s)
	p.fitInset(s, withAbout)
	p.fitStatuses(s)
	p.fitTitles(s)
	return s
}

// layoutKey is what the layout depends on, as it is now.
func (p *Home) layoutKey() homeKey {
	now := drill.Now()
	due := p.Cards.DueCount(now)
	bucket := now.Unix() / 5
	if due > 0 {
		bucket = now.Unix() / 60
	}
	return homeKey{
		w:             look.ScreenWidth,
		h:             look.ScreenHeight,
		ts:            look.TextScale(),
		area:          p.PageRoom(),
		portrait:      look.Portrait(),
		homeGroup:     p.HomeGroup,
		atPerformance: p.AtPerformance,
		tongue:        p.Tongue,
		progVer:       p.Progress.Version(),
		cardVer:       p.Cards.Version(),
		cardLen:       len(p.Cards.Cards),
		dueCount:      due,
		dueBucket:     bucket,
	}
}

// contentHeight is the height of what stands on card i at the sizes
// kept in s, with the description or without.
func (p *Home) contentHeight(s *homeSnapshot, i int,
	withAbout bool) float32 {
	return p.cardContentHText(i, s.cards[i], s.titleSize, s.textSize,
		s.abouts[i], s.statuses[i], withAbout)
}

// contentRoom is the height card i has for that: down to the bar along
// its foot, and the air over the title's capitals besides, since the
// margin is measured to their ink (CapOffset).
func (p *Home) contentRoom(s *homeSnapshot, i int) float32 {
	return s.cards[i].Rect.Height - p.cardBand(i) +
		p.CapOffset(s.titleSize)
}

// fitText finds the size of the titles and of the words under them, and
// reports whether the cards are high enough for descriptions.
//
// The descriptions stay, on a small phone too: first the description
// steps down, then the titles with it, as far as 0.6 of their size; only
// cards too low even then (a phone's browser with its bars) show the
// titles and the status alone.
func (p *Home) fitText(s *homeSnapshot) (withAbout bool) {
	full := p.cardTitleSize(s.cards)
	for s.titleSize = full; s.titleSize >= full*0.6; s.titleSize-- {
		s.textSize = 21
		for s.textSize > 12 && !p.allFit(s) {
			s.textSize--
		}
		if p.aboutsFit(s) {
			return true
		}
	}
	s.titleSize, s.textSize = full, 15
	return false
}

// allFit reports whether every card has room for all its words with the
// full margin, 28, over and under them.
func (p *Home) allFit(s *homeSnapshot) bool {
	for i := range s.cards {
		if p.contentHeight(s, i, true) > p.contentRoom(s, i)-2*28 {
			return false
		}
	}
	return true
}

// aboutsFit reports whether the descriptions have room with the least
// margin. A card with no description (the game) has no say, nor has one
// with a status line, which comes first: it decides for itself
// (fitInset).
func (p *Home) aboutsFit(s *homeSnapshot) bool {
	for i := range s.cards {
		with := p.contentHeight(s, i, true)
		if s.statuses[i] != "" || with == p.contentHeight(s, i, false) {
			continue
		}
		if p.contentRoom(s, i)-with < 2*cardMinMargin {
			return false
		}
	}
	return true
}

// fitInset finds the margin inside the cards, one for all: the smallest
// any card needs. It also settles which cards show their description.
//
// The margin is the same on every side of the card, concentric with its
// corner; on a card too low for it the margin gives way, so the content
// keeps cardMinMargin clear of the bottom. A card with a status line too
// keeps its description only where both fit.
func (p *Home) fitInset(s *homeSnapshot, withAbout bool) {
	s.sharedInset = 28
	for i := range s.cards {
		room := p.contentRoom(s, i)
		show := withAbout
		if s.statuses[i] != "" &&
			room-p.contentHeight(s, i, true) < 2*cardMinMargin {
			show = false
		}
		s.showAbout[i] = show
		left := room - p.contentHeight(s, i, show)
		s.sharedInset = min(s.sharedInset,
			max(cardMinMargin, left-cardMinMargin))
	}
}

// cardFoot is the least room between a card's last line and its foot, or
// the bar along it. The first letter stands in the round corner, and
// closer than this the corner's curve would cut it.
const cardFoot = 4

// fitStatuses settles which cards show their status line, and whether
// the game's shows the rank. On a card too low for the line, even with
// the least margin, the title stands alone: a text is shown whole or not
// at all, and is never set smaller or tighter to make room.
//
// That happens where a browser on a small phone keeps its bars: from
// some 640 points high and down, on a screen 375 wide.
func (p *Home) fitStatuses(s *homeSnapshot) {
	for i, b := range s.cards {
		foot := b.Rect.Height - p.cardBand(i) - cardFoot
		line := s.textSize * look.TextScale()
		width := b.Rect.Width - 2*s.sharedInset
		var bottom float32
		switch kind, _ := p.Kind(i); {
		case kind == HomeGame:
			bottom = p.underTitle(s) + rankGap + line
		case kind == HomeCollection || s.statuses[i] == "":
			// the medals find their own place (DrawMedalRow)
			s.showStatus[i] = true
			continue
		default:
			more := p.lineCount(s.statuses[i], s.textSize,
				width) - 1
			bottom = p.statusTop(s, i) + line +
				float32(more)*line*1.3
		}
		s.showStatus[i] = bottom <= foot
	}
}

// underTitle is how far down a card the titles' line ends. It is the
// same on every card, whatever size the card's own title has, so the
// words of a row stand level.
func (p *Home) underTitle(s *homeSnapshot) float32 {
	return s.sharedInset - p.CapOffset(s.titleSize) +
		s.titleSize*look.TextScale()
}

// statusTop is how far down card i its status line begins: under the
// title, and under the description where that is shown.
func (p *Home) statusTop(s *homeSnapshot, i int) float32 {
	y := p.underTitle(s) + cardGap
	if about := s.abouts[i]; about != "" && s.showAbout[i] {
		n := p.lineCount(about, s.textSize,
			s.cards[i].Rect.Width-2*s.sharedInset)
		y += float32(n)*s.textSize*1.3*look.TextScale() + cardGap
	}
	return y
}

// fitTitles finds each title's own size. A half card's title steps down
// only where it must; the two halves of one place take the smaller size,
// so they match.
func (p *Home) fitTitles(s *homeSnapshot) {
	fit := func(c control.Button) float32 {
		size := s.titleSize
		for size > 12 && p.WidthIn(p.TitleFont, c.Label, size) >
			c.Rect.Width-2*s.sharedInset {
			size--
		}
		return size
	}
	for i, b := range s.cards {
		own := fit(b)
		for _, c := range s.cards {
			if c.Rect.Y == b.Rect.Y &&
				c.Rect.Width == b.Rect.Width {
				own = min(own, fit(c))
			}
		}
		s.titleOwn[i] = own
	}
}

// passedOn is the share of the lessons passed on home card i: of a
// group's all programs, or of one program. It is -1 where no lesson has a
// score to pass, and so for other cards.
func (p *Home) passedOn(i int) float32 {
	kind, at := p.Kind(i)
	var programs []int
	switch kind {
	case HomeProgram:
		programs = p.Groups[at].Programs
	case HomeLessons:
		programs = []int{at}
	}
	passed, total := 0, 0
	for _, q := range programs {
		passed += p.Progress.Passed(p.Programs[q])
		for _, l := range p.Programs[q].Lessons {
			if l.Scored() {
				total++
			}
		}
	}
	if total == 0 {
		return -1
	}
	return float32(passed) / float32(total)
}

// cardGap is the room between the title, the description and the status.
const cardGap = cardMinMargin * look.MinorThird // a minor third: 14.3

// rankGap is the room between the game's title and the rank under it.
const rankGap = 14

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
		return titleSize*ts + rankGap + size*ts
	}
	if !withAbout {
		about = ""
	}
	h := titleSize * ts
	if about != "" {
		h += cardGap + float32(p.lineCount(about, size,
			b.Rect.Width-2*28))*size*1.3*ts
	}
	if kind, _ := p.Kind(i); kind == HomeCollection {
		// the medals' row, larger than a line (DrawMedalRow)
		return h + cardGap + MedalRowScale*size*ts
	}
	if status != "" {
		// one line, or more where a narrow card breaks it
		more := p.lineCount(status, size, b.Rect.Width-2*28) - 1
		h += cardGap + size*ts + float32(more)*size*1.3*ts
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

// The home cards' kinds. The numbers say nothing of the order they stand
// in: that is Kind's.
const (
	// on the home screen: the game, then gjentaking (what is learnt
	// stays learnt: it comes second)
	HomeGame = iota
	HomeReview
	HomeProgram // a group of programs, or a group's page of its own

	// on Yting's home, which HomePerformance opens
	HomeStats
	HomeCollection

	// on a group's home
	HomeLessons // the lessons of one program
	HomeFree    // free practice

	HomePerformance // Yting, last on the home screen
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

// Preview gives the player a rank, a record in Spel, a streak, a day's
// goal under way and cards that are due, so every home card has something
// to tell, for screenshots.
func (p *Home) Preview() {
	pr := p.Progress
	pr.Scores["spel"], pr.XP = 1240, 1700
	pr.StreakDays, pr.StreakLast = 6, drill.Today()
	pr.GoalDay, pr.GoalDone = drill.Today(), 13
	for _, shape := range []int{drill.Perf5, drill.Octave, drill.Maj3,
		drill.Perf4, drill.Min3} {
		p.Cards.Introduce(drill.Card{Kind: drill.KindInterval,
			Shape: shape})
	}
}
