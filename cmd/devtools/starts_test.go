package main

import "testing"

// Of all Chrome says, only an error counts, and not one we made by
// blocking the page's reports.
func TestLoggedError(t *testing.T) {
	entry := func(level, text, file string) string {
		return `{"method":"Log.entryAdded","params":{"entry":{` +
			`"level":"` + level + `","text":"` + text +
			`","url":"http://x/` + file + `"}}}`
	}
	for _, c := range []struct{ message, want string }{
		{entry("error", "not found", "a"), "not found http://x/a"},
		{entry("error", "not found", "favicon.ico"), ""},
		{entry("warning", "slow", "a"), ""},
		{entry("error", "net::ERR_BLOCKED_BY_CLIENT", "a"), ""},
		{`{"method":"Page.loadEventFired","params":{}}`, ""},
		{`{"id":3,"result":{}}`, ""},
		{"not JSON", ""},
	} {
		if got := loggedError([]byte(c.message)); got != c.want {
			t.Errorf("%s: %q, want %q", c.message, got, c.want)
		}
	}
}
