package voice

import (
	"slices"

	"gehoer/internal/localization"
	"gehoer/internal/sound"
)

// The lines about to be said lie ready. All others are kept packed, as
// their files are: unpacked, a language takes 50 to 105 MB, and an iPhone 8
// may close a page that uses too much (2026-12-28).

// readyAFrame is how many lines Ready prepares in a frame. All forty at
// once took 14 ms on a slow processor, just as the tones begin.
const readyAFrame = 4

// toReady is what Ready was asked for and has not come to yet.
type toReady struct {
	l     *localization.Language
	ranks []string
	texts []string
	paths []string // of those it has come to
}

// Ready has the lines that may be said next unpacked, on a thread of their
// own, the first first, and lets go of those it made ready before. It
// prepares a few now, and the rest in the frames that follow (Update).
// Which way each will be said is chosen then, so only that one is unpacked.
// A line said without it is unpacked as it is asked for, which takes
// 5–16 ms of a frame on a phone.
func (v *Voice) Ready(l *localization.Language, off bool, ranks []string,
	texts []string) {
	if off {
		texts = nil // nothing will be said
	}
	v.want = map[string]bool{}
	v.coming = &toReady{l: l, ranks: ranks, texts: texts}
	v.readySome()
}

// readySome prepares the next few of the lines Ready was asked for.
func (v *Voice) readySome() {
	c := v.coming
	if c == nil {
		return
	}
	n := min(readyAFrame, len(c.texts))
	for _, text := range c.texts[:n] {
		v.readyLine(c, text)
	}
	if c.texts = c.texts[n:]; len(c.texts) > 0 {
		return
	}
	// all are chosen: what was made ready before, and is not among them,
	// goes; and so does what has been said meanwhile
	v.coming = nil
	sound.Keep(without(c.paths, func(p string) bool {
		return v.sounds[p] != nil
	}))
}

// readyLine chooses how one line will be said, and has it unpacked.
func (v *Voice) readyLine(c *toReady, text string) {
	if v.next == nil {
		v.next = map[string]int{}
	}
	key, ways := c.l.Tr(text), SpokenOf(text, c.ranks)
	have := v.haveOf(c.l, key, len(ways), false)
	i, ok := v.next[text]
	if !ok || !slices.Contains(have, i) || ShownAs(ways[i]) == v.last {
		i = v.choose(text, ways, have)
		v.next[text] = i
	}
	p := v.pathsOf(c.l, key, len(ways))[i]
	if p == "" || v.want[p] {
		return
	}
	v.want[p] = true
	c.paths = append(c.paths, p)
	if v.sounds[p] == nil {
		sound.KeepAlso(p)
	}
}

// asked reports whether Ready was asked for the line text, said as the
// recording p, or p lies loaded since it was last said.
func (v *Voice) asked(text, p string) bool {
	return v.want[p] || v.sounds[p] != nil ||
		v.coming != nil && slices.Contains(v.coming.texts, text)
}

// Unready is told of a line said that Ready was not asked for: a test's
// ear. nil in the game.
var Unready func(path string)

// haveOf are the ways to choose among for a line with n: those recorded,
// for the others would only be shown; with the voice off, or none
// recorded, all.
func (v *Voice) haveOf(l *localization.Language, key string, n int,
	off bool) []int {
	var have []int
	if !off {
		for i, p := range v.pathsOf(l, key, n) {
			if p != "" {
				have = append(have, i)
			}
		}
	}
	if len(have) == 0 {
		for i := range n {
			have = append(have, i)
		}
	}
	return have
}

// keepSaid is how many lines said are kept as they sound, for one said
// again soon. A second of one takes 0.4 MB: raylib keeps a sound as the
// device plays it.
const keepSaid = 12

// letGo unloads the line asked for longest ago, when there are more than
// keepSaid. One a frame is enough. Until 2026-12-28 every line said was
// kept till the game was closed.
func (v *Voice) letGo() {
	if len(v.sounds) <= keepSaid {
		return
	}
	for i, p := range v.used {
		s := v.sounds[p]
		if v.holds(s) || !s.Unload() {
			continue
		}
		delete(v.sounds, p)
		v.used = slices.Delete(v.used, i, i+1)
		if v.want[p] {
			sound.KeepAlso(p) // it may be said again: packed out anew
		}
		return
	}
}

// holds reports whether s is still to be said, or may be sounding.
func (v *Voice) holds(s *sound.Clip) bool {
	if s == v.playing || s == v.saidTimed {
		return true
	}
	has := func(l line) bool { return l.sound == s }
	return slices.ContainsFunc(v.queue, has) ||
		slices.ContainsFunc(v.Timed, has) ||
		slices.ContainsFunc(v.later, has)
}
