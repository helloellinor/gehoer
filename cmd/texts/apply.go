package main

import (
	"fmt"
	"os"
	"strings"

	"gehoer/internal/localization"
)

// The web pages that take their texts from the file. Each has a list
// «const texts = [ … ];» in its script, which apply writes.
var pages = []string{"web/index.html", "web/teacher.html"}

// group tells which set of texts a section of the file belongs to:
// one for each web page, and one for all the game's files together. A
// text no longer in use keeps its place under «unused (…)».
func group(section string) string {
	s := strings.TrimSuffix(strings.TrimPrefix(section, "unused ("), ")")
	if strings.HasPrefix(s, "web/") {
		return s
	}
	return "game"
}

// apply brings localization.txt and the code together. Every text the
// code has is given what the file says of it; a text the file lacks is
// added to it, as the game shows it now. Then the file is written anew,
// and from it the game's catalog and the pages' lists.
//
//	go run ./cmd/texts -apply
func apply() error {
	file, err := readLocalization(localizationFile)
	if err != nil {
		return err
	}
	type place struct{ group, key string }
	known := map[place]entry{}
	for _, e := range file {
		known[place{group(e.section), e.key}] = e
	}
	used := map[place]bool{}
	var out, added []entry
	// take gives the text at a place: the file's, or else a fresh one
	take := func(fresh entry) entry {
		p := place{group(fresh.section), fresh.key}
		e, ok := known[p]
		if !ok {
			e = fresh
			added = append(added, e)
		}
		e.section = fresh.section
		used[p] = true
		out = append(out, e)
		return e
	}

	// the game
	all := gameTexts()
	src := make([]string, len(all))
	for i, t := range all {
		src[i] = t.s
	}
	nb, en := localization.Translations(src)
	var catalog []entry
	for i, t := range all {
		e := take(entry{t.file, t.s, t.s, nb[i], en[i], ""})
		catalog = append(catalog, e)
	}

	// the web pages
	lists := map[string][]entry{}
	for _, name := range pages {
		b, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		// a new text of a page is its nynorsk in all, till the file
		// says otherwise; in French it has none
		for _, key := range pageKeys(string(b)) {
			fresh := entry{name, key, key, key, key, ""}
			lists[name] = append(lists[name], take(fresh))
		}
	}

	// what the file has that the code no longer does, kept at its end
	// till -prune takes it out
	unused := 0
	for _, e := range file {
		if !used[place{group(e.section), e.key}] {
			leftover = append(leftover, e.key)
			if pruning {
				continue
			}
			if !strings.HasPrefix(e.section, "unused (") {
				e.section = "unused (" + e.section + ")"
			}
			out = append(out, e)
			unused++
		}
	}

	for _, e := range out {
		if e.fr == "" && !strings.HasPrefix(e.section, "unused (") {
			untold = append(untold, e.key)
		}
	}

	if err := writeLocalization(localizationFile, out); err != nil {
		return err
	}
	if err := writeCatalog(catalog); err != nil {
		return err
	}
	for _, name := range pages {
		b, _ := os.ReadFile(name)
		page, err := setList(string(b), lists[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := save(name, []byte(page)); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "%d texts; %d new, %d no longer used\n",
		len(out)-unused, len(added), unused)
	for _, e := range added {
		fmt.Fprintf(os.Stderr, "  new in %s: %s\n",
			e.section, write(e.key))
	}
	return nil
}
