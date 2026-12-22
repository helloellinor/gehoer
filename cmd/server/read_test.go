package main

// What is answered when a file is there but can't be read: 500, never
// that it is not there. Afterwards the file is put back, and everything
// is as it was.

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lockFile makes a file unreadable until the function it gives is
// called.
func (x tester) lockFile(path string) (unlock func()) {
	x.t.Helper()
	if err := os.Chmod(path, 0); err != nil {
		x.t.Fatal(err)
	}
	unlock = func() { _ = os.Chmod(path, 0o600) }
	x.t.Cleanup(unlock)
	if _, err := os.ReadFile(path); err == nil {
		x.t.Skip("the file is read all the same (as root?)")
	}
	return unlock
}

// sessionPath is the file of a session.
func (x tester) sessionPath(session string) string {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+session)
	return x.s.sessionFile(r)
}

// answer reads a JSON answer into a T.
func answer[T any](x tester, w *httptest.ResponseRecorder) (v T) {
	x.t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		x.t.Fatalf("%d %s: %v", w.Code, w.Body, err)
	}
	return v
}

type codeAnswer struct {
	ID      string `json:"id"`
	Code    string `json:"kode"`
	Session string `json:"okt"`
}

// An account that can't be looked for may exist: nothing is written.
// The file is a link to itself. Looking through it fails, yet a new file
// can be put in its place, and that is what must not happen.
func TestRegisterCheckFails(t *testing.T) {
	x := newTester(t)
	p := newTestPasskey(t)
	file := x.s.accountFile(p.account)
	if err := os.Symlink(file, file); err != nil {
		t.Skip(err)
	}
	x.wantStatus("registrer", x.do("POST", "/gehoer-lagring/registrer",
		"", p.registration(t, x.challenge())), 500)
	st, err := os.Lstat(file)
	if err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the account was written over: %v, %v", st, err)
	}
	for _, folder := range []string{"kontoar", "okter"} {
		files, _ := os.ReadDir(filepath.Join(x.s.dir, folder))
		for _, f := range files {
			if f.Name() != filepath.Base(file) {
				t.Errorf("%s: %s was written", folder, f.Name())
			}
		}
	}
}

// Every route that needs a session: one that can't be read just now is
// no signed-out one. The page forgets its session at a 401.
func TestSessionUnreadable(t *testing.T) {
	x := newTester(t)
	out := logged(t)
	session := x.codeAccount()
	unlock := x.lockFile(x.sessionPath(session))
	class := "klasse/" + strings.Repeat("a", 24)
	routes := []struct{ method, path string }{
		{"GET", "konto"}, {"POST", "passkey"}, {"POST", "byt-kode"},
		{"GET", "framgang"}, {"PUT", "framgang"},
		{"POST", "klasse"}, {"GET", "klassar"}, {"POST", "bli-med"},
		{"POST", "forlat"}, {"GET", class}, {"DELETE", class},
		{"POST", class + "/ut"}, {"POST", class + "/bot"},
	}
	for _, r := range routes {
		x.wantStatus(r.method+" "+r.path, x.do(r.method,
			"/gehoer-lagring/"+r.path, session, `{}`), 500)
	}
	name := filepath.Base(x.sessionPath(session))
	if s := out.String(); s == "" || strings.Contains(s, session) ||
		strings.Contains(s, name) {
		t.Errorf("want the cause logged, and no session: %q", s)
	}
	unlock()
	x.wantStatus("konto then",
		x.do("GET", "/gehoer-lagring/konto", session, nil), 200)
	for _, r := range routes { // and with no session at all
		x.wantStatus(r.method+" "+r.path+", no session", x.do(r.method,
			"/gehoer-lagring/"+r.path, "", `{}`), 401)
	}
}

// logg-inn, konto and passkey read the account's file.
func TestAccountUnreadable(t *testing.T) {
	x := newTester(t)
	logged(t)
	p := x.registered()
	session := x.signIn(p)
	file := x.s.accountFile(p.account)
	signIn := func() *httptest.ResponseRecorder {
		return x.do("POST", "/gehoer-lagring/logg-inn", "",
			p.assertion(x.challenge()))
	}
	check := func(how string) {
		t.Helper()
		x.wantStatus("logg-inn, "+how, signIn(), 500)
		x.wantStatus("konto, "+how, x.do("GET",
			"/gehoer-lagring/konto", session, nil), 500)
		x.wantStatus("passkey, "+how, x.do("POST",
			"/gehoer-lagring/passkey", session,
			newTestPasskey(t).registration(t, x.challenge())), 500)
	}
	unlock := x.lockFile(file)
	check("no right to read")
	unlock()
	kept, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, kept[:9], 0o600); err != nil {
		t.Fatal(err)
	}
	check("half a file")
	if err := os.WriteFile(file, kept, 0o600); err != nil {
		t.Fatal(err)
	}
	x.wantStatus("logg-inn then", signIn(), 200)

	// when the progress was kept can't be seen either
	x.do("PUT", "/gehoer-lagring/framgang", session, `{"filer":{}}`)
	folder := filepath.Join(x.s.dir, "framgang")
	if err := os.Chmod(folder, 0); err != nil {
		t.Fatal(err)
	}
	w := x.do("GET", "/gehoer-lagring/konto", session, nil)
	_ = os.Chmod(folder, 0o700)
	x.wantStatus("konto, progress not seen", w, 500)
}

// A code file that can't be read may be anyone's.
func TestCodeUnreadable(t *testing.T) {
	x := newTester(t)
	out := logged(t)
	made := answer[codeAnswer](x,
		x.do("POST", "/gehoer-lagring/ny-kode", "", nil))
	other := x.codeAccount()
	file := x.s.codeFile(made.Code)
	enter := func() *httptest.ResponseRecorder {
		return x.do("POST", "/gehoer-lagring/kode", "",
			map[string]string{"kode": made.Code})
	}
	replace := func(session string) *httptest.ResponseRecorder {
		return x.do("POST", "/gehoer-lagring/byt-kode", session, nil)
	}
	codes := func() int {
		files, _ := os.ReadDir(filepath.Dir(file))
		return len(files)
	}

	unlock := x.lockFile(file)
	x.wantStatus("kode", enter(), 500)
	// it can't be told whose it is, so neither is told that the old
	// codes are gone, and none is changed
	x.wantStatus("byt-kode, its own", replace(made.Session), 500)
	x.wantStatus("byt-kode, another's", replace(other), 500)
	if n := codes(); n != 2 {
		t.Errorf("%d codes kept, want the 2 from before", n)
	}
	// one bad file must not shut every other account out of konto
	x.wantStatus("konto, another's",
		x.do("GET", "/gehoer-lagring/konto", other, nil), 200)
	if s := out.String(); s == "" ||
		strings.Contains(s, filepath.Base(file)) {
		t.Errorf("want the cause logged, and no name: %q", s)
	}
	unlock()
	x.wantStatus("kode then", enter(), 200)
	x.wantStatus("byt-kode then", replace(made.Session), 200)
	x.wantStatus("the old code then", enter(), 404)

	// the folder can't be listed: nothing is known of any code
	folder := filepath.Dir(file)
	if err := os.Chmod(folder, 0o300); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(folder, 0o700) }()
	x.wantStatus("byt-kode, codes not listed", replace(other), 500)
	x.wantStatus("konto, codes not listed",
		x.do("GET", "/gehoer-lagring/konto", other, nil), 500)
}

// The classes, and what the teacher sees of a pupil.
func TestClassUnreadable(t *testing.T) {
	x := newTester(t)
	out := logged(t)
	teacher, pupil := x.codeAccount(), x.codeAccount()
	newClass := func(name string) codeAnswer {
		return answer[codeAnswer](x, x.do("POST",
			"/gehoer-lagring/klasse", teacher,
			map[string]string{"namn": name}))
	}
	made, second := newClass("8B"), newClass("9A")
	path := "/gehoer-lagring/klasse/" + made.ID
	code := map[string]string{"kode": made.Code}
	join := func() *httptest.ResponseRecorder {
		return x.do("POST", "/gehoer-lagring/bli-med", pupil, code)
	}
	view := func() *httptest.ResponseRecorder {
		return x.do("GET", path, teacher, nil)
	}
	x.wantStatus("bli-med", join(), 200)

	unlock := x.lockFile(x.s.classFile(made.ID))
	x.wantStatus("bli-med, class", join(), 500)
	x.wantStatus("forlat", x.do("POST", "/gehoer-lagring/forlat", pupil,
		map[string]string{"id": made.ID}), 500)
	x.wantStatus("the class", view(), 500)
	x.wantStatus("DELETE", x.do("DELETE", path, teacher, nil), 500)
	for _, what := range []string{"/ut", "/bot"} {
		x.wantStatus(what, x.do("POST", path+what, teacher, `{}`), 500)
	}
	// in the list the class is left out, the others are there
	out.Reset()
	w := x.do("GET", "/gehoer-lagring/klassar", teacher, nil)
	list := answer[struct {
		Teacher []codeAnswer `json:"laerar"`
	}](x, w)
	if w.Code != 200 || len(list.Teacher) != 1 ||
		list.Teacher[0].ID != second.ID {
		t.Errorf("klassar: %d %s, want 9A alone", w.Code, w.Body)
	}
	if s := out.String(); s == "" || strings.Contains(s, made.ID) {
		t.Errorf("want the class left out logged, unnamed: %q", s)
	}
	unlock()

	unlock = x.lockFile(x.s.classCodeFile(made.Code))
	x.wantStatus("bli-med, code", join(), 500)
	unlock()

	folder := filepath.Join(x.s.dir, "klassar")
	if err := os.Chmod(folder, 0o300); err != nil {
		t.Fatal(err)
	}
	w = x.do("GET", "/gehoer-lagring/klassar", teacher, nil)
	_ = os.Chmod(folder, 0o700)
	x.wantStatus("klassar, not listed", w, 500)

	// the pupil's progress, and a repair the teacher has ordered
	broken := `{"streakDays":1,"streakLast":"2026-12-18",` +
		`"brokenDays":9,"brokenLast":"2026-12-15"}`
	x.do("PUT", "/gehoer-lagring/framgang", pupil, map[string]any{
		"filer": map[string]string{progressKey: broken}})
	who := answer[struct {
		Account string `json:"konto"`
	}](x, x.do("GET", "/gehoer-lagring/konto", pupil, nil)).Account
	x.wantStatus("bot", x.do("POST", path+"/bot", teacher,
		map[string]string{"elev": who}), 204)
	for _, file := range []string{x.s.progressFile(who),
		x.s.repairFile(who)} {
		unlock := x.lockFile(file)
		x.wantStatus("the class, a pupil unreadable", view(), 500)
		unlock()
		x.wantStatus("the class then", view(), 200)
	}

	// what a pupil uploads is the pupil's own: a document of another
	// shape is no fault of the server's, and shuts nobody out
	x.do("PUT", "/gehoer-lagring/framgang", pupil, `{"filer":[1]}`)
	x.wantStatus("the class, an odd document", view(), 200)
}

// Progress that is saved is answered as saved, though the teacher's
// order can't be read or taken away; the log is told.
func TestSavedThoughRepairFails(t *testing.T) {
	x := newTester(t)
	out := logged(t)
	session := x.codeAccount()
	who := answer[struct {
		Account string `json:"konto"`
	}](x, x.do("GET", "/gehoer-lagring/konto", session, nil)).Account
	file := x.s.repairFile(who)
	if err := os.WriteFile(file, []byte("2026-12-15"), 0o600); err != nil {
		t.Fatal(err)
	}
	put := func(what string) {
		t.Helper()
		out.Reset()
		x.wantStatus(what, x.do("PUT", "/gehoer-lagring/framgang",
			session, `{"filer":{}}`), 204)
		if s := out.String(); s == "" || strings.Contains(s, who) {
			t.Errorf("%s: want the cause logged, unnamed: %q",
				what, s)
		}
	}
	unlock := x.lockFile(file)
	put("an order not read")
	unlock()
	x.lockFolder("boter")
	put("an order not taken away")
}
