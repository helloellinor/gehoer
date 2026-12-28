package game

import (
	"maps"
	"path"
	"slices"
	"testing"

	"gehoer/internal/voice"
)

// unreadySaid are the lines said in the trace's and the rules' games that
// were not asked for beforehand (readyVoice), and how often.
var unreadySaid = map[string]int{}

// listenUnready runs f, a game played, and counts those lines.
func listenUnready(game string, f func()) {
	voice.Unready = func(p string) {
		unreadySaid[game+": "+path.Base(p)]++
	}
	defer func() { voice.Unready = nil }()
	f()
}

// Every line said was asked for while the question stood, so it was
// unpacked before it was needed.
func TestLinesAreReady(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the games need a window: " + windowSkip)
	}
	for _, l := range slices.Sorted(maps.Keys(unreadySaid)) {
		t.Errorf("%s, not ready %d times", l, unreadySaid[l])
	}
}
