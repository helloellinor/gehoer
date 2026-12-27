package main

import saved "gehoer/internal/files"

// linesOf is the lines of a log, unpacked, and false when they are too
// many to hold. A damaged piece is a line as well.
func linesOf(content string) (map[string]bool, bool) {
	if tooLong(content) {
		return nil, false
	}
	lines := map[string]bool{}
	for line := range saved.LogLines(content) { //nolint:errcheck // as above
		lines[line] = true
	}
	return lines, true
}
