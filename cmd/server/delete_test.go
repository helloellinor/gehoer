package main

// What is answered when a delete fails: never that it was done. logg-ut
// is in contract_test.go, for the reader depends on it.

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lockFolder makes a folder of the server's read-only, so that nothing
// in it can be deleted, until the function it gives is called.
func (x tester) lockFolder(name string) (unlock func()) {
	x.t.Helper()
	dir := filepath.Join(x.s.dir, name)
	if err := os.Chmod(dir, 0o500); err != nil {
		x.t.Fatal(err)
	}
	unlock = func() { _ = os.Chmod(dir, 0o700) }
	x.t.Cleanup(unlock) // for TempDir
	if os.WriteFile(filepath.Join(dir, "x"), nil, 0o600) == nil {
		x.t.Skip("the folder is written to all the same (as root?)")
	}
	return unlock
}

// logged gathers what is logged during the test.
func logged(t *testing.T) *bytes.Buffer {
	var out bytes.Buffer
	before := log.Writer()
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(before) })
	return &out
}

// An old code that could not be deleted still opens the account, so no
// new code is given in its place.
func TestReplaceCodeDeleteFails(t *testing.T) {
	x := newTester(t)
	out := logged(t)
	var made struct {
		Code    string `json:"kode"`
		Session string `json:"okt"`
	}
	w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	json.NewDecoder(w.Body).Decode(&made)
	old := x.s.codeFile(made.Code)
	x.s.remove = func(path string) error {
		if path == old {
			return &os.PathError{Op: "remove", Path: path,
				Err: errors.New("disk trouble")}
		}
		return os.Remove(path)
	}

	w = x.do("POST", "/gehoer-lagring/byt-kode", made.Session, nil)
	x.wantStatus("byt-kode, the old code not deleted", w, 500)
	x.wantStatus("the old code", x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": made.Code}), 200)
	files, err := os.ReadDir(filepath.Dir(old))
	if err != nil || len(files) != 1 {
		t.Errorf("%d codes kept, want the old one alone: %v",
			len(files), err)
	}
	if s := out.String(); !strings.Contains(s, "disk trouble") ||
		strings.Contains(s, filepath.Base(old)) {
		t.Errorf("want the cause logged, and no file name: %q", s)
	}

	x.s.remove = os.Remove
	x.wantStatus("byt-kode again", x.do("POST",
		"/gehoer-lagring/byt-kode", made.Session, nil), 200)
	x.wantStatus("the old code then", x.do("POST",
		"/gehoer-lagring/kode", "",
		map[string]string{"kode": made.Code}), 404)
}

// A class is deleted in two steps, its code and itself. If either fails
// the teacher is told, still has the class, and can try again.
func TestDropClassDeleteFails(t *testing.T) {
	for _, folder := range []string{"klassekodar", "klassar"} {
		x := newTester(t)
		out := logged(t)
		teacher := x.codeAccount()
		var made struct {
			ID   string `json:"id"`
			Code string `json:"kode"`
		}
		w := x.do("POST", "/gehoer-lagring/klasse", teacher,
			map[string]string{"namn": "8B"})
		json.NewDecoder(w.Body).Decode(&made)
		path := "/gehoer-lagring/klasse/" + made.ID

		unlock := x.lockFolder(folder)
		x.wantStatus("DELETE, "+folder+" locked",
			x.do("DELETE", path, teacher, nil), 500)
		x.wantStatus("the class, "+folder+" locked",
			x.do("GET", path, teacher, nil), 200)
		if s := out.String(); s == "" ||
			strings.Contains(s, made.ID) ||
			strings.Contains(s, made.Code) {
			t.Errorf("want the cause logged, and no name: %q", s)
		}

		unlock()
		x.wantStatus("DELETE again",
			x.do("DELETE", path, teacher, nil), 204)
		x.wantStatus("the class then",
			x.do("GET", path, teacher, nil), 404)
	}
}
