package game

import (
	"fmt"
	"gehoer/internal/files"
	"gehoer/internal/look"
	"math/rand"
	"sort"
	"strings"
	"unicode"

	"gehoer/internal/localization"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The voice: a deep man's voice reads out the big moments of the game. The
// lines are made beforehand (packaging/stemme.py) as one mp3 per line in
// assets/stemme, named after the text; a line with no file is left unsaid.
// The game waits for the voice before it plays the next question, so the
// ear is free when the tones come.

const voiceDir = "assets/stemme/"

// voiceSlug names the file of a line.
func voiceSlug(text string) string {
	r := strings.NewReplacer("æ", "ae", "ø", "o", "å", "aa",
		"Æ", "ae", "Ø", "o", "Å", "aa",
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

// line is one thing to say, and what happens on the screen and in the hand
// the moment it is said, so word, sparks and buzz come together.
type line struct {
	sound   *sound.Clip // nil: nothing to hear (no recording, or the voice is off)
	onStart func()
	gap     float64 // a breath of silence before it
	at      float64 // not before this time (0: as soon as its turn comes)
	show    string  // what flashes on the stave as it is said: the very words
	style   sayStyle
	sent    bool    // a timed line's sound handed over already (sound.Ahead)
	hold    float64 // a part of a longer line shown on its own: how long it stays
	part    bool    // a later part of a line being said (flashSaid)
}

// flashSaid flashes what is said, for as long as it takes to say. A line
// too long to stand in the flash spot at a good size is shown in parts,
// clause by clause, each as its words are said, in place of the one before:
// never one long line shrunk small.
func (g *Game) flashSaid(text string, st sayStyle, now, length float64) {
	parts := []string{text}
	if !g.flashFits(text, st.size) {
		parts = clauses(text)
	}
	total := 0
	for _, p := range parts {
		total += len([]rune(p))
	}
	done := 0
	for i, p := range parts {
		n := len([]rune(p))
		share := length * float64(n) / float64(total)
		at := now + length*float64(done)/float64(total)
		done += n
		if i == 0 {
			g.flashWords(p, st, now)
			g.holdFlash(share)
			continue
		}
		// the next part comes as its words are said
		g.voice.later = append(g.voice.later, line{at: at, show: p, style: st, hold: share, part: true})
	}
}

// clauses splits a line after each comma and each sentence's end; a word
// or two on their own («Å,») go with what follows.
func clauses(text string) []string {
	var out []string
	start := 0
	r := []rune(text)
	for i := 0; i < len(r)-1; i++ {
		if strings.ContainsRune(",.!?", r[i]) && r[i+1] == ' ' && i+1-start >= 8 {
			out = append(out, string(r[start:i+1]))
			start = i + 2
		}
	}
	return append(out, string(r[start:]))
}

// sayStyle is how a line's words flash: colour, size, and how far below
// the middle of the stave (negative: above).
type sayStyle struct {
	color      rl.Color
	size, down float32
	gap, at    float64
	onKey      bool // the words are written on a piano key, not flashed on the staff
	onTitle    bool // the words flash in the header's title, not on the staff
	mute       bool // shown, not said
	comma      bool // ends on a comma: what comes next starts in its pause
	noText     bool // said, not shown
	level      int  // how strong the flash is: 0 plain, up to 4 jackpot
}

type voice struct {
	sounds  map[string]*sound.Clip // by path, once loaded
	queue   []line
	timed   []line // lines tied to a moment (the names during a comparison): not queued behind the others
	later   []line // parts of a long line still to flash (flashSaid), joined to timed next frame
	playing *sound.Clip
	until   float64 // when the line now playing ends
}

// say queues a line, in the language shown; onStart, if given, runs the
// moment the voice begins it.
func (g *Game) say(text string, onStart ...func()) {
	g.speak(text, sayStyle{color: look.Ink, size: 36, down: 60}, onStart...)
}

// speak queues a line, said one of its ways at random, and the words of
// that very way flash on the stave as he says them: what is written is
// always what is said. onStart, if given, runs at the same moment. With
// the voice off, or no recording yet, the words still flash in their turn.
func (g *core) speak(text string, st sayStyle, onStart ...func()) {
	v := &g.voice
	key := g.tr(text)
	ways := spokenOf(text)
	i := rand.Intn(len(ways))
	l := line{gap: st.gap, at: st.at, style: st,
		show: g.tr(shownAs(ways[i]))}
	if st.noText {
		l.show = ""
	}
	if !g.progress.VoiceOff && !st.mute {
		// the way chosen, if it is recorded; else another that is
		if voicePath(g.tongue, key, i) == "" {
			var have []int
			for j := range ways {
				if voicePath(g.tongue, key, j) != "" {
					have = append(have, j)
				}
			}
			if len(have) > 0 {
				i = have[rand.Intn(len(have))]
				l.show = g.tr(shownAs(ways[i]))
			}
		}
		l.sound = g.voiceSound(key, i)
	}
	if len(onStart) > 0 {
		l.onStart = onStart[0]
	}
	if st.at > 0 {
		// tied to a moment: said exactly then, whatever else is being said
		v.timed = append(v.timed, l)
		return
	}
	v.queue = append(v.queue, l)
}

// cancelTimed drops the lines tied to moments not yet come: a new
// comparison sets its own. The parts of a long line being said now are
// kept (flashSaid): its words are on their way, and «litt til?» is
// still to be shown when the next question comes.
func (g *core) cancelTimed() {
	var keep []line
	for _, l := range append(g.voice.timed, g.voice.later...) {
		if l.part {
			keep = append(keep, l)
			continue
		}
		if l.sent {
			l.sound.Stop() // handed over ahead: it would still sound
		}
	}
	g.voice.timed, g.voice.later = nil, keep
}

// unpackVoice hands every recording of the language now chosen to the
// thread that unpacks them ahead (sound.UnpackAhead): English has its
// own (en-), bokmål its own (bm-) and nynorsk's for the rest.
func unpackVoice(l *localization.Language) {
	var paths []string
	for _, n := range files.Names(strings.TrimSuffix(voiceDir, "/")) {
		en := strings.HasPrefix(n, "en-")
		bm := strings.HasPrefix(n, "bm-")
		if en == (l == localization.English) &&
			(!bm || l == localization.Bokmal) {
			paths = append(paths, voiceDir+n)
		}
	}
	sound.UnpackAhead(paths, false)
}

// voicePath is the recording of way i of a line, bokmål's own where it
// says it otherwise; "" when there is none.
func voicePath(l *localization.Language, key string, i int) string {
	slug := variantSlug(key, i)
	if l == localization.English {
		// English has only its own: never a Norwegian line in its place
		if p := voiceDir + "en-" + slug + ".mp3"; sound.Has(p) {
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

// voiceSound is the recording of way i of a line, or nil. Only the way
// to be said is loaded, not every way there is.
func (g *core) voiceSound(key string, i int) *sound.Clip {
	p := voicePath(g.tongue, key, i)
	if p == "" {
		return nil
	}
	v := &g.voice
	s, ok := v.sounds[p]
	if !ok {
		if v.sounds == nil {
			v.sounds = map[string]*sound.Clip{}
		}
		s = sound.LoadClip(p)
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

// shownAs is how a spoken line is written, where the two differ: «Sånnja!»
// is said in one breath and written as it is meant.
func shownAs(spoken string) string {
	if before, _, ok := strings.Cut(spoken, " <| "); ok {
		spoken = before // the praise with its comma: only that is said
		if spoken == "Sånnja," {
			return "Sånn, ja,"
		}
		return spoken
	}
	switch spoken {
	case "Sånnja!":
		return "Sånn, ja!"
	case "Ikkjesant?":
		return "Ikkje sant?"
	}
	return spoken
}

// updateVoice starts the next line when the last one is done.
func (g *Game) updateVoice(now float64) {
	v := &g.voice
	v.timed, v.later = append(v.timed, v.later...), nil
	// the lines tied to a moment, each at its moment
	keep := v.timed[:0]
	for _, l := range v.timed {
		if l.sound != nil && !l.sent && now >= l.at-sound.Ahead {
			// the word starts on the sound's clock at its moment, so it
			// falls on its tone, also handed over ahead
			l.sound.PlayIn(l.at - now)
			l.sent = true
		}
		if l.at > now {
			keep = append(keep, l)
			continue
		}
		if l.show != "" && !l.style.onKey && !l.style.onTitle {
			g.flashSaid(l.show, l.style, now, voiceLength(l.sound)+l.hold)
		}
		if l.onStart != nil {
			l.onStart()
		}
		if l.sound != nil && !l.sent {
			l.sound.Play()
		}
	}
	v.timed = keep
	if now < v.until || len(v.queue) == 0 {
		return
	}
	l := v.queue[0]
	if l.at > now {
		return // its moment has not come
	}
	if l.gap > 0 {
		// a breath first: the line waits its turn again after it
		v.queue[0].gap = 0
		v.until = now + l.gap
		return
	}
	v.queue = v.queue[1:]
	if l.show != "" && !l.style.onKey && !l.style.onTitle {
		g.flashSaid(l.show, l.style, now, voiceLength(l.sound))
	}
	if l.onStart != nil {
		l.onStart()
	}
	if l.sound == nil {
		return
	}
	v.playing = l.sound
	v.playing.Play()
	v.until = now + voiceLength(l.sound) + 0.08
	if l.style.comma {
		// the next line's own breath before its first word falls into the
		// comma's pause, so the two are one sentence, not two
		v.until -= 0.3
	}
}

// voiceAhead is how long the voice has yet to speak: what is playing and
// what is waiting.
func (g *core) voiceAhead() float64 {
	v := &g.voice
	t := max(0, v.until-look.Seconds())
	for _, l := range v.queue {
		t += l.gap // the breath before it
		if l.sound != nil {
			t += voiceLength(l.sound) + 0.08
		}
	}
	return t
}

// voiceBusy reports whether the voice is speaking or has more to say.
func (g *core) voiceBusy(now float64) bool {
	return now < g.voice.until || len(g.voice.queue) > 0
}

// hush stops the voice, when leaving the game.
func (g *core) hush() {
	if g.voice.until > look.Seconds() && g.voice.playing != nil {
		g.voice.playing.Stop()
	}
	g.voice.queue, g.voice.timed, g.voice.later, g.voice.until = nil, nil, nil, 0
}

// cheers are what the voice says for a short word on the screen: the
// screen stays short, the voice eggs you on, low and teasing.
var cheers = map[string][]string{
	"Bra!":                 {"Bra!", "Fint!", "Flott!", "Godt høyrt!"},
	"Feil!":                {"Feil!"},
	"Kjapp deg!":           {"Kjapp deg!"},
	"Ikkje sant?":          {"Ikkjesant?"}, // one breath; written as it is meant
	"Høyr skilnaden":       {"Høyr skilnaden."},
	"Kombo broten":         {"Oj! Kombo broten!", "Oi! Der rauk komboen."},
	"Sånn, ja!":            {"Sånnja!", "Der satt den!", "Akkurat!"}, // one breath, more push
	"Strålande!":           {"Strålande. Ikkje stopp no.", "Strålande! Du høyrer alt.", "Strålande. Fem på rad!"},
	"Fantastisk!":          {"Fantastisk. Meir!", "Fantastisk! Sju på rad.", "Fantastisk. Du er i flyt."},
	"Utruleg!":             {"Utruleg. Du er rå.", "Utruleg! Kven er du?", "Utruleg. Ikkje stopp no."},
	"Ny rekord!":           {"Ny rekord. Å, du er god. Klarar du meir?", "Ny rekord! Kor høgt kan du gå?", "Ny rekord. Sjå på deg."},
	"Stjerne!":             {"Stjerne!"}, // one short word: won by reading as often as by ear, and by those doing well already
	"Ein gong til?":        {"Ein gong til? Kom igjen. Eg veit du vil.", "Ein runde til?", "Prøv igjen. Du er nær."},
	"Godt forsøk!":         {"Godt forsøk. Men du kan betre enn det.", "Nesten. Ein gong til.", "Godt forsøk. Neste blir betre."},
	"Leksjonen er greidd.": {"Leksjonen er greidd. Godt jobba, du.", "Greidd! Vidare til neste."},
	"Gull!":                {"Gull! Dobbel poeng.", "Gull! Dobbelt opp."},
	"Fint!":                {"Fint!"}, // only before rein kvint: «Fint, rein kvint.»
	"Du er elektrisk!":     {"Du er elektrisk!"},
	"Trippel!":             {"Trippel!", "Tredobbelt!"},
	"Jackpot!":             {"Jackpot!"},
	"Flott!":               {"Flott!"},
	"Knallbra!":            {"Knallbra!"},
	"Rått!":                {"Rått!"},
	"Ny medalje!":          {"Ny medalje!", "Medalje!"},
	"Rekordjakt":           {"Rekorden er rett framfor deg.", "Rekorden er nær. Ikkje gje deg no."},
	"Ny dag":               {"Ny dag på rad, ikkje bryt rekkja no.", "Ein dag til på rad, godt."},
	"Dagens mål!":          {"Dagens mål er nådd, men du stoppar vel ikkje no?", "Dagens mål er nådd, litt til?"},
	// after «Nivå N», a breath, then one of these
	"Nivå-ord": {"No blir det spanande.", "Du er på veg.", "Høyr godt etter no.", "Dette klarar du."},
}

// spokenOf is what the voice says for a line.
func spokenOf(key string) []string {
	if v, ok := cheers[key]; ok {
		return v
	}
	if strings.HasPrefix(key, "Nivå ") {
		return []string{key + "!"} // the rest after a breath (see blitzRight)
	}
	if w, ok := strings.CutPrefix(key, "komma "); ok {
		// the praise with a comma, said as the start of one sentence with
		// the name: «Bra, rein kvint.», of which only «Bra,» and its little
		// pause are kept (packaging/stemme.py, « <| »); the name follows
		var out []string
		seen := map[string]bool{}
		for _, way := range spokenOf(w) {
			lead := way
			if i := strings.IndexAny(way, ".!?,"); i > 0 {
				lead = way[:i]
			}
			if !seen[lead] {
				seen[lead] = true
				out = append(out, lead+", <| rein kvint.")
			}
		}
		return out
	}
	if name, ok := strings.CutPrefix(key, "rim "); ok {
		// the rhyme said as the start of one sentence with the name:
		// «Ny pers, stor ters.», of which only «Ny pers,» is kept
		return []string{rhymes[name] + ", <| " + name + "."}
	}
	if w, ok := strings.CutPrefix(key, "fall2 "); ok {
		// falling, settled: said last in a sentence, and cut out of it
		// (packaging/stemme.py); said alone a word rises, as a question
		return []string{"Det var ein | " + w + "."}
	}
	if name, ok := strings.CutPrefix(key, "Nytt: "); ok {
		return []string{"Nytt intervall. " + capital(name) + ". Lytt godt."}
	}
	for r := range rankNames {
		if key == rankName(r)+"!" {
			return []string{"Gratulerer. No er du " + rankName(r) + ". Det kler deg."}
		}
	}
	return []string{capital(key) + "."} // the name of what was heard
}

// variantSlug names the file of variant i of a line: the first has the
// line's own name, the others a number after it.
func variantSlug(key string, i int) string {
	if i == 0 {
		return voiceSlug(key)
	}
	return fmt.Sprintf("%s-%d", voiceSlug(key), i+1)
}

// capital starts a sentence with a capital letter, for the voice's tune.
func capital(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// voiceTexts are all the lines the voice can say, in nynorsk.
func voiceTexts(l *localization.Language) []string {
	lines := []string{"Feil!", "Kjapp deg!", "Ikkje sant?", "Høyr skilnaden", "Nivå-ord", "Bra!", "Sånn, ja!", "Kombo broten", "Strålande!", "Fantastisk!", "Utruleg!", "Ny rekord!", "Stjerne!", "Ein gong til?", "Godt forsøk!", "Leksjonen er greidd.", "Du er smart",
		"Gull!", "Endeleg!", "komma Endeleg!", "Rekordjakt", "Ny dag", "Dagens mål!",
		// the praise that comes before the name of what was heard, with a comma
		"komma Bra!", "komma Sånn, ja!", "komma Strålande!", "komma Fantastisk!", "komma Utruleg!", "komma Gull!",
		"komma Ny rekord!", "komma Rekordjakt", "komma Fint!", "komma Du er elektrisk!", "komma Trippel!", "komma Jackpot!", "Ny medalje!"}
	// the luck of a right answer, and the rhymes before the names
	lines = append(lines, "komma Flott!", "komma Knallbra!", "komma Rått!")
	for n := 2; n <= 6; n++ { // a grade lifted (collection.go gradeUp)
		l := fmt.Sprintf("No fekk du ein %d-ar!", n)
		lines = append(lines, l, "komma "+l)
	}
	for name := range rhymes {
		lines = append(lines, "rim "+name)
	}
	for n := 2; n <= 30; n++ {
		lines = append(lines, fmt.Sprintf("komma Nivå %d", n)) // «Nivå 3,» and then its words
	}
	for _, s := range blitzLadder {
		for _, i := range s {
			lines = append(lines, "Nytt: "+shapes[kindInterval][i].name)
		}
	}
	for k := range shapes {
		for _, s := range shapes[k] {
			lines = append(lines, s.name)
		}
	}
	// the words of the interval names, one by one, in both languages: said a
	// word to a tone as an interval is played (see nameAsPlayed); in
	// English only English
	both := []*localization.Language{localization.Nynorsk,
		localization.Bokmal}
	if l == localization.English {
		both = []*localization.Language{localization.English}
	}
	for _, in := range both {
		for _, s := range shapes[kindInterval] {
			words := strings.Fields(in.Tr(s.name))
			lines = append(lines, words...)
			for j, w := range words {
				if f := fallWord(w, j, len(words)); f != w {
					lines = append(lines, f)
				}
			}
		}
	}
	// the names of the tones, for the bonus round
	var tones []string
	for _, usual := range l.AllNoteNames() {
		tones = append(tones, usual)
	}
	sort.Strings(tones)
	for i, t := range tones {
		if i == 0 || t != tones[i-1] {
			lines = append(lines, t)
		}
	}
	for r := range rankNames {
		lines = append(lines, rankName(r)+"!")
	}
	return lines
}

// VoiceLines gives every line in both languages, for making the files.
func VoiceLines() []string {
	seen := map[string]bool{}
	var out []string
	bokmal, english := localization.Bokmal, localization.English
	for _, t := range voiceTexts(localization.Nynorsk) {
		for i, v := range spokenOf(t) {
			nn := variantSlug(localization.Nynorsk.Tr(t), i)
			if !seen[nn] {
				seen[nn] = true
				out = append(out, nn+"\t"+pronounced(v))
			}
			// bokmål says it otherwise: its own file
			if bm := bokmal.Tr(v); bm != v {
				slug := "bm-" + variantSlug(bokmal.Tr(t), i)
				if !seen[slug] {
					seen[slug] = true
					out = append(out,
						slug+"\t"+pronounced(bm))
				}
			}
		}
	}
	// English: every line its own file, en-, with the English note
	// names and interval words
	for _, t := range voiceTexts(english) {
		if strings.HasPrefix(t, "rim ") {
			continue // the rhymes rhyme only in Norwegian
		}
		for i, v := range spokenOf(t) {
			slug := "en-" + variantSlug(english.Tr(t), i)
			if !seen[slug] {
				seen[slug] = true
				said := saidInEnglish(english.Tr(v))
				out = append(out, slug+"\t"+said)
			}
		}
	}
	return out
}

// saidInEnglish spells the note names out for the speech engine:
// «C#.» is «C sharp.», «Bb.» is «B flat.».
func saidInEnglish(line string) string {
	line = strings.NewReplacer("Min7", "Minor seven",
		"Maj7", "Major seven").Replace(line)
	core := strings.TrimRight(line, ".!?")
	end := line[len(core):]
	if len(core) == 2 && strings.ContainsRune("ABCDEFG", rune(core[0])) {
		switch core[1] {
		case '#':
			return core[:1] + " sharp" + end
		case 'b':
			return core[:1] + " flat" + end
		}
	}
	return line
}

// pronounced is a line as the speech engine is to be given it, spelt so it
// comes out as said: «ters» is «tærs», «ein» is «éin»; and «sekst» in a short line the
// service will not say, but «seksst» it will, and it sounds the same.
func pronounced(line string) string {
	if w, ok := strings.CutPrefix(line, "Sekst"); ok && len(w) <= 1 {
		return "Seksst" + w // the word alone: «Sekst.», «Sekst!»
	}
	words := strings.Fields(line)
	for i, w := range words {
		core := strings.TrimRight(w, ".,!?")
		switch {
		case strings.EqualFold(core, "ein"):
			// the bokmål voice says «ein» as «en»; with the accent it says «ein»
			words[i] = map[string]string{"e": "é", "E": "É"}[core[:1]] + core[1:] + w[len(core):]
		case strings.EqualFold(core, "ters"):
			words[i] = core[:1] + "ærs" + w[len(core):]
		case strings.EqualFold(core, "sekst") && len(words) <= 5:
			words[i] = core[:len(core)-1] + "st" + w[len(core):] // «seksst»: the service will say it
		}
	}
	return strings.Join(words, " ")
}

// IntervalWords are the words the interval names are made of, in both
// languages, lower case, as written and as spelt for the speech engine:
// for the pronunciation tool (cmd/pronounce), to find the lines that name
// intervals.
func IntervalWords() map[string]bool {
	out := map[string]bool{}
	for _, in := range []*localization.Language{localization.Nynorsk,
		localization.Bokmal} {
		for _, s := range shapes[kindInterval] {
			for _, w := range strings.Fields(in.Tr(s.name)) {
				out[strings.ToLower(w)] = true
				for _, p := range strings.Fields(pronounced(capital(w) + ".")) {
					out[strings.ToLower(strings.TrimRight(p, ".,!?"))] = true
				}
			}
		}
	}
	return out
}

// BuildShapes makes the interval names known without opening a window.
func BuildShapes(loc *localization.Localization) { buildShapes(loc) }
