package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
)

// The pages with the account: nothing of the text is cut off, lies over
// anything or runs past the edge, and no word is broken that has room on a
// line. The game's page, the page where an app is signed in and the one of
// the devices, in every state, in four languages, 320 to 1200 wide, with
// text at 100, 150 and 200 % (testdata/account/measure.js). No server and
// no account: they are stubbed.
func TestLargeText(t *testing.T) {
	if testing.Short() {
		t.Skip("opens Firefox")
	}
	t.Parallel()
	const ours = "cmd/devtools/testdata/account/"
	const stub = `<script src="/stub.js"></script>`
	built := strings.NewReplacer("<head>", "<head>"+stub,
		"__APK__", "43 MB", "__MAC__", "58 MB").
		Replace(buildOf(t, "one")["index.html"])
	app := strings.Replace(read(t, "cmd/server/apppage/page.html"),
		"<link", stub+"<link", 1)
	files := map[string]string{
		"/":            "<!doctype html><body>",
		"/measure.js":  read(t, ours+"measure.js"),
		"/stub.js":     read(t, ours+"stub.js"),
		"/game":        built,
		"/account.js":  read(t, ours+"account.js"),
		"/loading.js":  "export const start = async () => {};",
		"/app/page.js": read(t, "cmd/server/apppage/page.js"),
		// as on a device that has the font, wherever the test runs
		"/app/page.css": `@font-face { font-family: Ubuntu;
			src: url("/Ubuntu-R.ttf"); }
			@font-face { font-family: Ubuntu; font-weight: 700;
			src: url("/Ubuntu-M.ttf"); }` +
			read(t, "cmd/server/apppage/page.css"),
	}
	for _, name := range []string{"sign-in", "devices", "done"} {
		files["/app/"+name] = app
	}
	for _, font := range []string{"garamond.woff2", "crimson-pro.woff2",
		"Ubuntu-R.ttf", "Ubuntu-M.ttf"} {
		files["/"+font] = read(t, "assets/fonts/hus/"+font)
	}
	types := map[string]string{"": "text/html; charset=utf-8",
		".js": "text/javascript; charset=utf-8", ".css": "text/css"}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if kind := types[path.Ext(r.URL.Path)]; kind != "" {
			w.Header().Set("Content-Type", kind)
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)

	f := startFirefox(t)
	f.open(s.URL)
	for _, page := range []string{"game", "app"} {
		for _, lang := range []string{"nn", "nb", "en", "fr"} {
			var got struct {
				Count int
				Wrong []string
			}
			f.ask(t, fmt.Sprintf(`import("/measure.js").then(
				(m) => m.measure(%q, %q))`, page, lang), &got)
			t.Logf("%s, %s: %d texts", page, lang, got.Count)
			if got.Count == 0 {
				t.Errorf("%s, %s: no text is seen", page, lang)
			}
			for _, wrong := range got.Wrong {
				t.Errorf("%s, %s, %s", page, lang, wrong)
			}
		}
	}
}
