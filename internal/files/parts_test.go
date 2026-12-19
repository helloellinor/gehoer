package files

import (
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
	if v, _ := p.read("svar"); v != "b\n" || len(s.m) != 1 {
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
