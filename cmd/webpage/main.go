// tinyside makes the page of the browser build with TinyGo and
// Emscripten (package-web.sh) out of the other web build's page,
// web/index.html: the way in, the name and the progress kept on the
// server, the loading picture, the home screen and the service worker
// are the same page for both, kept in one place. What only the other
// build needs is taken out: Go's own runtime (wasm_exec.js) and the
// script that draws for it on the page's side; and the game is started
// by web/wasm/start.js.
// Run: go run ./cmd/webpage <versjon> < web/index.html > index.html
// and, for the teacher's page: … -teacher <version> … > teacher.html
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// head is what stands in place of the script taken out.
const head = `<script>
  // An opaque canvas. raylib blends the alpha channel as well, so wherever
  // it draws something see-through (shadows, the soft edges of letters) the
  // canvas itself would turn see-through and let the page show through.
  (() => {
    const getContext = HTMLCanvasElement.prototype.getContext;
    HTMLCanvasElement.prototype.getContext = function (type, attrs) {
      if (/webgl/.test(type)) attrs = Object.assign({}, attrs, { alpha: false });
      return getContext.call(this, type, attrs);
    };
  })();
</script>
`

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
	// Go's runtime and the page's drawing for it: from the one line to
	// the end of the head
	from := strings.Index(s, `<script src="wasm_exec.js"></script>`)
	to := strings.Index(s, "</head>")
	if from < 0 || to < from {
		fail("wasm_exec.js … </head>")
	}
	s = s[:from] + head + s[to:]
	s = swap(s, `import("./index.js");`, `import("./start.js?v=`+v+`");`)
	s = swap(s, `import("./loading.js")`, `import("./loading.js?v=`+v+`")`)
	s = swap(s, `from "./account.js"`, `from "./account.js?v=`+v+`"`)
	s = swap(s, `<meta charset="utf-8">`, `<meta charset="utf-8">
<meta name="gehoer-versjon" content="`+v+`">`)
	os.Stdout.WriteString(s)
}
