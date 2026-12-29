package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
	saved "gehoer/internal/files"
)

func gzipped(t *testing.T, data []byte) string {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, err := z.Write(data)
	if err == nil {
		err = z.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// add sends files as an app does, and gives the status and how large the
// upload was.
func (x tester) add(session string, files map[string]string) (r drill.Reply,
	size int, err error) {
	x.t.Helper()
	document := asJSON(x.t, map[string]any{"versjon": 1, "filer": files})
	r, err = drill.Exchange(func(method, path string, body []byte) (int,
		[]byte, error) {
		x.s.hits = map[string][]time.Time{}
		w := x.do(method, "/gehoer-lagring/"+path, session, string(body))
		size += len(body)
		return w.Code, w.Body.Bytes(), nil
	}, []byte(document))
	return r, size, err
}

// years is progress with so many answers, each its own.
func years(answers int) map[string]string {
	at := time.Date(2020, 1, 1, 8, 0, 0, 0, time.UTC)
	var log strings.Builder
	for i := range answers {
		at = at.Add(time.Duration(300+i*7919%1000) * time.Second)
		fmt.Fprintf(&log, `{"time":%q,"kind":0,"shape":%d,"chosen":%d,`+
			`"style":1,"root":28,"millis":%d,"replays":0,"source":`+
			`"trening","device":"mac","midi":[60,%d]}`+"\n",
			at.Format(time.RFC3339Nano), i*31%12, i*17%12,
			900+i*6151%4000, 60+i%12)
	}
	return map[string]string{answersKey: log.String(),
		progressKey: fmt.Sprintf(`{"xp":%d,"scoreScale":2}`, answers*10)}
}

func withAnswer(files map[string]string, n int) map[string]string {
	files = maps.Clone(files)
	files[answersKey] += fmt.Sprintf(`{"time":"2026-12-28T10:%02d:00Z",`+
		`"shape":1,"chosen":1}`+"\n", n)
	return files
}

// An app sends its new answers alone, and what is kept is all of it. Sent
// again it changes nothing.
func TestAddedAnswers(t *testing.T) {
	x, phone := newMerger(t)
	files := years(5000)
	_, first, err := x.add(phone, files)
	if err != nil {
		t.Fatal(err)
	}
	files = withAnswer(files, 1)
	for range 2 {
		r, size, err := x.add(phone, files)
		if err != nil || r.Newer != nil {
			t.Fatalf("%v, newer: %d bytes", err, len(r.Newer))
		}
		if size > 1000 || size > first/50 {
			t.Errorf("%d bytes for one answer, %d for all", size, first)
		}
		if !maps.Equal(x.held(phone), files) {
			t.Error("not all of it is kept")
		}
	}

	// another device's, merged, comes back in few bytes too
	laptop := x.oneMore(phone)
	r, _, err := x.add(laptop, withAnswer(years(5000), 2))
	if err != nil {
		t.Fatal(err)
	}
	got, err := drill.FilesIn(r.Newer)
	if err != nil || len(answersIn(got)) != 5002 ||
		!maps.Equal(got, x.held(phone)) {
		t.Errorf("%d answers come back, %v", len(answersIn(got)), err)
	}
}

// The marks are of a log that another device has changed since.
func TestAddedToAnother(t *testing.T) {
	x, phone := newMerger(t)
	x.keep(phone, years(50))
	short, err := drill.Shorten([]byte(asJSON(t, map[string]any{
		"filer": withAnswer(years(50), 1)})), drill.MarksOf(years(50)))
	if err != nil {
		t.Fatal(err)
	}
	reset := with(years(50), answersKey, `"style":1`, `"style":2`)
	x.s.merge = false
	x.keep(phone, with(reset, progressKey, `500`, `900`))
	before := x.held(phone)
	w := x.do("PUT", "/gehoer-lagring/progress/added", phone,
		gzipped(t, []byte(asJSON(t, short))))
	x.wantStatus("other marks", w, http.StatusConflict)
	if !maps.Equal(x.held(phone), before) {
		t.Error("it changed what is kept")
	}
}

// Years of play, more than the server took before, are kept packed when
// that is turned on, and else refused; then what is kept stands.
func TestMoreThanFits(t *testing.T) {
	x, phone := newMerger(t)
	small, large := years(100), years(60_000)
	if _, _, err := x.add(phone, small); err != nil {
		t.Fatal(err)
	}
	_, _, err := x.add(phone, large)
	if err == nil || !strings.Contains(err.Error(), "413") {
		t.Fatalf("not refused: %v", err)
	}
	if !maps.Equal(x.held(phone), small) {
		t.Fatal("what was refused has changed what is kept")
	}

	analysis := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(saved.PackedVersion))
		}))
	defer analysis.Close()
	x.s.pack, x.s.analyse = true, analysis.URL
	if _, _, err := x.add(phone, large); err != nil {
		t.Fatal(err)
	}
	large = withAnswer(large, 1)
	_, size, err := x.add(phone, large)
	if err != nil || size > 1000 {
		t.Errorf("one more takes %d bytes, %v", size, err)
	}
	held := x.held(phone)
	if !saved.HasPacked(held[answersKey]) ||
		!maps.Equal(answersIn(held), answersIn(large)) {
		t.Error("not all of it is kept, packed")
	}
	// it stays packed when that is turned off again
	x.s.pack = false
	r, _, err := x.add(phone, withAnswer(large, 2))
	if err != nil || r.Newer != nil {
		t.Errorf("turned off again: %v", err)
	}
	if n := len(answersIn(x.held(phone))); n != 60_002 {
		t.Errorf("%d answers", n)
	}
}

// Without packing, as the server runs: all is well up to the limit, the
// log tells of it in good time, and past it what is kept stands.
func TestUpToTheLimit(t *testing.T) {
	x, phone := newMerger(t)
	told := logged(t)
	for _, c := range []struct {
		answers, lines int // in all, that the log has
		fits           bool
	}{
		{15_000, 0, true}, {25_000, 1, true}, {38_000, 2, true},
		{38_001, 2, true}, {45_000, 3, true}, {46_000, 3, false},
	} {
		files := years(c.answers)
		_, _, err := x.add(phone, files)
		if c.fits != (err == nil) ||
			!c.fits && !errors.Is(err, drill.ErrRefused) {
			t.Fatalf("%d answers: %v", c.answers, err)
		}
		if c.fits && !maps.Equal(x.held(phone), files) {
			t.Errorf("%d answers: not all is kept", c.answers)
		}
		if n := strings.Count(told.String(), "NEARLY FULL"); n != c.lines {
			t.Errorf("%d answers: told %d times, want %d",
				c.answers, n, c.lines)
		}
	}
	if n := len(answersIn(x.held(phone))); n != 45_000 {
		t.Errorf("%d answers after the refusal", n)
	}
	if strings.Contains(told.String(), x.accountOf(phone)) {
		t.Error("the log names the account")
	}
}

// Who is past it when the server starts is told of there and then, by
// number and never by name.
func TestNearlyFullAtTheStart(t *testing.T) {
	x := newTester(t)
	told := logged(t)
	keep := func(name string, size int) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(x.s.dir, "framgang", name),
			make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	keep("small.json", nearlyFull-1)
	keep("begun.json.1"+halfWritten, maxSize)
	x.s.tellHowManyNearlyFull()
	if told.Len() > 0 {
		t.Fatalf("nobody is nearly full: %s", told)
	}
	keep("one.json", nearlyFull)
	keep("other.json", nearlyFull+nearlyFull/2)
	x.s.tellHowManyNearlyFull()
	want := "NEARLY FULL: at the start, accounts past 4 MB: 2. The " +
		"largest is 6.0 MB, and the limit is 8 MB\n"
	if !strings.HasSuffix(told.String(), want) ||
		strings.Count(told.String(), "\n") != 1 {
		t.Errorf("told %q", told)
	}
}

// Two that each fit and together do not, without packing: the second is
// told so each time, and nothing is lost.
func TestTogetherTooLarge(t *testing.T) {
	x, phone := newMerger(t)
	mine, other := years(30_000), years(25_000)
	other[answersKey] = strings.ReplaceAll(other[answersKey], `"mac"`,
		`"telefon"`)
	if _, _, err := x.add(phone, mine); err != nil {
		t.Fatal(err)
	}
	laptop := x.oneMore(phone)
	for range 2 {
		_, _, err := x.add(laptop, other)
		if !errors.Is(err, drill.ErrRefused) {
			t.Errorf("the laptop is told %v", err)
		}
	}
	if !maps.Equal(x.held(phone), mine) || len(x.apart(phone)) != 1 {
		t.Errorf("%d copies beside, want one", len(x.apart(phone)))
	}
	if _, _, err := x.add(phone, withAnswer(mine, 1)); err != nil {
		t.Errorf("the phone is told %v", err)
	}
}

// Two that each fit and together do not.
func TestMergedMoreThanFits(t *testing.T) {
	x, phone := newMerger(t)
	analysis := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(saved.PackedVersion))
		}))
	defer analysis.Close()
	x.s.pack, x.s.analyse = true, analysis.URL
	mine := years(30_000)
	other := years(30_000)
	other[answersKey] = strings.ReplaceAll(other[answersKey], `"mac"`,
		`"telefon"`)
	for _, files := range []map[string]string{mine, other} {
		if _, _, err := x.add(phone, files); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(answersIn(x.held(phone))); n != 60_000 ||
		len(x.apart(phone)) != 0 {
		t.Errorf("%d answers in one, %d copies beside", n,
			len(x.apart(phone)))
	}
}

// Made with ill will, or damaged: refused, and nothing is changed.
func TestAddedLimits(t *testing.T) {
	x, phone := newMerger(t)
	mine := years(20)
	x.keep(phone, mine)
	bomb := []byte(`{"document":{"filer":{"x":"` +
		strings.Repeat("a", maxPlain) + `"}}}`)
	noise := strings.Repeat("no gzip ", maxSize/8+1)
	for _, c := range []struct {
		name, body string
		status     int
	}{
		{"unpacks to too much", gzipped(t, bomb), 413},
		{"too much as it is", noise, 413},
		{"not packed", `{"document":{}}`, 400},
		{"not JSON", gzipped(t, []byte("{")), 400},
		{"no document", gzipped(t, []byte("{}")), 400},
		{"null", gzipped(t, []byte(`{"document":null}`)), 400},
		{"cut off", gzipped(t, []byte(`{"document":{}}`))[:20], 400},
	} {
		x.s.hits = map[string][]time.Time{}
		w := x.do("PUT", "/gehoer-lagring/progress/added", phone, c.body)
		x.wantStatus(c.name, w, c.status)
	}
	if !maps.Equal(x.held(phone), mine) {
		t.Error("what is kept has changed")
	}
	for _, path := range []string{"progress/marks", "progress/added"} {
		method := "GET"
		if path == "progress/added" {
			method = "PUT"
		}
		x.wantStatus("signed out", x.do(method, "/gehoer-lagring/"+path,
			"made-up", gzipped(t, []byte(`{"document":{}}`))), 401)
	}
}

// The answer is gzipped for one who asks for it so.
func TestAddedReplyIsGzipped(t *testing.T) {
	x := newTester(t)
	r := httptest.NewRequest("PUT", "/", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	unpacked := func(reply packedReply, err error) (got map[string]any) {
		t.Helper()
		if err != nil || !reply.gzipped {
			t.Fatalf("gzipped %v, %v", reply.gzipped, err)
		}
		z, err := gzip.NewReader(bytes.NewReader(reply.body))
		if err == nil {
			err = json.NewDecoder(z).Decode(&got)
		}
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	full := addedReply{Newer: true, Shortened: &drill.Shortened{
		Document: json.RawMessage(`{"versjon":1}`)}}
	reply, err := x.s.packReply(r, full)
	if got := unpacked(reply, err); got["newer"] != true ||
		got["document"] == nil {
		t.Errorf("%v", got)
	}
	// it takes room until it is sent
	if n := x.s.uploads.all; n < len(reply.body) {
		t.Errorf("%d bytes are counted, of %d", n, len(reply.body))
	}
	reply.done()
	if n := x.s.uploads.all; n != 0 {
		t.Errorf("%d bytes are never given back", n)
	}
	// without room the device is told to fetch it
	x.s.uploads.most = 0
	reply, err = x.s.packReply(r, full)
	if got := unpacked(reply, err); got["newer"] != true ||
		len(got) != 1 {
		t.Errorf("without room: %v", got)
	}
	reply.done()
}

// What installed apps depend on, written out: they are not updated with
// the server. As contract_test.go.
func TestAddedContract(t *testing.T) {
	x, phone := newMerger(t)
	const svar = "/gehoer-lagra/gehoer/svar.jsonl"
	const kort = "/gehoer-lagra/gehoer/kort.json"
	const gang = "/gehoer-lagra/gehoer/framgang.json"
	const points = `{"xp":10,"scoreScale":2}`
	x.keep(phone, map[string]string{svar: "{\"n\":1}\n{\"n\":2}\n",
		kort: "{}", gang: points})
	w := x.do("GET", "/gehoer-lagring/progress/marks", phone, nil)
	x.wantStatus("marks", w, 200)
	// SHA-256 in base64 without padding: of the first line, of both,
	// each with its end, and of all of the cards
	const one = "zt90JyyfyNtUSCg6kyd-fn63U0tx3zvYqzX9mxtzQEw"
	const both = "v_qsVj8JHGHcKNLzfNdNCxm-DEXjseMs7WqT7tdyWGI"
	const cards = "RBNvo1WzZ4oRRq0W9-hknpT7T8If536DEMBg9hyq_4o"
	const xp = "EARRcSyoYUYQ-7Y5TYU-gXbos9y65SMHrYlgjbAZbbM"
	want := `{"` + gang + `":[{"sum":"` + xp + `"}],"` +
		kort + `":[{"sum":"` + cards + `"}],"` + svar +
		`":[{"lines":1,"sum":"` + one + `"},` +
		`{"lines":2,"sum":"` + both + `"}]}` + "\n"
	if got := w.Body.String(); got != want {
		t.Errorf("the marks are\n%s want\n%s", got, want)
	}

	body := `{"begins":{"` + svar + `":{"lines":2,"sum":"` + both +
		`"},"` + gang + `":{"sum":"` + xp + `"}},` +
		`"document":{"versjon":1,"filer":{"` + svar +
		`":"{\"n\":3}\n"}}}`
	w = x.do("PUT", "/gehoer-lagring/progress/added", phone,
		gzipped(t, []byte(body)))
	got := x.wantReply(w)
	if got["newer"] != true { // it lacks the cards
		t.Errorf("answered %v", got)
	}
	begins, _ := got["begins"].(map[string]any)
	document, _ := got["document"].(map[string]any)
	files, _ := document["filer"].(map[string]any)
	if mark, _ := begins[svar].(map[string]any); mark["lines"] != 3.0 ||
		files[svar] != "" || files[kort] == nil {
		t.Errorf("answered %v", got)
	}
}

func (x tester) wantReply(w *httptest.ResponseRecorder) (
	got map[string]any) {
	x.t.Helper()
	x.wantStatus("added", w, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		x.t.Fatal(err)
	}
	return got
}

// One who asks and asks for the marks takes no turn from another player:
// there is a limit to it, and one account has one turn at a time.
func TestMarksHaveALimit(t *testing.T) {
	x, phone := newMerger(t)
	x.keep(phone, years(100))
	refused := 0
	for range marksPerMin + 10 {
		w := x.do("GET", "/gehoer-lagring/progress/marks", phone, nil)
		if w.Code == http.StatusTooManyRequests {
			refused++
		} else {
			x.wantStatus("marks", w, 200)
		}
	}
	if refused != 10 {
		t.Errorf("%d refused, want 10", refused)
	}
	// the marks take nothing from what may be sent
	if got := x.keep(phone, withAnswer(years(100), 1)); got != nil {
		t.Errorf("answered %v", got)
	}

	logged(t)
	x.s.patience = 20 * time.Millisecond
	done, err := x.s.turn(x.accountOf(phone))
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	x.s.hits = map[string][]time.Time{}
	for _, r := range [][2]string{{"GET", "progress/marks"},
		{"PUT", "progress/added"}} {
		w := x.do(r[0], "/gehoer-lagring/"+r[1], phone,
			gzipped(t, []byte(`{"document":{}}`)))
		x.wantStatus(r[1]+" out of turn", w, 503)
		if w.Header().Get("Retry-After") == "" {
			t.Errorf("%s: not told when to come back", r[1])
		}
	}
}
