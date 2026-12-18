// webpage makes the page of the browser build (package-web.sh) out of
// web/index.html: the way in, the name and the progress kept on the
// server, the loading picture and the home screen. It marks the
// scripts the page loads with the version, so a new build is never
// mixed with an old one in a browser's cache.
// Run: go run ./cmd/webpage <versjon> < web/index.html > index.html
// and, for the teacher's page: … -teacher <version> … > teacher.html
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func fail(what string) {
	fmt.Fprintln(os.Stderr, "webpage:", what, "was not found in the page")
	os.Exit(1)
}

// swap puts b in place of a, which must be there once.
func swap(s, a, b string) string {
	if strings.Count(s, a) != 1 {
		fail(a)
	}
	return strings.Replace(s, a, b, 1)
}

// teacher makes the teacher's page (web/teacher.html, Sak 218): it wears
// the way in's own style, taken from the page s, so the two never part.
func teacher(s, v string) {
	from := strings.Index(s, "<style>")
	to := strings.Index(s, "</style>")
	page, err := os.ReadFile("web/teacher.html")
	if from < 0 || to < from || err != nil {
		fail("<style> … </style>, eller web/teacher.html")
	}
	out := swap(string(page), "__STIL__", s[from+len("<style>"):to])
	out = swap(out, "__V__", v)
	os.Stdout.WriteString(out)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: webpage [-teacher] <version>")
		os.Exit(1)
	}
	v := os.Args[len(os.Args)-1]
	in, _ := io.ReadAll(os.Stdin)
	s := string(in)
	if os.Args[1] == "-teacher" {
		teacher(s, v)
		return
	}
	s = swap(s, `import("./start.js");`, `import("./start.js?v=`+v+`");`)
	s = swap(s, `import("./loading.js")`, `import("./loading.js?v=`+v+`")`)
	s = swap(s, `from "./account.js"`, `from "./account.js?v=`+v+`"`)
	s = swap(s, `<meta charset="utf-8">`, `<meta charset="utf-8">
<meta name="gehoer-versjon" content="`+v+`">`)
	os.Stdout.WriteString(s)
}
