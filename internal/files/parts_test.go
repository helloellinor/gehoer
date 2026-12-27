package files

import (
	"fmt"
	"strings"
	"testing"
)

// mapStore is a browser's storage, in memory, that counts what is
// written.
type mapStore struct {
	m       map[string]string
	written int // characters written, all together
}

func (s *mapStore) get(k string) (string, bool) {
	v, ok := s.m[k]
	return v, ok
}
func (s *mapStore) has(k string) bool {
	_, ok := s.m[k]
	return ok
}
func (s *mapStore) set(k, v string) bool {
	s.m[k] = v
	s.written += len(v)
	return true
}
func (s *mapStore) remove(k string) { delete(s.m, k) }

// A log saved before the parts came reads as it was, and lines added
// after it follow it, in order.
func TestPartsKeepTheOldLog(t *testing.T) {
	s := &mapStore{m: map[string]string{"svar": "a\nb\n"}}
	p := parts{store: s}
	p.add("svar", "c\n")
	p.add("svar", "d\n")
	if v, _ := p.read("svar"); v != "a\nb\nc\nd\n" {
		t.Fatalf("read %q", v)
	}
	if s.m["svar"] != "a\nb\n" {
		t.Fatalf("the old entry changed: %q", s.m["svar"])
	}
}

// Each answer writes a part, never the whole log: 5 000 answers of 200
// characters write no more than a part's size each.
func TestAddingWritesOnePart(t *testing.T) {
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	p.keepReserve() // once, before the first
	line := strings.Repeat("x", 199) + "\n"
	for i := 0; i < 5000; i++ {
		before := s.written
		p.add("svar", line)
		if s.written-before > partSize {
			t.Fatalf("answer %d wrote %d", i, s.written-before)
		}
	}
	v, ok := p.read("svar")
	if !ok || len(v) != 5000*len(line) {
		t.Fatalf("read %d characters, want %d", len(v), 5000*len(line))
	}
	if _, ok := s.m["svar"]; ok {
		t.Fatal("a new log needs no entry of its own")
	}
}

// Writing a whole file takes away its parts.
func TestWriteReplacesParts(t *testing.T) {
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	p.add("svar", "a\n")
	p.write("svar", "b\n")
	// the file and the reserve
	if v, _ := p.read("svar"); v != "b\n" || len(s.m) != 2 {
		t.Fatalf("read %q, %d entries", v, len(s.m))
	}
	if _, ok := p.read("ingen"); ok {
		t.Fatal("a file that is not there was read")
	}
}

// The account page may replace everything while the game runs: the
// parts it took away are not counted on.
func TestPartsFollowAStorageChangedOutside(t *testing.T) {
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	p.add("svar", "a\n")
	p.add("svar", "b\n")
	s.m = map[string]string{"svar": "frå tenaren\n"}
	p.add("svar", "c\n")
	if v, _ := p.read("svar"); v != "frå tenaren\nc\n" {
		t.Fatalf("read %q", v)
	}
}

// smallStore is a browser's storage with room for so many characters,
// names and all.
type smallStore struct {
	mapStore
	room int
}

func (s *smallStore) set(k, v string) bool {
	n := len(k) + len(v)
	for name, value := range s.m {
		if name != k {
			n += len(name) + len(value)
		}
	}
	return n <= s.room && s.mapStore.set(k, v)
}

// fillLog adds lines to a log until one is refused, and gives how many
// went in.
func fillLog(p *parts) (lines int) {
	for p.add("svar", strings.Repeat("x", 159)+"\n") {
		lines++
	}
	return lines
}

// When a log has filled the browser, the small files still grow: they
// have the reserve, and the log does not get it.
func TestSmallFilesSaveInAFullBrowser(t *testing.T) {
	s := &smallStore{mapStore{m: map[string]string{}}, 1 << 20}
	p := parts{store: s}
	p.write("framgang", `{"stars":9}`)
	lines := fillLog(&p)
	for n := 1000; n <= reserveSize/2; n += 1000 {
		if !p.write("kort", strings.Repeat("k", n)) {
			t.Fatalf("no room for a file of %d", n)
		}
		if fillLog(&p) > 0 {
			t.Fatal("the log took of the reserve")
		}
	}
	if !p.write("framgang", `{"stars":10}`) {
		t.Fatal("no room for one star more")
	}
	if v, _ := p.read("svar"); len(v) != 160*lines {
		t.Fatalf("the log is %d, want %d", len(v), 160*lines)
	}
	if held := len(s.m[reserveKey]); held == 0 {
		t.Fatal("nothing left of the reserve")
	}
}

// A browser that was full before there was a reserve has room for none.
// A small file is then stored without its spaces, and what that frees is
// kept for the small files.
func TestFullBeforeTheReserve(t *testing.T) {
	s := &smallStore{mapStore{m: map[string]string{}}, 1 << 20}
	spaced := "{\n" + strings.Repeat(" ", 4000) + "\"stars\": 9\n}"
	s.m["framgang"] = spaced
	s.m["svar"] = strings.Repeat("x", s.room-len(spaced)-
		len("framgang")-len("svar"))
	p := parts{store: s}
	if p.add("svar", "y\n") {
		t.Fatal("the browser is not full")
	}
	spaced = strings.Replace(spaced, "9", "10", 1)
	if !p.write("framgang", spaced) {
		t.Fatal("no room for one star more")
	}
	if v, _ := p.read("framgang"); v != `{"stars":10}` {
		t.Fatalf("framgang reads %q", v)
	}
	if held := len(s.m[reserveKey]); held < 1000 {
		t.Fatalf("a reserve of only %d", held)
	}
}

// The reserve is written once, not with every answer.
func TestReserveIsTakenOnce(t *testing.T) {
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	p.add("svar", "a\n")
	before := s.written
	p.add("svar", "b\n")
	p.write("kort", "{}")
	if n := s.written - before; n > 100 {
		t.Fatalf("wrote %d characters for two small saves", n)
	}
	// nor by the next visit
	p = parts{store: s}
	before = s.written
	p.write("kort", "{}")
	if n := s.written - before; n > 100 {
		t.Fatalf("the next visit wrote %d characters", n)
	}
}

// fullStore is a browser's storage that is full: it takes nothing.
type fullStore struct{ mapStore }

func (s *fullStore) set(k, v string) bool { return false }

// A refused write or addition is reported, and the file reads as it
// did before.
func TestPartsRefusedWriteKeepsOld(t *testing.T) {
	s := &fullStore{mapStore{m: map[string]string{
		"kort": "{}", "svar": "a\n", "svar#1": "b\n",
	}}}
	p := parts{store: s}
	if p.write("kort", `{"x":1}`) {
		t.Fatal("write reported stored")
	}
	if v, _ := p.read("kort"); v != "{}" {
		t.Fatalf("kort reads %q", v)
	}
	if p.add("svar", "c\n") {
		t.Fatal("add reported stored")
	}
	if v, _ := p.read("svar"); v != "a\nb\n" {
		t.Fatalf("svar reads %q", v)
	}
	if p.last["svar"] != 1 {
		t.Fatalf("last part %d, want 1", p.last["svar"])
	}
}

// Two tabs with the game, each with its own count of the parts: whatever
// order they answer in, every answer of both is kept.
func TestTwoTabsKeepAllAnswers(t *testing.T) {
	for _, packs := range []bool{false, true} {
		s := &mapStore{m: map[string]string{}}
		on := func() bool { return packs }
		a := parts{store: s, packs: on}
		b := parts{store: s, packs: on}
		var want []string
		give := func(p *parts, who string, n int) {
			for range n {
				line := fmt.Sprintf(`{"who":"%s","n":%d,"x":"%s"}`,
					who, len(want), strings.Repeat("x", 150))
				want = append(want, line)
				p.add("svar", line+"\n")
			}
		}
		give(&a, "a", 10)
		give(&b, "b", 1)
		give(&a, "a", 500) // past the end of a part
		give(&b, "b", 1)   // which b has not seen
		give(&a, "a", 1)
		give(&b, "b", 900)
		give(&a, "a", 5)

		fresh := parts{store: s}
		v, _ := fresh.read("svar")
		have := map[string]bool{}
		for line := range LogLines(v) {
			have[line] = true
		}
		lost := 0
		for _, line := range want {
			if !have[line] {
				lost++
			}
		}
		if lost > 0 {
			t.Errorf("packs %v: %d of %d answers lost", packs, lost,
				len(want))
		}
	}
}

// Taking a file away takes its parts too, and leaves the others.
func TestRemoveTakesTheParts(t *testing.T) {
	s := &mapStore{m: map[string]string{"svar": "a\n", "kort": "{}"}}
	p := parts{store: s}
	p.add("svar", "b\n")
	p.remove("svar")
	if v, ok := p.read("svar"); ok {
		t.Errorf("svar reads %q", v)
	}
	if v, _ := p.read("kort"); v != "{}" {
		t.Errorf("kort reads %q", v)
	}
}
