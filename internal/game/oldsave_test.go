package game

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gehoer/internal/drill"
)

// The files in testdata/oldsave were written on 2026-12-22 by the game
// as it was at commit 7d7fa6a, before the medals' rules moved to drill,
// for a player made up for the test. The three that game started from
// are framgang.json, kort.json and svar.jsonl. Those named -after are
// what it saved when it had read them and been given one right answer.
// They are never written again: a difference is a player's medals lost.
const oldSave = "testdata/oldsave"

// A player from before finds the same medals, and what is saved then is
// the same to the letter.
func TestMedalsFromAnOldSave(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	norway(t, "2026-12-22 12:00")
	drill.BuildShapes()
	dir := filepath.Dir(drill.LoadCards().LogPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, f := range []string{"framgang.json", "kort.json",
		"svar.jsonl"} {
		err := os.WriteFile(filepath.Join(dir, f),
			read(filepath.Join(oldSave, f)), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	g := rightGame()
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()

	g.readAnswers()

	checkOldMedals(t, g)
	if got := g.DayBegan.Format("15:04:05"); got != "10:27:30" {
		t.Errorf("today began at %s, want 10:27:30", got)
	}
	fourth := g.masteryOf(drill.KindInterval, drill.Perf4, false)
	second := g.masteryOf(drill.KindInterval, drill.Min2, false)
	if !fourth.Struggled() || second.Struggled() {
		t.Error("the rein kvart is the one usually got wrong, " +
			"and the vesle sekund is not")
	}

	// the stor ters had nine right: the tenth is worth a bronze
	g.countMastery(drill.KindInterval, drill.Maj3, false, true)
	for _, f := range []string{"framgang", "kort"} {
		got := read(filepath.Join(dir, f+".json"))
		want := read(filepath.Join(oldSave, f+"-after.json"))
		if string(got) != string(want) {
			t.Errorf("%s.json is now\n%s\nwant\n%s", f, got, want)
		}
	}
}

// checkOldMedals compares every medal with those the old game showed:
// 0 for none, then bronze, silver and gold.
func checkOldMedals(t *testing.T, g *Game) {
	t.Helper()
	record := medalRecord{&g.core}
	medals := func(k drill.Kind, bass bool) (all []int) {
		for s := range drill.HeardOf(k) {
			all = append(all, record.Medal(k, s, bass))
		}
		return all
	}
	for _, c := range []struct {
		kind drill.Kind
		bass bool
		want []int
	}{
		// the rein kvart (the fifth) keeps its silver though since
		// forgotten; the seventh's is won in the log alone, from
		// before there were medals
		{drill.KindInterval, false,
			[]int{3, 2, 1, 0, 2, 0, 2, 0, 0, 0, 0, 0}},
		{drill.KindInterval, true,
			[]int{1, 1, 1, 1, 1, 2, 1, 1, 1, 1, 1, 1}},
		{drill.KindChord, false,
			[]int{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{drill.KindScale, false, make([]int, 11)},
	} {
		if got := medals(c.kind, c.bass); !slices.Equal(got, c.want) {
			t.Errorf("kind %d, bass %v:\ngot  %v\nwant %v",
				c.kind, c.bass, got, c.want)
		}
	}
	if got := record.BassMedal(); got != 1 {
		t.Errorf("the bass clef's medal is %d, want 1", got)
	}
}
