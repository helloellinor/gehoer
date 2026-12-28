package game

import (
	"fmt"
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/voice"
)

// Which lines the voice may come to say next. They are unpacked before
// they are needed (voice.Ready), and no others: all that the question now
// asked can lead to, answered right or wrong. A line left out here is said
// all the same, but unpacked in the frame that asks for it;
// TestLinesAreReady tells of those.

// readyVoice has the lines that may follow the question lie ready.
func (g *Game) readyVoice() {
	var texts []string
	switch g.Screen {
	case commons.ScreenExercise:
		texts = g.comingLines()
	case commons.ScreenGameOver, commons.ScreenReviewDone,
		commons.ScreenResult:
		texts = g.boardLines()
	case commons.ScreenHome:
		g.Voice.LookUp(g.Tongue, praise.RankNames,
			voice.Texts(g.Tongue, praise.RankNames,
				run.BlitzLadder))
		return
	}
	g.Voice.Ready(g.Tongue, g.Progress.VoiceOff, praise.RankNames, texts)
}

// comingLines are the lines an answer to this question can bring, the
// likeliest first (voice.soundsAhead).
func (g *Game) comingLines() []string {
	q := &g.q
	if q.mode == modeListen {
		names, _ := g.namesReady()
		return names // no answer: it is only named
	}
	names, right := g.namesReady()
	lines := append([]string{"Feil!"}, names[:right]...)
	if praise.Combo(g.streak) > 1 {
		lines = append(lines, "Kombo broten")
	}
	lines = append(lines, g.dayLines()...)
	if q.mode == modeBlitz {
		// first when the next answer is likely to win the level
		level, leads := g.levelLines(), g.leadLines()
		if g.nearLevel() {
			lines = append(append(lines, level...), leads...)
		} else {
			lines = append(append(lines, leads...), level...)
		}
		lines = append(lines, "Kjapp deg!")
	} else {
		lines = append(lines, g.leadLines()...)
	}
	lines = append(lines, names[right:]...)
	lines = append(lines, "Høyr skilnaden", "Ikkje sant?", "Ny medalje!",
		"Kombo broten")
	if _, asked := q.hidden(); asked {
		// a star, and its points may touch the record
		lines = append(lines, "Stjerne!", "Ny rekord!", "Rekordjakt")
	}
	return lines
}

// nearLevel reports whether the next right answer may win the level: a
// quick one does, or it is a level of the head start.
func (g *Game) nearLevel() bool {
	b := g.q.blitz // a copy, answered for a try
	return b.Right(true, g.Progress.BestLevel)
}

// leadLines are the leads a right answer now may have (praise.Moment), the
// likeliest first.
func (g *Game) leadLines() []string {
	g.right++ // the answer counts itself, for a moment
	m := g.rightMoment(0, praise.Luck(0), praise.News(0))
	g.right--
	m.Streak++
	var lines []string
	if m.Struggled {
		lines = append(lines, "komma Endeleg!")
	}
	if m.GradeUp >= 2 {
		lines = append(lines, "komma "+gradeWords(m))
	}
	if praise.Combo(m.Streak) == 4 {
		lines = append(lines, "komma Gull!")
	}
	if w := m.RunWord(); w != "" {
		lines = append(lines, "komma "+w)
	}
	if m.Missed || m.Fast { // fast it may be: no time is counted yet
		lines = append(lines, "komma "+m.EarnedWord())
	}
	if m.Rhyme {
		lines = append(lines, "rim "+g.q.shapeOf(g.q.Choice).Name)
	}
	lines = append(lines, "komma Flott!")
	lines = append(lines, "komma "+m.TripleWord(), "komma Rått!",
		"komma Jackpot!", "komma Ny rekord!", "komma Rekordjakt")
	if !m.ElectricSaid && m.Streak >= 8 {
		lines = append(lines, "komma Du er elektrisk!")
	}
	return lines
}

// namesReady are the names that may be said of the question: the right
// answer's first, then the others', whole and a word at a time, as
// nameAsPlayed says them, and of their tones where those are named. The
// first right of them are the right answer's.
func (g *Game) namesReady() (lines []string, right int) {
	q := &g.q
	add := func(c int) {
		name, _ := q.label(g.host(), c)
		if !q.traits.NoteNames && q.kind != drill.KindDegree {
			name = q.shapeOf(c).Name
		}
		lines = append(lines, name)
		if q.traits.WordTone {
			words := strings.Fields(g.Tr(name))
			for j, w := range words {
				lines = append(lines, w,
					voice.FallWord(w, j, len(words)))
			}
		}
		if q.kind == drill.KindDegree {
			for _, t := range q.shapeTones(c) {
				lines = append(lines, g.host().Name(t))
			}
		}
	}
	add(q.Choice)
	right = len(lines)
	for c := range q.lesson.Choices {
		if c != q.Choice && q.enabled[c] {
			add(c)
		}
	}
	return lines, right
}

// dayLines are what a right answer now has to say of the day (countRight).
func (g *Game) dayLines() []string {
	var lines []string
	p := g.Progress
	goal := p.RepairGoal(dailyGoal)
	if !p.PlayedToday() {
		if goal > 0 {
			lines = append(lines,
				voice.CatchUpText(goal/dailyGoal-1))
		} else {
			lines = append(lines, "Ny dag")
		}
	}
	if p.GoalDone < dailyGoal {
		lines = append(lines, "Dagens mål!")
	}
	if goal > 0 && p.GoalDone+1 >= goal {
		lines = append(lines, "Rekkja er bøtt!")
	}
	if p.RepairOrdered() {
		lines = append(lines, "Læraren har bøtt rekkja di!")
	}
	return lines
}

// levelLines are those of the next level. One answer may win it.
func (g *Game) levelLines() []string {
	next := g.q.blitz.Level + 1 // counted from 0, but said from 1
	lines := []string{fmt.Sprintf("komma Nivå %d", next+1), "Nivå-ord"}
	if next < len(run.BlitzLadder) {
		for _, s := range run.BlitzLadder[next] {
			sh := drill.Shapes[drill.KindInterval][s]
			lines = append(lines, "Nytt: "+sh.Name)
		}
	}
	return lines
}

// boardLines are those of the board that ends the run: it counts up first,
// so there is time (scoreboard.closing).
func (g *Game) boardLines() []string {
	rank, _, _ := praise.RankOf(g.Progress.XP)
	return []string{"Ein gong til?", "Godt forsøk!",
		"Leksjonen er greidd.",
		fmt.Sprintf("Du treng %d %%.", drill.PassPercent),
		"Ferdig for no.", "Vidare til korta?",
		praise.RankName(rank) + "!"}
}
