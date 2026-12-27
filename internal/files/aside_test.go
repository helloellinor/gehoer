package files

import (
	"strings"
	"testing"
)

// A copy in a browser comes back as it was, lies where the page does not
// look for what it is to send, and takes less room than the file.
func TestAsideInABrowser(t *testing.T) {
	s := &mapStore{m: map[string]string{}}
	p := &parts{store: s}
	want := strings.Repeat(`{"stars": 7, "namn": "Æ Ø Å"}`+"\n", 200)
	if !p.writeAside("a.json", []byte(want)) {
		t.Fatal("not stored")
	}
	got, ok := p.readAside("a.json")
	if !ok || string(got) != want {
		t.Errorf("read %d bytes, %v; want %d", len(got), ok, len(want))
	}
	for key, value := range s.m {
		if strings.HasPrefix(key, "/gehoer-lagra/") {
			t.Errorf("%s would be sent to the server", key)
		}
		if len(value) > len(want)/4 {
			t.Errorf("%d characters for %d", len(value), len(want))
		}
	}
	s.m[asideKey+"typed"] = "written by hand"
	if got, _ := p.readAside("typed"); string(got) != "written by hand" {
		t.Errorf("plain: read %q", got)
	}
	s.m[asideKey+"cut"] = s.m[asideKey+"a.json"][:40]
	if _, ok := p.readAside("cut"); ok {
		t.Error("a copy cut short was read")
	}
	p.removeAside("a.json")
	if _, ok := p.readAside("a.json"); ok {
		t.Error("it is still there")
	}
}
