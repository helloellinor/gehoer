package main

import "strings"

// linesOf is the lines of a log, and false when they are too many to
// hold. An empty line is none. (On main it also unpacks packed logs,
// which this server says it does not read.)
func linesOf(content string) (map[string]bool, bool) {
	if strings.Count(content, "\n") > 400_000 {
		return nil, false
	}
	lines := map[string]bool{}
	for line := range strings.SplitSeq(content, "\n") {
		if line != "" {
			lines[line] = true
		}
	}
	return lines, true
}
