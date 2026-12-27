package main

// Progress is written in one step, and one upload at a time.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// putFrom uploads a document from an address, for the limit a minute is
// the address's.
func (x tester) putFrom(address, path, session, body string) int {
	r := httptest.NewRequest("PUT", "/gehoer-lagring/"+path,
		strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+session)
	r.Header.Set("X-Forwarded-For", address)
	w := httptest.NewRecorder()
	x.s.ServeHTTP(w, r)
	return w.Code
}

// Two uploads at once, as from two tabs, leave one of them whole, and
// neither is refused.
func TestTwoUploadsAtOnce(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	guest := strings.Repeat("g", 22)
	names, _ := os.ReadDir(filepath.Join(x.s.dir, "framgang"))
	if len(names) != 0 {
		t.Fatal("the account has progress already")
	}
	broken, refused := 0, 0
	const rounds = 40 // one in seven went wrong before
	for i := range rounds {
		var wg sync.WaitGroup
		codes := make([]int, 4)
		for j := range codes {
			body := `{"filer":{"a":"` +
				strings.Repeat("x", 60_000+j*701) + `"}}`
			path := "framgang"
			if j > 1 {
				path = "gjest/" + guest
			}
			wg.Go(func() {
				codes[j] = x.putFrom("round "+strconv.Itoa(i),
					path, session, body)
			})
		}
		wg.Wait()
		for _, code := range codes {
			if code != http.StatusNoContent {
				refused++
			}
		}
		for _, folder := range []string{"framgang", "gjester"} {
			for _, f := range x.filesIn(folder) {
				if !json.Valid([]byte(f)) {
					broken++
				}
			}
		}
	}
	if broken > 0 || refused > 0 {
		t.Errorf("of %d rounds: %d broken files, %d refused uploads",
			rounds, broken, refused)
	}
	for _, folder := range []string{"framgang", "gjester"} {
		if n := len(x.filesIn(folder)); n != 1 {
			t.Errorf("%s holds %d files, want 1", folder, n)
		}
	}
}

// filesIn is what the files in a folder of the server hold.
func (x tester) filesIn(folder ...string) (all []string) {
	x.t.Helper()
	dir := filepath.Join(append([]string{x.s.dir}, folder...)...)
	entries, _ := os.ReadDir(dir) // none there is none in it
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			x.t.Fatal(err)
		}
		all = append(all, string(data))
	}
	return all
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
