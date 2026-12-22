package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const funnelPath = "/gehoer-lagring/funnel"

// TestFunnel sends a session's events and finds them kept, one line
// each; a bad session id and a bad event name are turned away.
func TestFunnel(t *testing.T) {
	dir := t.TempDir()
	s, err := newServer(dir, testDomain)
	if err != nil {
		t.Fatal(err)
	}
	x := tester{t, s}
	out := logged(t)
	played := `{"s":"okt-som-svara","b":"abc","k":"finger","ev":[
		{"e":"load_done","v":9000,"ms":9000},
		{"e":"screen:exercise","v":0,"ms":12000},
		{"e":"Ikkje gyldig!","v":0,"ms":13000},
		{"e":"answer","v":1,"ms":15000}]}`
	if w := x.do("POST", funnelPath, "", played); w.Code != 204 {
		t.Fatalf("funnel: %d %s", w.Code, w.Body)
	}
	if !strings.Contains(out.String(), "1 events left out") {
		t.Errorf("the badly named event not logged: %q", out)
	}
	bad := `{"s":"x","k":"finger","ev":[]}`
	if w := x.do("POST", funnelPath, "", bad); w.Code != 400 {
		t.Errorf("a short session id: %d, want 400", w.Code)
	}
	day := time.Now().UTC().Format("2006-01-02")
	kept, err := os.ReadFile(filepath.Join(dir, "funnel", day+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(kept)), "\n")
	if len(lines) != 3 {
		t.Fatalf("kept %d lines, want 3:\n%s", len(lines), kept)
	}
	for _, want := range []string{`"e":"load_done","v":9000`,
		`"e":"screen:exercise"`, `"e":"answer","v":1`} {
		if !strings.Contains(string(kept), want) {
			t.Errorf("kept lacks %s:\n%s", want, kept)
		}
	}
}
