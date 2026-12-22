package files

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// answers is n made-up lines of an answer log, and between them such as
// may be found in a real one: Nynorsk letters, and lines cut short.
func answers(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		at := fmt.Sprintf("2026-12-14T09:%02d:%02d.%09dZ",
			i/60%60, i%60, i*7919%1e9)
		lines[i] = fmt.Sprintf(`{"time":%q,"kind":0,"shape":%d,`+
			`"chosen":%d,"style":1,"root":28,"millis":%d,`+
			`"replays":0,"source":"leksjon"}`,
			at, i%12, i*5%12, 300+i*31%9000)
		switch i % 50 {
		case 7:
			lines[i] = `{"typed":"løynd, kvårt år, Æ Ø Å – «é» 𝄞"}`
		case 21:
			lines[i] = lines[i][:40] // the browser closed
		case 33:
			lines[i] = "\xff\xfe not letters at all\t\r"
		}
	}
	return lines
}

// read is what LogLines gives: the lines, and the pieces it could not
// unpack.
func read(content string) (lines, bad []string) {
	for line, err := range LogLines(content) {
		if err != nil {
			bad = append(bad, line)
		} else {
			lines = append(lines, line)
		}
	}
	return lines, bad
}

func mustPack(t *testing.T, lines []string) string {
	t.Helper()
	packed, ok := pack(strings.Join(lines, "\n") + "\n")
	if !ok {
		t.Fatal("not packed")
	}
	return packed
}

// Every line comes back letter for letter, in its order, from a log with
// packed and plain lines, and the packed log is much the shorter.
func TestPackedLinesComeBack(t *testing.T) {
	want := answers(2000)
	plain := strings.Join(want, "\n") + "\n"
	packed := PackLines(slices.Values(want))
	if n := strings.Count(packed, packedName); n < 3 {
		t.Fatalf("%d packed pieces", n)
	}
	if len(packed) > len(plain)/2 {
		t.Errorf("packed %d, plain %d", len(packed), len(plain))
	}
	for name, l := range map[string]string{"plain": plain,
		"packed":     packed,
		"no newline": strings.TrimSuffix(packed, "\n")} {
		got, bad := read(l)
		if !slices.Equal(got, want) || bad != nil {
			t.Errorf("%s: %d lines, %d bad; want %d", name,
				len(got), len(bad), len(want))
		}
	}
	// what was added after it, by a page that does not pack
	more := `{"time":"2026-12-15T09:00:00Z"}`
	got, _ := read(packed + more + "\n")
	if len(got) != 2001 || got[2000] != more {
		t.Errorf("added: %d lines", len(got))
	}
	// packed again it is the same
	got, _ = read(packed)
	if again := PackLines(slices.Values(got)); again != packed {
		t.Error("packed again it is another log")
	}
}

// A reader from before this sees a line that is no answer, and goes on.
func TestOldReaderSkipsPacked(t *testing.T) {
	seen := 0
	sc := bufio.NewScanner(strings.NewReader(
		PackLines(slices.Values(answers(1000)))))
	for sc.Scan() {
		var any struct{}
		err := json.Unmarshal(sc.Bytes(), &any)
		if IsPacked(sc.Text()) {
			if err == nil {
				t.Error("a packed piece read as an answer")
			}
			seen++
		}
	}
	if sc.Err() != nil || seen == 0 {
		t.Errorf("%d pieces, then: %v", seen, sc.Err())
	}
}

// Whatever happens to a packed piece, the lines before and after it are
// there, no wrong line is given for its own, and the piece is given back.
func TestDamagedPieceLosesOnlyItself(t *testing.T) {
	a, b, c := answers(30), answers(60)[30:], answers(90)[60:]
	piece := mustPack(t, b)
	before := mustPack(t, a) + "\n"
	after := strings.Join(c, "\n") + "\n"
	without := slices.Concat(a, c)
	all := slices.Concat(a, b, c)

	check := func(at int, damaged, end string) {
		t.Helper()
		lines, bad := read(before + damaged + end + after)
		if len(bad) == 0 && slices.Equal(lines, all) {
			return // no harm done
		}
		if !slices.Equal(lines, without) ||
			!slices.Equal(bad, []string{damaged}) {
			t.Fatalf("at %d of %d, end %q: %d lines, %d bad",
				at, len(piece), end, len(lines), len(bad))
		}
	}
	for i := len(packedName); i < len(piece); i++ {
		check(i, piece[:i], "\n")
		check(i, piece[:i], "") // cut off, and its end with it
		for _, letter := range []string{"A", "7", " ", "\x00", "ø"} {
			check(i, piece[:i]+letter+piece[i+1:], "\n")
		}
	}

	// a plain line cut off, and the piece on the same line
	cut := a[1][:30]
	lines, bad := read(a[0] + "\n" + cut + piece + "\n" + after)
	want := slices.Concat(a[:1], []string{cut}, b, c)
	if !slices.Equal(lines, want) || bad != nil {
		t.Errorf("a cut line: %d lines, %d bad", len(lines), len(bad))
	}
	// two pieces on one line, the first cut off
	half := piece[:len(piece)/2]
	lines, bad = read(half + piece)
	if !slices.Equal(lines, b) || !slices.Equal(bad, []string{half}) {
		t.Errorf("two pieces: %d lines, %d bad", len(lines), len(bad))
	}
}

// A damaged piece is still there, letter for letter, when the log is
// written again.
func TestPackLinesKeepsDamaged(t *testing.T) {
	all := answers(900)
	broken := mustPack(t, all[:300])[:200]
	lines, bad := read(PackLines(slices.Values(slices.Concat(all[:300],
		[]string{broken}, all[300:]))))
	if !slices.Equal(lines, all) || !slices.Equal(bad, []string{broken}) {
		t.Errorf("%d lines, %d bad", len(lines), len(bad))
	}
}

func TestUnpackRefuses(t *testing.T) {
	piece := mustPack(t, answers(30))
	newer := strings.Replace(piece, packedName+"1", packedName+"2", 1)
	if _, err := unpack(newer); !errors.Is(err, errPackedVersion) {
		t.Errorf("a newer format: %v", err)
	}
	// it says that it holds less than it does, or too much
	fields := strings.Fields(piece)
	for _, size := range []string{"1", "-1", "99999999"} {
		fields[1] = size
		_, err := unpack(strings.Join(fields, " "))
		if !errors.Is(err, errPackedDamaged) {
			t.Errorf("size %s: %v", size, err)
		}
	}
	// what a player types is no piece
	typed := `{"typed":"` + packedName + `1 "}`
	lines, bad := read(typed + "\n")
	if !slices.Equal(lines, []string{typed}) || bad != nil {
		t.Errorf("typed: %q, %q", lines, bad)
	}
}

// A small log that would unpack to very much stops in time, and the
// pieces it did not come to are given back.
func TestTooMuchPacked(t *testing.T) {
	piece, ok := pack(strings.Repeat("x\n", partSize/2))
	if !ok {
		t.Fatal("not packed")
	}
	const pieces = 200
	lines, bad := 0, 0
	for _, err := range LogLines(strings.Repeat(piece+"\n", pieces)) {
		if errors.Is(err, errPackedTooMuch) {
			bad++
		} else {
			lines++
		}
	}
	if lines == 0 || lines*lineCost > maxUnpacked ||
		bad != pieces-lines/(partSize/2) {
		t.Errorf("%d lines, %d pieces left", lines, bad)
	}
}

// Any file at all: nothing crashes, and written again it gives the same.
func FuzzLogLines(f *testing.F) {
	lines := answers(60)
	packed, _ := pack(strings.Join(lines, "\n") + "\n")
	f.Add(packed + "\n" + lines[0] + "\n")
	f.Add(lines[1] + packed[:300] + lines[2])
	f.Add(packedName + "2 " + packedName + "1 {" + packedName)
	f.Fuzz(func(t *testing.T, content string) {
		var all, again []string
		for line := range LogLines(content) {
			all = append(all, line)
		}
		packed := PackLines(slices.Values(all))
		for line := range LogLines(packed) {
			again = append(again, line)
		}
		if !slices.Equal(again, all) {
			t.Errorf("%q\nthen %q", all, again)
		}
	})
}
