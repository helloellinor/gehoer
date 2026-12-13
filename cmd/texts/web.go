package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// The way in (web/index.html) is written in nynorsk in its HTML. Two
// lists in its script swap each text for English or bokmål, keyed by
// the nynorsk text itself, and the script's own texts are calls
// t(nynorsk, bokmål, English). The teacher's page (web/teacher.html) is
// in nynorsk only.

var (
	str    = `"((?:[^"\\]|\\.)*)"`
	pairRe = regexp.MustCompile(`\[\s*` + str + `,\s*` + str + `\s*\]`)
	tripRe = regexp.MustCompile(`\bt\(\s*` + str + `,\s*` + str +
		`,\s*` + str + `\s*\)`)
	tagRe = regexp.MustCompile(
		`(?s)<(script|style|svg)\b.*?</(script|style|svg)>|<[^>]+>`)
	plainRe = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

type webText struct{ nn, nb, en string }

func unquote(s string) string {
	return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(s)
}

// pairs reads the [nynorsk, other] pairs of the list that follows mark.
func pairs(page, mark string) map[string]string {
	out := map[string]string{}
	at := strings.Index(page, mark)
	if at < 0 {
		return out
	}
	rest := page[at:]
	if end := strings.Index(rest, "]);"); end > 0 {
		rest = rest[:end]
	}
	for _, g := range pairRe.FindAllStringSubmatch(rest, -1) {
		out[unquote(g[1])] = unquote(g[2])
	}
	return out
}

// indexTexts gives the way in's texts: those in the HTML, with what
// the two lists make of them, and those of the script.
func indexTexts(page string) []webText {
	en := pairs(page, "if (gehoerEngelsk())")
	nb := pairs(page, "if (gehoerBokmal())")
	var out []webText
	seen := map[string]bool{}
	add := func(t webText) {
		if t.nn != "" && !seen[t.nn] {
			seen[t.nn] = true
			out = append(out, t)
		}
	}
	// the HTML's own texts, in the order they stand on the page
	body := page
	if at := strings.Index(body, "<body"); at > 0 {
		body = body[at:]
	}
	for _, s := range strings.Split(tagRe.ReplaceAllString(body, "\n"), "\n") {
		s = strings.TrimSpace(s)
		if !words(s) {
			continue
		}
		add(webText{s, nb[s], en[s]})
	}
	// texts the lists know that the HTML scan did not meet as one piece
	rest := make([]string, 0, len(en))
	for nn := range en {
		rest = append(rest, nn)
	}
	sort.Strings(rest) // a map has no order of its own
	for _, nn := range rest {
		add(webText{nn, nb[nn], en[nn]})
	}
	for _, g := range tripRe.FindAllStringSubmatch(page, -1) {
		add(webText{unquote(g[1]), unquote(g[2]), unquote(g[3])})
	}
	return out
}

// teacherTexts gives the teacher's page's texts: the HTML's, and the
// strings of its script that read as words.
func teacherTexts(page string) []webText {
	var out []webText
	seen := map[string]bool{}
	// the page's own list, «const texts = [ … ];»: three strings a row
	list := ""
	if at := strings.Index(page, "const texts = ["); at > 0 {
		list = page[at:]
		if end := strings.Index(list, "\n  ];"); end > 0 {
			list = list[:end]
		}
	}
	rows := plainRe.FindAllStringSubmatch(list, -1)
	for i := 0; i+2 < len(rows); i += 3 {
		t := webText{unquote(rows[i][1]), unquote(rows[i+1][1]),
			unquote(rows[i+2][1])}
		seen[strings.TrimSpace(t.nn)] = true
		out = append(out, t)
	}
	// a text of the page that the list lacks: shown with no translation
	add := func(s string) {
		s = strings.TrimSpace(s)
		if words(s) && !seen[s] && !strings.Contains(s, "./") &&
			!classes(page, s) {
			seen[s] = true
			out = append(out, webText{nn: s})
		}
	}
	body := page
	if at := strings.Index(body, "<body"); at > 0 {
		body = body[at:]
	}
	plain := tagRe.ReplaceAllString(body, "\n")
	for _, s := range strings.Split(plain, "\n") {
		add(s)
	}
	return out
}

// classes tells whether s is a list of the page's CSS classes, as
// the script hands to an element, and so no text.
func classes(page, s string) bool {
	for _, w := range strings.Fields(s) {
		if !strings.Contains(page, "."+w+" ") &&
			!strings.Contains(page, "."+w+"{") {
			return false
		}
	}
	return true
}

// printWeb writes the web pages' texts and gives how many there were
// and how many lack a translation.
func printWeb(cell func(string) string) (n, missing int) {
	mark := func(s string) string {
		if s == "" {
			missing++
			return "?"
		}
		return cell(s)
	}
	if b, err := os.ReadFile("web/index.html"); err == nil {
		fmt.Print("\n## web/index.html (the way in)\n\n")
		fmt.Println("«?» here: the page's list has no entry for the text,")
		fmt.Println("and the nynorsk is shown as it is.")
		fmt.Println()
		fmt.Println("| nynorsk | bokmål | English |")
		fmt.Println("|---|---|---|")
		for _, t := range indexTexts(string(b)) {
			fmt.Printf("| %s | %s | %s |\n", cell(t.nn), mark(t.nb), mark(t.en))
			n++
		}
	}
	if b, err := os.ReadFile("web/teacher.html"); err == nil {
		fmt.Print("\n## web/teacher.html (the teacher's page)\n\n")
		fmt.Println("The list «texts» at the top of the page's script.")
		fmt.Println()
		fmt.Println("| nynorsk | bokmål | English |")
		fmt.Println("|---|---|---|")
		for _, t := range teacherTexts(string(b)) {
			fmt.Printf("| %s | %s | %s |\n",
				cell(t.nn), mark(t.nb), mark(t.en))
			n++
		}
	}
	return n, missing
}
