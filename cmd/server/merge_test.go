package main

import (
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"
)

// Whole documents, every one made up here.

const savedAt = "2026-12-18T10:00:00.000Z"

// doc is a document as the page sends it.
func doc(t *testing.T, name string, files map[string]string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"versjon": 1,
		"lagra": savedAt, "namn": name, "filer": files})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// merge merges two documents, and fails the test when it can't.
func merge(t *testing.T, a, b []byte, known *lastSync) []byte {
	t.Helper()
	data, err := mergeDocuments(a, b, known, "")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func filesOf(t *testing.T, data []byte) map[string]string {
	t.Helper()
	d, err := readDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	return d.files
}

// wholeFiles is a device with every file there is.
func wholeFiles() map[string]string {
	return map[string]string{
		answersKey:  rights(morning, 3),
		bonusKey:    stars(morning, 2),
		cardsKey:    `{"cards":{"0/7/0":{"Reps":2}}}`,
		progressKey: `{"best":{"a/0":70},"stars":2,"xp":90}`,
	}
}

// An account with nothing kept yet, or a device with nothing on it: the
// other's progress is all there is.
func TestMergeWithEmpty(t *testing.T) {
	whole := doc(t, "Ola", wholeFiles())
	want := merge(t, whole, whole, nil)
	for name, empty := range map[string][]byte{
		"nothing at all": nil,
		"no fields":      []byte("{}"),
		"no files":       doc(t, "", nil),
		// what the page sends of a file it was not let read
		"a null file": []byte(`{"filer":{"` + answersKey +
			`":null}}`),
	} {
		for order, got := range map[string][]byte{
			"stored": merge(t, empty, whole, nil),
			"sent":   merge(t, whole, empty, nil),
		} {
			if string(got) != string(want) {
				t.Errorf("%s, %s:\n%s\nwant\n%s",
					name, order, got, want)
			}
		}
	}
	got := filesOf(t, want)
	for key, content := range wholeFiles() {
		if strings.HasSuffix(key, logEnd) && got[key] != content {
			t.Errorf("%s changed: %s", key, got[key])
		}
	}
	var p struct{ Stars, XP int }
	err := json.Unmarshal([]byte(got[progressKey]), &p)
	if err != nil || p.Stars != 2 || p.XP != 90 {
		t.Errorf("progress %+v (%v), want 2 stars, 90 XP", p, err)
	}
}

// A damaged file on one device: the other's is used, and the damaged one
// is kept beside it. On both, nothing is merged.
func TestMergeDamaged(t *testing.T) {
	for _, key := range []string{progressKey, cardsKey} {
		const damaged = `{"best":{"a/0":`
		files := wholeFiles()
		files[key] = damaged
		whole, broken := doc(t, "", wholeFiles()), doc(t, "", files)
		want := filesOf(t, merge(t, whole, whole, nil))[key]

		for _, o := range [][2][]byte{{whole, broken},
			{broken, whole}} {
			got := filesOf(t, merge(t, o[0], o[1], nil))
			if got[key] != want {
				t.Errorf("%s: %s\nwant %s",
					key, got[key], want)
			}
			if got[key+backupEnd] != damaged {
				t.Errorf("the damaged %s is gone", key)
			}
		}

		_, err := mergeDocuments(broken, broken, nil, "")
		if !errors.Is(err, errBothDamaged) {
			t.Errorf("%s damaged on both: %v", key, err)
		}

		// a backup from before is not written over
		files[key+backupEnd] = "older"
		got := filesOf(t, merge(t, whole, doc(t, "", files), nil))
		if got[key+backupEnd] != "older" {
			t.Errorf("the backup is now %q", got[key+backupEnd])
		}
	}
}

func TestMergeOtherFiles(t *testing.T) {
	const (
		box   = savedFolder + "future.json"
		log   = savedFolder + "future.jsonl"
		added = savedFolder + "added"
		bak   = progressKey + backupEnd
	)
	a := doc(t, "", map[string]string{log: rights(morning, 1),
		box: "stored", bak: "short", repairKey: mon})
	b := doc(t, "", map[string]string{log: rights(morning, 2),
		box: "sent", bak: "longer", added: "x"})
	want := map[string]string{log: rights(morning, 2),
		box: "stored", bak: "longer", added: "x"}
	got := filesOf(t, merge(t, a, b, nil))
	if !maps.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestMergeDocumentFields(t *testing.T) {
	a := []byte(`{"versjon":1,"lagra":"` + savedAt + `",` +
		`"namn":"Kari","future":[1]}`)
	b := []byte(`{"versjon":1,"lagra":"2026-12-18T09:00:00.000Z",` +
		`"namn":"Kari N","other":2}`)
	for what, c := range map[string]struct {
		known *lastSync
		name  string
	}{
		"nothing known":         {nil, "Kari"},
		"changed on the device": {&lastSync{name: "Kari"}, "Kari N"},
		"changed elsewhere":     {&lastSync{name: "Kari N"}, "Kari"},
	} {
		var got struct {
			Version int    `json:"versjon"`
			Saved   string `json:"lagra"`
			Name    string `json:"namn"`
			Future  []int
			Other   int
		}
		err := json.Unmarshal(merge(t, a, b, c.known), &got)
		if err != nil {
			t.Fatal(err)
		}
		if got.Name != c.name {
			t.Errorf("%s: %q, want %q", what, got.Name, c.name)
		}
		if got.Version != 1 || got.Saved != savedAt ||
			len(got.Future) != 1 || got.Other != 2 {
			t.Errorf("%s: lost something: %+v", what, got)
		}
	}
}

// What is no document, or one of a format to come, is not merged.
func TestMergeRefuses(t *testing.T) {
	good := doc(t, "", wholeFiles())
	for _, text := range []string{"x", "3", `{"filer":3}`,
		`{"versjon":2}`} {
		bad := []byte(text)
		if _, err := mergeDocuments(good, bad, nil, ""); err == nil {
			t.Errorf("merged with the sent %s", bad)
		}
		if _, err := mergeDocuments(bad, good, nil, ""); err == nil {
			t.Errorf("merged with the stored %s", bad)
		}
	}
}

// Two documents near the 8 MB there is room for: how long it takes is
// told with go test -v. And two that are too large together.
func TestMergeLarge(t *testing.T) {
	const answers = 40000
	log := func(from, n int) []byte {
		files := wholeFiles()
		// as the browser writes it, to the microsecond
		at := morning.AddDate(-1, 0, 0).Add(123 * time.Microsecond)
		files[answersKey] = lines(n, func(i int) string {
			i += from
			gap := time.Duration(i) * 601 * time.Second
			return answerLine(at.Add(gap), i%12, i%11)
		})
		return doc(t, "", files)
	}
	phone, laptop := log(0, answers-500), log(500, answers-500)
	start := time.Now()
	got := merge(t, phone, laptop, nil)
	t.Logf("%.2f and %.2f MB merged to %.2f MB in %v",
		mb(phone), mb(laptop), mb(got),
		time.Since(start).Round(time.Millisecond))
	n := strings.Count(filesOf(t, got)[answersKey], "\n")
	if n != answers {
		t.Errorf("%d answers, want %d", n, answers)
	}
	if mb(got) < 7 {
		t.Errorf("only %.2f MB: not near the limit", mb(got))
	}

	_, err := mergeDocuments(phone, log(2*answers, answers/2), nil,
		"")
	if !errors.Is(err, errTooLarge) {
		t.Errorf("too large together: %v", err)
	}
}

func mb(data []byte) float64 { return float64(len(data)) / (1 << 20) }
