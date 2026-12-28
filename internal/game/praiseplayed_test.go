package game

import (
	"path/filepath"
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/sound"
)

// overlapAllowed is how much of a recording's end the next may lie over:
// the silence after its comma (voice.commaOverlap), and a frame.
const overlapAllowed = 0.3 + 2*frame

// praisePlayedOut answers right again and again, at every length of a run
// from 1 to 12, and follows the praise into the sound itself: the recording
// begins, nothing stops it, and what comes after waits till it is said. A
// player asked where «Sånnja» had gone (2026-12-28), and a line may well be
// chosen and never heard.
func (c *checker) praisePlayedOut() {
	defer func(old func(*sound.Clip)) { sound.Heard = old }(sound.Heard)
	defer func(old func(*sound.Clip)) {
		sound.Silenced = old
	}(sound.Silenced)
	for _, l := range []*localization.Language{localization.Nynorsk,
		localization.Bokmal} {
		c.spel("praise played out, "+l.Name, 12, 11)
		g := c.g
		old := g.Tongue
		g.Tongue = l
		heard := map[string]bool{}
		for i := range 240 {
			if name := c.onePraise(i % 12); name != "" {
				heard[name] = true
			}
		}
		g.Tongue = old
		for _, want := range []string{"komma-saann-ja",
			"komma-saann-ja-5", "komma-tre-paa-rad"} {
			if !heard[want] && !heard["bm-"+want] {
				c.wrongf("%s was never heard", want)
			}
		}
	}
}

// onePraise answers a question right, with so many right in a row before
// it, and gives the name of the recording he praises it with, if any.
func (c *checker) onePraise(streak int) (praise string) {
	g := c.g
	g.streak = streak
	g.q.blitz.Pips = 0 // no level won now
	// no new grade, nor «Endeleg!»
	g.mastery = map[string]*drill.Mastery{}
	g.newQuestion()
	g.q.unlockAt = 0
	c.tr.now = g.q.heardAt + 2
	g.frameAt = c.tr.now
	g.Timeline.Clear()
	var playing string
	var end float64
	sound.Heard = func(clip *sound.Clip) {
		if !strings.Contains(clip.Path, "stemme") {
			return
		}
		if c.tr.now < end-overlapAllowed {
			c.wrongf("%s begins %.2f s before %s is said",
				filepath.Base(clip.Path), end-c.tr.now, playing)
		}
		playing = strings.TrimSuffix(filepath.Base(clip.Path), ".mp3")
		end = c.tr.now + clip.Length
		if praise == "" && strings.Contains(playing, "komma-") {
			praise = playing
		}
	}
	sound.Silenced = func(clip *sound.Clip) {
		if strings.Contains(clip.Path, "stemme") && c.tr.now < end {
			c.wrongf("%s is stopped %.2f s before it is said",
				filepath.Base(clip.Path), end-c.tr.now)
		}
	}
	g.answer(g.q.Choice)
	// till the next question is asked, by itself or by Neste, which the
	// player presses when he is done
	for asked, from := g.asked, c.tr.now; g.asked == asked; {
		c.tr.now += frame
		c.levelFrame()
		if c.tr.now > from+4 && c.tr.now > end {
			g.skipOn()
		}
		if c.tr.now > from+60 {
			c.wrongf("no next question")
			return praise
		}
	}
	return praise
}
