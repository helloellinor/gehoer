package drill

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// put saves files as the game would: name, content, name, content.
func put(t *testing.T, dir string, of ...string) {
	t.Helper()
	for i := 0; i < len(of); i += 2 {
		err := os.WriteFile(filepath.Join(dir, of[i]),
			[]byte(of[i+1]), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func contentOf(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func copiesOf(t *testing.T, c Copies) []SaveCopy {
	t.Helper()
	all, err := c.List()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// backdate gives the newest copy another time and day, as if it had been
// taken then: two copies in a second would have the same name.
func backdate(t *testing.T, c Copies, id, day string) {
	t.Helper()
	x, err := c.index()
	if err != nil {
		t.Fatal(err)
	}
	s := &x.Copies[len(x.Copies)-1]
	for _, name := range s.Files {
		if err := os.Rename(c.aside(s.ID+"-"+name),
			c.aside(id+"-"+name)); err != nil {
			t.Fatal(err)
		}
	}
	s.ID, s.Day = id, day
	if err := c.writeIndex(x); err != nil {
		t.Fatal(err)
	}
}

// A new build copies what is saved, once. An older one then saves without
// what it does not know, and the copy brings that back, while the log
// keeps the answers given since. That can be undone too.
func TestCopyAndRestore(t *testing.T) {
	dir := t.TempDir()
	c := CopiesIn(dir)
	if err := c.Keep("first"); err != nil {
		t.Fatal(err)
	}
	if n := len(copiesOf(t, c)); n != 0 {
		t.Fatalf("%d copies of nothing", n)
	}
	newer := `{"xp": 50, "fromTheFuture": 1}`
	put(t, dir, "framgang.json", newer, "kort.json", `{"cards":{}}`,
		"svar.jsonl", "a\nb\n")
	for range 2 {
		if err := c.Keep("older"); err != nil {
			t.Fatal(err)
		}
	}
	all := copiesOf(t, c)
	if len(all) != 1 || all[0].XP != 50 || all[0].Before != "older" {
		t.Fatalf("copies: %+v", all)
	}
	backdate(t, c, "20260101-000000", "2026-01-01")

	put(t, dir, "framgang.json", `{"xp": 60}`, "svar.jsonl", "a\nb\nc\n")
	if err := c.Restore("20260101-000000"); err != nil {
		t.Fatal(err)
	}
	if got := contentOf(t, dir, "framgang.json"); got != newer {
		t.Errorf("framgang.json: %s", got)
	}
	if got := contentOf(t, dir, "svar.jsonl"); got != "a\nb\nc\n" {
		t.Errorf("answers lost: %q", got)
	}
	all = copiesOf(t, c)
	if len(all) != 2 || all[1].XP != 60 {
		t.Fatalf("what was there was not copied: %+v", all)
	}

	// a log that has lost lines comes back
	put(t, dir, "svar.jsonl", "a\n")
	if err := c.Restore("20260101-000000"); err != nil {
		t.Fatal(err)
	}
	if got := contentOf(t, dir, "svar.jsonl"); got != "a\nb\n" {
		t.Errorf("the log is %q", got)
	}
}

// Files that do not parse are not copied, the copies there stay, and the
// good one can be put back.
func TestBrokenSaveIsNotCopied(t *testing.T) {
	for _, broken := range []string{`{"xp": 5`, "", "null", "[]"} {
		dir := t.TempDir()
		c := CopiesIn(dir)
		put(t, dir, "framgang.json", `{"xp": 50}`)
		if err := c.Keep("1"); err != nil {
			t.Fatal(err)
		}
		before := copiesOf(t, c)
		put(t, dir, "framgang.json", broken)
		if err := c.Keep("2"); err == nil {
			t.Errorf("%q was taken as sound", broken)
		}
		after := copiesOf(t, c)
		if len(after) != 1 || after[0].ID != before[0].ID {
			t.Errorf("%q: copies %+v", broken, after)
		}
		if err := c.Restore(after[0].ID); err != nil {
			t.Errorf("%q: %v", broken, err)
		}
		got := contentOf(t, dir, "framgang.json")
		if got != `{"xp": 50}` {
			t.Errorf("%q: put back %q", broken, got)
		}
	}
}

// A copy that is damaged is never put in place of what is saved, and a
// list that is damaged stops nothing and takes no copy away.
func TestDamagedCopy(t *testing.T) {
	dir := t.TempDir()
	c := CopiesIn(dir)
	put(t, dir, "framgang.json", `{"xp": 50}`)
	if err := c.Keep("1"); err != nil {
		t.Fatal(err)
	}
	backdate(t, c, "20260101-000000", "2026-01-01")
	copied := "copies/20260101-000000-framgang.json"
	put(t, dir, copied, `{"xp": 5}`, "framgang.json", `{"xp": 70}`)
	if err := c.Restore("20260101-000000"); err == nil {
		t.Error("a damaged copy was put back")
	}
	if got := contentOf(t, dir, "framgang.json"); got != `{"xp": 70}` {
		t.Errorf("framgang.json: %s", got)
	}
	put(t, dir, "copies/list.json", `{"copies": [`)
	if err := c.Keep("2"); err == nil {
		t.Error("the damaged list was not told of")
	}
	if n := len(copiesOf(t, c)); n != 1 {
		t.Errorf("%d copies in the new list, want 1", n)
	}
	contentOf(t, dir, copied) // still there
}

// With nowhere to write, what is saved is as it was and the game goes on.
func TestNoRoomForCopies(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "framgang.json", `{"xp": 50}`, "copies", "a file")
	if err := CopiesIn(dir).Keep("1"); err == nil {
		t.Error("nothing was said")
	}
	if got := contentOf(t, dir, "framgang.json"); got != `{"xp": 50}` {
		t.Errorf("framgang.json: %s", got)
	}
}

// However many builds are tried in a day, the copy from its start stays,
// the days' before it too, and the one with the most points.
func TestCopiesKept(t *testing.T) {
	var all []SaveCopy
	add := func(day, n, xp int) {
		all = kept(append(all, SaveCopy{
			ID:  fmt.Sprintf("%d-%02d", day, n),
			Day: fmt.Sprintf("2026-12-%02d", day), XP: xp}))
	}
	add(1, 0, 900) // then all was lost
	for day := 2; day <= 9; day++ {
		for n := range 20 {
			add(day, n, day)
		}
	}
	var ids []string
	for _, s := range all {
		ids = append(ids, s.ID)
	}
	want := []string{"1-00", "6-00", "7-00", "8-00", "9-00", "9-17",
		"9-18", "9-19"}
	if !slices.Equal(ids, want) {
		t.Errorf("kept %v\nwant %v", ids, want)
	}
}

// Those not kept are taken away, files and all, and the same saved files
// are not copied twice.
func TestOldCopiesGo(t *testing.T) {
	dir := t.TempDir()
	c := CopiesIn(dir)
	for i := range 9 {
		put(t, dir, "framgang.json", fmt.Sprintf(`{"xp": %d}`, i))
		if err := c.Keep(fmt.Sprint("build ", i)); err != nil {
			t.Fatal(err)
		}
		if err := c.Keep(fmt.Sprint("the same ", i)); err != nil {
			t.Fatal(err)
		}
		backdate(t, c, fmt.Sprintf("20260101-00000%d", i),
			"2026-01-01")
	}
	names, err := os.ReadDir(filepath.Join(dir, "copies"))
	if err != nil {
		t.Fatal(err)
	}
	var there []string
	for _, n := range names {
		there = append(there, strings.TrimSuffix(n.Name(),
			"-framgang.json"))
	}
	want := []string{"20260101-000000", "20260101-000006",
		"20260101-000007", "20260101-000008", "list.json"}
	if !slices.Equal(there, want) {
		t.Errorf("in the folder: %v\nwant %v", there, want)
	}
}

// A wish is followed once, though it is read at every start.
func TestRestoreOnce(t *testing.T) {
	dir := t.TempDir()
	c := CopiesIn(dir)
	put(t, dir, "framgang.json", `{"xp": 50}`)
	if err := c.Keep("1"); err != nil {
		t.Fatal(err)
	}
	backdate(t, c, "20260101-000000", "2026-01-01")
	for i, want := range []string{`{"xp": 50}`, `{"xp": 80}`} {
		put(t, dir, "framgang.json", `{"xp": 80}`)
		done, err := c.RestoreOnce("20260101-000000 4711")
		if err != nil || done != (i == 0) {
			t.Errorf("time %d: %v, %v", i, done, err)
		}
		if got := contentOf(t, dir, "framgang.json"); got != want {
			t.Errorf("time %d: %s", i, got)
		}
	}
}
