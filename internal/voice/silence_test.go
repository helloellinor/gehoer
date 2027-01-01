package voice

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/localization"
	"gehoer/internal/praise"
	rules "gehoer/internal/run"
)

// Nothing the game gives the voice may be silent. This test reads every
// call of g.speak, g.say and g.flashWords out of the game's code and finds
// what each may say; all of it must be on the list the recordings are made
// from (Texts), and TestEveryLineIsRecorded holds the list to the files.

// shownWithoutVoice are the words shown and never said, on purpose. This
// is the only way to be silent, and each has its reason. A text put
// together as the game runs stands as the code writes it.
var shownWithoutVoice = map[string]string{
	`g.Tr("Høyr skilnaden")`: "a picture of the flash (preview.go)",
	`g.Tr("Grunntonen?")`: "it asks for a tone right after the praise, and " +
		"the ear is to be free for it",
	`"Grunntonen?"`: "the same, in its turn with the voice off",
	`g.Tr("vesle ...")`: "what the key V does while an interval is typed: " +
		"a name to be finished",
	`r.name + ": " + name`: "which medal it was, under «Ny medalje!», " +
		"which is said",
}

// spokenBy tells what a call may say whose text is not a plain string: by
// the file and the text as the code writes it. It gives the texts in the
// language l. A new such call has no place here, and the test asks for it.
var spokenBy = map[string]func(t *testing.T,
	l *localization.Language) []string{
	"voice.go: text": passedOn, // say, which gives it to speak
	"voice.go: part": passedOn, // the parts of what is being said
	// a picture of the praise: the player never sees it
	"preview_praise.go: text": passedOn,
	"habit.go: voice.CatchUpText(goal / dailyGoal - 1)": func(
		*testing.T, *localization.Language) (out []string) {
		for missed := 1; missed <= drill.CatchUpDays; missed++ {
			out = append(out, CatchUpText(missed))
		}
		return out
	},
	"habit.go: said": func(t *testing.T,
		_ *localization.Language) []string {
		return stringsIn(t, "../game/habit.go", "repairStreak")
	},
	"blitz.go: \"komma \" + text": func(*testing.T,
		*localization.Language) (out []string) {
		// the levels have no end; those from 31 are still silent
		for n := 2; n <= 30; n++ {
			out = append(out, fmt.Sprintf("komma Nivå %d", n))
		}
		return out
	},
	"blitz.go: text": func(*testing.T,
		*localization.Language) (out []string) {
		for _, level := range rules.BlitzLadder {
			for _, i := range level {
				s := drill.Shapes[drill.KindInterval][i]
				out = append(out, "Nytt: "+s.Name)
			}
		}
		return out
	},
	"blitz.go: sh.Name":                          shapeNames,
	"playback.go: name":                          shapeOrKeyNames,
	"playback.go: w":                             nameWords,
	"quizhost.go: name":                          shapeNames,
	"quizhost.go: h.Name(t)":                     toneNamesAsked,
	"reward.go: g.q.shapeOf(g.q.Choice).Name":    shapeNames,
	"reward.go: \"komma \" + leadWords[lead](m)": leads,
	"reward.go: \"rim \" + g.q.shapeOf(g.q.Choice).Name": func(
		_ *testing.T, l *localization.Language) (out []string) {
		if l == localization.English {
			return nil // they rhyme only in Norwegian
		}
		for name := range Rhymes {
			out = append(out, "rim "+name)
		}
		return out
	},
	"reward.go: word": func(t *testing.T,
		_ *localization.Language) (out []string) {
		for _, c := range calls(t, "onWrong") {
			arg := c.call.Args[len(c.call.Args)-1]
			out = append(out, plain(t, arg))
		}
		return out
	},
	"scoreboard.go: e.NewRank + \"!\"": func(*testing.T,
		*localization.Language) (out []string) {
		// nor have the ranks; «Meister 2» and on are still silent
		for _, rank := range praise.RankNames {
			out = append(out, rank+"!")
		}
		return out
	},
	"scoreboard.go: l": func(t *testing.T,
		_ *localization.Language) (out []string) {
		said := stringsIn(t, "../scoreboard/scoreboard.go", "closing")
		for _, s := range said {
			if strings.Contains(s, "%d") {
				s = fmt.Sprintf(s, drill.PassPercent)
			}
			out = append(out, s)
		}
		return out
	},
}

// passedOn is for a function that is only given the text by another, whose
// call is read.
func passedOn(*testing.T, *localization.Language) []string { return nil }

// shapeNames are the names of the intervals, chords and scales.
func shapeNames(*testing.T, *localization.Language) (out []string) {
	for _, shapes := range drill.Shapes {
		for _, s := range shapes {
			out = append(out, s.Name)
		}
	}
	return out
}

// shapeOrKeyNames are the names said as something sounds: a shape's, or on
// the circle of fifths a key's.
func shapeOrKeyNames(t *testing.T, l *localization.Language) []string {
	return append(shapeNames(t, l), toneNamesAsked(t, l)...)
}

// nameWords are the intervals' names word by word, the last one also
// falling, as nameAsPlayed in the game takes them apart.
func nameWords(_ *testing.T, l *localization.Language) (out []string) {
	for _, s := range drill.Shapes[drill.KindInterval] {
		words := strings.Fields(l.Tr(s.Name))
		for j, w := range words {
			out = append(out, w, FallWord(w, j, len(words)))
		}
	}
	return out
}

// toneNamesAsked are the names of the tones on the way home from every
// degree, in the six keys the degrees and the circle are asked in
// (quiz.degreeRoots).
func toneNamesAsked(_ *testing.T,
	l *localization.Language) (out []string) {
	for root := range 6 {
		for _, s := range drill.Shapes[drill.KindDegree] {
			tones, _ := gamut.Spell(s, gamut.MiddleC+root)
			for _, w := range gamut.WayHome(tones[0], tones[1]) {
				names := l.NoteNames(w.Diatonic, w.Accidental)
				out = append(out, names[0])
			}
		}
	}
	return out
}

// leads are what may come before a name, with its comma.
func leads(t *testing.T, _ *localization.Language) (out []string) {
	said := stringsIn(t, "../game/reward.go", "leadWords")
	for luck := praise.Double; luck <= praise.Jackpot; luck++ {
		said = append(said, luck.Word())
	}
	for tripled := range 2 {
		said = append(said,
			praise.Moment{Tripled: tripled}.TripleWord())
	}
	for streak := range 100 {
		for runs := range 4 {
			m := praise.Moment{Streak: streak, Runs: runs}
			if s := m.RunWord(); s != "" {
				said = append(said, s)
			}
		}
	}
	for _, missed := range []bool{false, true} {
		said = append(said, praise.Moment{Missed: missed}.EarnedWord())
	}
	grade := stringsIn(t, "../game/reward.go", "gradeWords")
	for n := 2; n <= 6; n++ {
		said = append(said, fmt.Sprintf(grade[0], n))
	}
	for _, s := range said {
		out = append(out, "komma "+s)
	}
	return out
}

// TestNothingIsSilent follows every call to what it may say, in each
// language, and looks for it on the list.
func TestNothingIsSilent(t *testing.T) {
	drill.BuildShapes()
	unused := map[string]bool{}
	for key := range spokenBy {
		unused[key] = true
	}
	for key := range shownWithoutVoice {
		unused[key] = true
	}
	found := calls(t, "speak", "say", "flashWords")
	for _, l := range localization.Languages {

		listed := Texts(l, praise.RankNames, rules.BlitzLadder)
		for _, c := range found {
			written := types.ExprString(c.call.Args[0])
			key := c.file + ": " + written
			delete(unused, key)
			if shownWithoutVoice[written] != "" {
				delete(unused, written)
				continue
			}
			var texts []string
			if _, ok := c.call.Args[0].(*ast.BasicLit); ok {
				texts = []string{plain(t, c.call.Args[0])}
			} else if say := spokenBy[key]; say != nil {
				texts = say(t, l)
			} else {
				t.Errorf("%s gives the voice %s: tell in "+
					"spokenBy what it may be", c.file,
					written)
			}
			for _, text := range texts {
				if !slices.Contains(listed, text) {
					t.Errorf("%s, %s: %q is silent: put "+
						"it in Texts", l.Name,
						c.file, text)
				}
			}
		}
	}
	for key := range unused {
		t.Errorf("no call gives the voice %s any more: take it out",
			key)
	}
}

// ---- reading the code ----

// foundCall is a call in the game's code.
type foundCall struct {
	file string
	call *ast.CallExpr
}

// parsed reads a file of Go code.
func parsed(t *testing.T, path string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// calls are the calls of the methods named, in all of the game's code but
// its tests.
func calls(t *testing.T, names ...string) (out []foundCall) {
	t.Helper()
	files, err := filepath.Glob("../game/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		ast.Inspect(parsed(t, path), func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			f, ok := call.Fun.(*ast.SelectorExpr)
			if ok && slices.Contains(names, f.Sel.Name) {
				out = append(out, foundCall{
					filepath.Base(path), call})
			}
			return true
		})
	}
	if len(out) == 0 {
		t.Fatalf("no calls of %q: have they another name now?", names)
	}
	return out
}

// plain is the text of a plain string in the code.
func plain(t *testing.T, e ast.Expr) string {
	t.Helper()
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		t.Fatalf("%s is not a plain string", types.ExprString(e))
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// stringsIn are the plain strings in one function or variable of a file.
func stringsIn(t *testing.T, path, name string) (out []string) {
	t.Helper()
	collect := func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if ok && lit.Kind == token.STRING {
			if s := plain(t, lit); s != "" {
				out = append(out, s)
			}
		}
		return true
	}
	ast.Inspect(parsed(t, path), func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Name.Name == name {
				ast.Inspect(x, collect)
			}
		case *ast.ValueSpec:
			if x.Names[0].Name == name {
				ast.Inspect(x, collect)
			}
		}
		return true
	})
	if len(out) == 0 {
		t.Fatalf("no text in %s of %s", name, path)
	}
	return out
}
