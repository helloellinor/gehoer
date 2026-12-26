package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Every page the web build ships links the app's own icon, both for the
// browser and for the home screen. A page that links none is given the
// icon of whoever else lives on the same host. The links must be
// relative, since the pages are served under more than one path, and
// each must lead to a file flat makes, of the size the link tells.
func TestPagesLinkIcons(t *testing.T) {
	// what package-web.sh makes, from an empty picture; publish-test.sh
	// lays it out as spel/, under the top page it writes itself
	site := t.TempDir()
	game := filepath.Join(site, "spel")
	if err := os.Mkdir(game, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(site, "icon.png")
	empty := image.NewNRGBA(image.Rect(0, 0, full, full))
	if err := writePNG(src, empty); err != nil {
		t.Fatal(err)
	}
	if err := flat(src, game); err != nil {
		t.Fatal(err)
	}
	for _, page := range []struct{ file, dir string }{
		{"web/index.html", game},
		{"web/teacher.html", game},
		{"scripts/publish-test.sh", site}, // the top page
	} {
		b, err := os.ReadFile("../../" + page.file)
		if err != nil {
			t.Fatal(err)
		}
		for _, rel := range []string{"icon", "apple-touch-icon"} {
			t.Run(page.file+" "+rel, func(t *testing.T) {
				linked(t, string(b), rel, page.dir)
			})
		}
	}
}

// linked fails unless the page links one rel, to a PNG under dir.
func linked(t *testing.T, page, rel, dir string) {
	t.Helper()
	links := regexp.MustCompile(`<link rel="`+rel+`"[^>]*>`).
		FindAllString(page, -1)
	if len(links) != 1 {
		t.Fatalf("%d links, want 1", len(links))
	}
	attr := func(name string) string {
		m := regexp.MustCompile(` ` + name + `="([^"]*)"`).
			FindStringSubmatch(links[0])
		if m == nil {
			t.Fatalf("no %s in %s", name, links[0])
		}
		return m[1]
	}
	href := attr("href")
	if strings.HasPrefix(href, "/") || strings.Contains(href, ":") {
		t.Fatalf("%s is not relative", href)
	}
	f, err := os.Open(filepath.Join(dir, href))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if is := fmt.Sprintf("%dx%d", c.Width, c.Height); is != attr("sizes") {
		t.Errorf("%s is %s, the link says %s", href, is, attr("sizes"))
	}
}
