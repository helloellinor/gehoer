package voice

import (
	"fmt"
	"strings"

	"gehoer/internal/localization"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The voice's recordings: where each line's file lies, in each
// language, and how long it lasts.

// slugLetters are the letters no file's name has, and what stands for them.
var slugLetters = strings.NewReplacer("æ", "ae", "ø", "o", "å", "aa",
	"Æ", "ae", "Ø", "o", "Å", "aa",
	"à", "a", "ç", "c", "é", "e", "è", "e", "É", "e", "ê", "e",
	"î", "i", "ô", "o", "œ", "oe",
	"#", " sharp") // English c#: not the file of c

// voiceSlug names the file of a line.
func voiceSlug(text string) string {
	s := strings.ToLower(slugLetters.Replace(text))
	var b strings.Builder
	dash := false
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// ownFiles begins the name of every recording in a language that shares
// none with another; "" for the two Norwegian ones, which do.
func ownFiles(l *localization.Language) string {
	switch l {
	case localization.English:
		return "en-"
	case localization.French:
		return "fr-"
	}
	return ""
}

// voicePath is the recording of way i of a line, bokmål's own where it
// says it otherwise; "" when there is none.
func voicePath(l *localization.Language, key string, i int) string {
	slug := variantSlug(key, i)
	if own := ownFiles(l); own != "" {
		// only its own: never another language's line in its place
		if p := voiceDir + own + slug + ".mp3"; sound.Has(p) {
			return p
		}
		return ""
	}
	if l == localization.Bokmal {
		if p := voiceDir + "bm-" + slug + ".mp3"; sound.Has(p) {
			return p
		}
	}
	if p := voiceDir + slug + ".mp3"; sound.Has(p) {
		return p
	}
	return ""
}

// line and language: whose recordings are remembered.
type lineIn struct {
	l   *localization.Language
	key string
}

// pathsOf are the recordings of a line's n ways, "" for one not recorded.
// They are looked for once: a question may ask for forty lines at a time.
func (v *Voice) pathsOf(l *localization.Language, key string,
	n int) []string {
	in := lineIn{l, key}
	if p, ok := v.paths[in]; ok && len(p) == n {
		return p
	}
	p := make([]string, n)
	for i := range p {
		p[i] = voicePath(l, key, i)
	}
	if v.paths == nil {
		v.paths = map[lineIn][]string{}
	}
	v.paths[in] = p
	return p
}

// Arrived is called when more recordings have come (the browser fetches
// them as the game runs): they are looked for anew.
func (v *Voice) Arrived() { v.paths = nil }

// Sound is the recording of way i of a line in the language l, or nil.
// Only the way to be said is loaded, not every way there is.
func (v *Voice) Sound(l *localization.Language, key string,
	i int) *sound.Clip {
	p := voicePath(l, key, i)
	if p == "" {
		return nil
	}
	s := v.sounds[p]
	if s == nil {
		if s = sound.LoadClip(p); s == nil {
			return nil // gone since it was looked for: silent
		}
		if v.sounds == nil {
			v.sounds = map[string]*sound.Clip{}
		}
		rl.TraceLog(rl.LogInfo, "%s", fmt.Sprintf("GEHOER: voice %s", p))
		v.sounds[p] = s
	}
	v.used = append(without(v.used, func(q string) bool {
		return q == p
	}), p)
	return s
}

// voiceLength is how long a recording lasts; 0 for none.
func voiceLength(s *sound.Clip) float64 {
	if s == nil {
		return 0
	}
	return s.Length
}

// variantSlug names the file of variant i of a line: the first has the
// line's own name, the others a number after it.
func variantSlug(key string, i int) string {
	if i == 0 {
		return voiceSlug(key)
	}
	return fmt.Sprintf("%s-%d", voiceSlug(key), i+1)
}
