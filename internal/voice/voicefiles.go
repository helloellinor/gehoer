package voice

import (
	"fmt"
	"gehoer/internal/files"
	"slices"
	"strings"

	"gehoer/internal/localization"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The voice's recordings: where each line's file lies, in each
// language, and how long it lasts.

// voiceSlug names the file of a line.
func voiceSlug(text string) string {
	r := strings.NewReplacer("æ", "ae", "ø", "o", "å", "aa",
		"Æ", "ae", "Ø", "o", "Å", "aa",
		"à", "a", "ç", "c", "é", "e", "è", "e", "É", "e", "ê", "e",
		"î", "i", "ô", "o", "œ", "oe",
		"#", " sharp") // English c#: not the file of c
	s := strings.ToLower(r.Replace(text))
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

// serves reports whether the recording named n may be played in l: English
// and French have only their own, bokmål its own (bm-) and nynorsk's.
func serves(n string, l *localization.Language) bool {
	if own := ownFiles(l); own != "" {
		return strings.HasPrefix(n, own)
	}
	return !strings.HasPrefix(n, "en-") && !strings.HasPrefix(n, "fr-") &&
		(l == localization.Bokmal || !strings.HasPrefix(n, "bm-"))
}

// Unpack hands every recording of the language now chosen to the
// thread that unpacks them ahead (sound.UnpackAhead).
func Unpack(l *localization.Language) {
	var paths []string
	for _, n := range ahead(files.Names(
		strings.TrimSuffix(voiceDir, "/")), l) {
		paths = append(paths, voiceDir+n)
	}
	sound.UnpackAhead(paths, false)
}

// ahead is those of the recordings named that l may come to play. Bokmål
// never plays nynorsk's where it has its own: they are left packed, for
// unpacked the voice is the most of what the game keeps in memory.
func ahead(names []string, l *localization.Language) (out []string) {
	for _, n := range names {
		if serves(n, l) && !(l == localization.Bokmal &&
			slices.Contains(names, "bm-"+n)) {
			out = append(out, n)
		}
	}
	return out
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

// Sound is the recording of way i of a line in the language l, or nil.
// Only the way to be said is loaded, not every way there is.
func (v *Voice) Sound(l *localization.Language, key string,
	i int) *sound.Clip {
	p := voicePath(l, key, i)
	if p == "" {
		return nil
	}
	s, ok := v.sounds[p]
	if !ok {
		if v.sounds == nil {
			v.sounds = map[string]*sound.Clip{}
		}
		s = sound.LoadClip(p)
		rl.TraceLog(rl.LogInfo, "%s", fmt.Sprintf("GEHOER: voice %s", p))
		v.sounds[p] = s
	}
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
