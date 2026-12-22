package files

import (
	"io"
	"slices"
	"strings"
	"testing"
)

func yes() bool { return true }

// opened is every line a log gives when it is read as the game reads it.
func opened(t *testing.T, p *parts, key string) []string {
	t.Helper()
	r, ok := p.open(key)
	if !ok {
		t.Fatal("no log")
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// plainLog is a store with a log as it is kept today: n lines from an old
// log in its own entry, and the rest in parts.
func plainLog(lines []string, n int) *mapStore {
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	if n > 0 {
		s.m["svar"] = strings.Join(lines[:n], "\n") + "\n"
	}
	for _, line := range lines[n:] {
		p.add("svar", line+"\n")
	}
	return s
}

// plainParts is how many of the log's parts but the last are not packed.
func plainParts(s *mapStore) (n int) {
	p := parts{store: s}
	for i := 1; i < p.lastPart("svar"); i++ {
		if !IsPacked(s.m[partKey("svar", i)]) {
			n++
		}
	}
	return n
}

// Nothing is packed while the switch is off, and what is packed already is
// read all the same.
func TestSwitchOff(t *testing.T) {
	want := answers(2000)
	for name, packs := range map[string]func() bool{"no switch": nil,
		"off": func() bool { return false }} {
		s := plainLog(want, 500)
		p := parts{store: s, packs: packs}
		p.add("svar", "more\n")
		for key, v := range s.m {
			if HasPacked(v) {
				t.Errorf("%s: %s is packed", name, key)
			}
		}
	}
	s := plainLog(want, 500)
	on := parts{store: s, packs: yes}
	on.add("svar", "one\n")
	on.add("svar", "two\n")
	off := parts{store: s}
	off.add("svar", "three\n")
	got := opened(t, &off, "svar")
	if !slices.Equal(got, append(slices.Clone(want),
		"one", "two", "three")) {
		t.Errorf("%d lines, want %d", len(got), len(want)+3)
	}
}

// With each answer one piece is packed, until only the last part is
// plain, over as many visits as it takes. The log reads the same all the
// way, and as the page sends it.
func TestPackedOneByOne(t *testing.T) {
	want := answers(4000)
	for _, old := range []int{0, 3, 1500} {
		s := plainLog(want, old)
		before := plainParts(s)
		if before < 5 {
			t.Fatalf("only %d plain parts", before)
		}
		all := slices.Clone(want)
		for i := range 4 * before {
			// a new visit for every third answer
			p := &parts{store: s, packs: yes}
			for range 3 {
				line := answers(i + 1)[i]
				written := s.written
				p.add("svar", line+"\n")
				all = append(all, line)
				if n := s.written - written; n > 3*partSize+
					len(s.m["svar"])+reserveSize {
					t.Fatalf("an answer wrote %d", n)
				}
			}
			if i%5 == 0 && !slices.Equal(
				opened(t, p, "svar"), all) {
				t.Fatalf("after %d visits it reads wrong", i+1)
			}
		}
		if n := plainParts(s); n != 0 {
			t.Errorf("%d old lines: %d parts are plain yet", old, n)
		}
		p := parts{store: s}
		if !slices.Equal(opened(t, &p, "svar"), all) {
			t.Error("it reads wrong when all is packed")
		}
		joined, _ := p.read("svar") // as web/account.js joins it
		if got, bad := read(joined); !slices.Equal(got, all) ||
			bad != nil {
			t.Error("the server would read it wrong")
		}
	}
}

// A browser that was full takes answers again, many times as many as
// before, the small files are saved, and no answer is lost on the way.
func TestPackingMakesRoom(t *testing.T) {
	s := &smallStore{mapStore{m: map[string]string{}}, 1 << 20}
	p := &parts{store: s}
	lines := answers(60000)
	n := 0
	for p.add("svar", lines[n]+"\n") {
		n++
	}
	full := n
	p = &parts{store: s, packs: yes}
	for n < len(lines) && p.add("svar", lines[n]+"\n") {
		n++
	}
	if n < 3*full {
		t.Errorf("%d answers, and %d when packed", full, n)
	}
	if !p.write("kort", strings.Repeat("k", reserveSize/2)) {
		t.Error("no room for the small files")
	}
	if !slices.Equal(opened(t, p, "svar"), lines[:n]) {
		t.Error("it reads wrong")
	}
}

// A browser that was full before there was a reserve: the first answer
// after the switch is on is saved, and the reserve is there.
func TestPackingInAFullBrowser(t *testing.T) {
	s := &smallStore{mapStore{m: map[string]string{}}, 1 << 20}
	old := parts{store: s, reserved: true}
	lines := answers(10000)
	n := 0
	for old.add("svar", lines[n]+"\n") {
		n++
	}
	// not a character left
	left := s.room - len("fill")
	for k, v := range s.m {
		left -= len(k) + len(v)
	}
	if !s.set("fill", strings.Repeat("x", left)) || s.set("x", "") {
		t.Fatal("the browser is not full")
	}
	p := parts{store: s, packs: yes}
	if !p.add("svar", lines[n]+"\n") {
		t.Fatal("the first answer is refused")
	}
	if held := len(s.m[reserveKey]); held != reserveSize {
		t.Errorf("a reserve of %d", held)
	}
	if !slices.Equal(opened(t, &p, "svar"), lines[:n+1]) {
		t.Error("it reads wrong")
	}
}

// The browser may refuse, or the page be closed, at any write: an entry is
// then the old or the new, and no line is lost either way.
func TestPackingStopped(t *testing.T) {
	want := answers(2000)
	s := plainLog(want, 0)
	p := parts{store: &fullStore{*s}, packs: yes}
	p.packNext("svar")
	p.packNext("svar")
	if got := opened(t, &p, "svar"); !slices.Equal(got, want) {
		t.Errorf("refused: %d lines, want %d", len(got), len(want))
	}
}

// An old page adds plain lines after a packed piece, and a piece is cut
// off by something else: the rest reads, and packing goes on around it.
func TestMixedEntry(t *testing.T) {
	want := answers(900)
	piece := mustPack(t, want[:300])
	broken := piece[:len(piece)/2]
	plain := strings.Join(want[300:], "\n") + "\n"
	for name, entry := range map[string]string{
		"its own line": broken + "\n" + piece + "\n" + plain,
		"no line end":  broken + piece + "\n" + plain,
	} {
		s := &mapStore{m: map[string]string{"svar": entry,
			"svar#1": "last\n"}}
		p := parts{store: s, packs: yes}
		all := append(slices.Clone(want), "last")
		for i := range 5 {
			if got := opened(t, &p, "svar"); !slices.Equal(got,
				all) {
				t.Fatalf("%s, %d: %d lines, want %d", name, i,
					len(got), len(all))
			}
			p.packNext("svar")
		}
		if !strings.HasPrefix(s.m["svar"], broken) {
			t.Errorf("%s: the broken piece is gone", name)
		}
		if n := strings.Count(s.m["svar"], packedName); n < 3 {
			t.Errorf("%s: %d pieces: the rest is plain", name, n)
		}
	}
}
