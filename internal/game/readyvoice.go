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
	}
	g.Voice.Ready(g.Tongue, g.Progress.VoiceOff, praise.RankNames, texts)
}

// comingLines are the lines an answer to this question can bring, those
// said at once first.
func (g *Game) comingLines() []string {
	q := &g.q
	if q.mode == modeListen {
		return g.namesReady() // only named
	}
	lines := []string{"Feil!", "Kombo broten"}
	if q.mode == modeBlitz {
		lines = append(lines, "Kjapp deg!")
	}
	lines = append(lines, g.leadLines()...)
	lines = append(lines, g.namesReady()...)
	lines = append(lines, "Høyr skilnaden", "Ikkje sant?", "Ny medalje!")
	if _, asked := q.hidden(); asked {
		// a star, and its points may touch the record
		lines = append(lines, "Stjerne!", "Ny rekord!", "Rekordjakt")
	}
	lines = append(lines, g.dayLines()...)
	if q.mode == modeBlitz {
		lines = append(lines, g.levelLines()...)
	}
	return lines
}

// leadLines are the leads a right answer now may have (praise.LeadOrder).
func (g *Game) leadLines() []string {
	m := g.rightMoment(0, praise.Luck(0), praise.News(0))
	m.Streak++ // the answer counts itself
	lines := []string{"komma Flott!", "komma Rått!", "komma Jackpot!",
		"komma " + m.TripleWord(), "komma Ny rekord!",
		"komma Rekordjakt"}
	if m.Rhyme {
		lines = append(lines, "rim "+g.q.shapeOf(g.q.Choice).Name)
	}
	if w := praise.Cheer(m.Streak); w != "" {
		lines = append(lines, "komma "+w)
	}
	if m.Struggled {
		lines = append(lines, "komma Endeleg!")
	}
	if m.GradeUp >= 2 {
		lines = append(lines, "komma "+gradeWords(m))
	}
	if praise.Combo(m.Streak) == 4 {
		lines = append(lines, "komma Gull!")
	}
	if !m.ElectricSaid && m.Streak >= 8 {
		lines = append(lines, "komma Du er elektrisk!")
	}
	return lines
}

// namesReady are the names that may be said of the question: the right
// answer's first, then the others', whole and a word at a time, as
// nameAsPlayed says them, and of their tones where those are named.
func (g *Game) namesReady() []string {
	q := &g.q
	var lines []string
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
	for c := range q.lesson.Choices {
		if c != q.Choice && q.enabled[c] {
			add(c)
		}
	}
	return lines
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
