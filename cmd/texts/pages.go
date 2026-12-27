package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// A web page is written in nynorsk. Its texts are found three ways:
// the words between its tags, the words of a placeholder or a label
// read aloud, and the words its script asks for with t("…"). Each is a
// key of the page's list «const texts = [ … ];», where a row holds the
// key and then what is shown in nynorsk, bokmål, English and French.

var (
	tagRe = regexp.MustCompile(
		`(?s)<(script|style|svg)\b.*?</(script|style|svg)>|<[^>]+>`)
	attrRe = regexp.MustCompile(`(?:placeholder|aria-label)="([^"]*)"`)
	callRe = regexp.MustCompile(`\bt\(\s*"((?:[^"\\]|\\.)*)"`)
	listRe = regexp.MustCompile(`(?s)(\n *const texts = \[\n).*?( *\];)`)
)

// pageKeys gives the texts of a page, in the order they stand.
func pageKeys(page string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string, trim bool) {
		if trim {
			s = strings.TrimSpace(s)
		}
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	body := page
	if at := strings.Index(body, "<body"); at > 0 {
		body = body[at:]
	}
	plain := tagRe.ReplaceAllString(body, "\n")
	for _, s := range strings.Split(plain, "\n") {
		// between tags a single short word is a text too («Hent»);
		// what the build fills in (__APK__) has no small letter
		if strings.IndexFunc(s, unicode.IsLower) >= 0 {
			add(s, true)
		}
	}
	for _, g := range attrRe.FindAllStringSubmatch(body, -1) {
		if words(g[1]) {
			add(g[1], true)
		}
	}
	// the list itself is no script asking for a text
	script := listRe.ReplaceAllString(page, "")
	for _, g := range callRe.FindAllStringSubmatch(script, -1) {
		var s string
		if json.Unmarshal([]byte(`"`+g[1]+`"`), &s) == nil {
			add(s, false)
		}
	}
	return out
}

// quoted gives s as a string of JavaScript.
func quoted(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s) // a string into memory: it can't fail
	return strings.TrimSpace(b.String())
}

// setList writes the texts into the page's list, a row for each: on
// one line when it fits, else a line for each language.
func setList(page string, texts []entry) (string, error) {
	if !listRe.MatchString(page) {
		return "", errors.New("no list «const texts = [ … ];»")
	}
	var rows []string
	for _, t := range texts {
		q := []string{quoted(t.key), quoted(t.nn), quoted(t.nb),
			quoted(t.en), quoted(t.fr)}
		row := "    [" + strings.Join(q, ", ") + "],"
		if len([]rune(row)) > 80 {
			row = "    [" + strings.Join(q, ",\n      ") + "],"
		}
		rows = append(rows, row)
	}
	list := strings.Join(rows, "\n")
	return listRe.ReplaceAllStringFunc(page, func(m string) string {
		g := listRe.FindStringSubmatch(m)
		return g[1] + list + "\n" + g[2]
	}), nil
}
