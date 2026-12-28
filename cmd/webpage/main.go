// webpage makes the page of the browser build (package-web.sh) out of
// web/index.html: the way in, the name and the progress kept on the
// server, the loading picture and the home screen. It marks the
// scripts the page loads with the version, so a new build is never
// mixed with an old one in a browser's cache.
// Run: go run ./cmd/webpage <version> < web/index.html > index.html
// and, for the teacher's page: … -teacher <version> … > teacher.html
// go run ./cmd/webpage -data <folder> lays out the files the game reads
// (data.go).
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "webpage: "+format+"\n", args...)
	os.Exit(1)
}

// swap puts b in place of a, which must be there once.
func swap(s, a, b string) string {
	if n := strings.Count(s, a); n != 1 {
		fail("%s is in the page %d times, and must be once", a, n)
	}
	return strings.Replace(s, a, b, 1)
}

// language puts the rule for the page's language in it, the same for both
// pages.
func language(s string) string {
	rule, err := os.ReadFile("web/language.js")
	if err != nil {
		fail("%v", err)
	}
	return swap(s, "__LANGUAGE__", strings.TrimSpace(string(rule)))
}

// teacher makes the teacher's page (web/teacher.html, Sak 218): it wears
// the way in's own style, taken from the page s, so the two never part.
func teacher(s, v string) {
	from := strings.Index(s, "<style>")
	to := strings.Index(s, "</style>")
	if from < 0 || to < from {
		fail("no <style> … </style> in the page")
	}
	page, err := os.ReadFile("web/teacher.html")
	if err != nil {
		fail("%v", err)
	}
	out := swap(string(page), "__STIL__", s[from+len("<style>"):to])
	out = language(swap(out, "__V__", v))
	os.Stdout.WriteString(out)
}

func main() {
	if len(os.Args) < 2 {
		fail("usage: webpage [-teacher] <version> < web/index.html, " +
			"or webpage -data <folder>")
	}
	v := os.Args[len(os.Args)-1]
	if os.Args[1] == "-data" {
		if err := layData("assets", v); err != nil {
			fail("%v", err)
		}
		return
	}
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		fail("%v", err)
	}
	s := string(in)
	if os.Args[1] == "-teacher" {
		teacher(s, v)
		return
	}
	s = language(s)
	s = swap(s, `import("./start.js");`, `import("./start.js?v=`+v+`");`)
	s = swap(s, `import("./loading.js")`, `import("./loading.js?v=`+v+`")`)
	s = swap(s, `import("./keep.js")`, `import("./keep.js?v=`+v+`")`)
	s = swap(s, `from "./account.js"`, `from "./account.js?v=`+v+`"`)
	s = swap(s, `<meta charset="utf-8">`, `<meta charset="utf-8">
<meta name="gehoer-versjon" content="`+v+`">`)
	os.Stdout.WriteString(s)
}
