package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gehoer/internal/files"
)

// madeGuest is a made-up guest who has given n answers and hidden tones,
// in a server's folder made for the test, with the logs written by
// write.
func madeGuest(t *testing.T, n int,
	write func([]string) string) *store {
	t.Helper()
	var answers, tones []string
	from := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for i := range n {
		at := from.Add(time.Duration(i) * time.Minute).
			Format(time.RFC3339Nano)
		answers = append(answers, fmt.Sprintf(`{"time":%q,`+
			`"shape":%d,"chosen":%d,"millis":2310,`+
			`"source":"spel"}`, at, i%12, i%11))
		tones = append(tones, fmt.Sprintf(`{"time":%q,"shape":%d,`+
			`"tone":"løynd %d","result":"stjerne"}`,
			at, i%12, i))
	}
	doc, err := json.Marshal(document{Files: map[string]string{
		gameFolder + answersFile: write(answers),
		gameFolder + tonesFile:   write(tones),
	}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	guests := filepath.Join(dir, "gjester")
	if err := os.Mkdir(guests, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(guests, "prove.json")
	if err := os.WriteFile(path, doc, 0o600); err != nil {
		t.Fatal(err)
	}
	return &store{folder: t.TempDir(), server: dir}
}

// The same answers are counted from a packed log as from a plain one, and
// a damaged piece takes only its own with it.
func TestReadsPackedLogs(t *testing.T) {
	const n = 2000
	packed := func(lines []string) string {
		log := files.PackLines(slices.Values(lines))
		if !files.HasPacked(log) {
			t.Fatal("too few lines to pack")
		}
		return log
	}
	plain := func(lines []string) string {
		return strings.Join(lines, "\n") + "\n"
	}
	answers, tones := madeGuest(t, n, plain).read("")
	got, gotTones := madeGuest(t, n, packed).read("")
	const guest = guestMark + "prove"
	if len(answers[guest]) != n || len(tones[guest]) != n {
		t.Fatalf("plain: %d answers, %d tones",
			len(answers[guest]), len(tones[guest]))
	}
	if a, b := fmt.Sprint(got), fmt.Sprint(answers); a != b {
		t.Errorf("packed: %d answers, not the same", len(got[guest]))
	}
	if a, b := fmt.Sprint(gotTones), fmt.Sprint(tones); a != b {
		t.Errorf("packed: %d tones, not the same",
			len(gotTones[guest]))
	}

	got, _ = madeGuest(t, n, func(lines []string) string {
		log := packed(lines)
		return log[:60] + "?" + log[61:]
	}).read("")
	if k := len(got[guest]); k < n/2 || k == n {
		t.Errorf("one piece damaged: %d answers of %d", k, n)
	}
}
