package voice

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"unicode"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// What the voice says: its lines, the cheers it picks among, and the
// lists that the recordings are made from (cmd/voicelines).

// ShownAs is how a spoken line is written, where the two differ:
// «Sånnja!» is said in one breath and written as it is meant.
func ShownAs(spoken string) string {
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

// cheers are what the voice says for a short word on the screen: the
// screen stays short, the voice eggs you on, low and teasing.
var cheers = map[string][]string{
	"Bra!":       {"Bra!", "Fint!", "Flott!", "Godt høyrt!"},
	"Feil!":      {"Feil!"},
	"Kjapp deg!": {"Kjapp deg!"},
	// one breath; written as it is meant
	"Ikkje sant?":    {"Ikkjesant?"},
	"Høyr skilnaden": {"Høyr skilnaden."},
	"Kombo broten":   {"Oj! Kombo broten!", "Oi! Der rauk komboen."},
	// one breath, more push
	"Sånn, ja!": {"Sånnja!", "Der satt den!", "Akkurat!"},
	"Strålande!": {"Strålande. Ikkje stopp no.",
		"Strålande! Du høyrer alt.", "Strålande. Fem på rad!"},
	"Fantastisk!": {"Fantastisk. Meir!", "Fantastisk! Sju på rad.",
		"Fantastisk. Du er i flyt."},
	"Utruleg!": {"Utruleg. Du er rå.", "Utruleg! Kven er du?",
		"Utruleg. Ikkje stopp no."},
	"Ny rekord!": {"Ny rekord. Å, du er god. Klarar du meir?",
		"Ny rekord! Kor høgt kan du gå?", "Ny rekord. Sjå på deg."},
	// one short word: won by reading as often as by ear, and by those
	// doing well already
	"Stjerne!": {"Stjerne!"},
	"Ein gong til?": {"Ein gong til? Kom igjen. Eg veit du vil.",
		"Ein runde til?", "Prøv igjen. Du er nær."},
	"Godt forsøk!": {"Godt forsøk. Men du kan betre enn det.",
		"Nesten. Ein gong til.", "Godt forsøk. Neste blir betre."},
	"Leksjonen er greidd.": {"Leksjonen er greidd. Godt jobba, du.",
		"Greidd! Vidare til neste."},
	"Gull!":            {"Gull! Dobbel poeng.", "Gull! Dobbelt opp."},
	"Du er elektrisk!": {"Du er elektrisk!"},
	// «Tredobbelt!» is recorded too (komma-trippel-2), and not used:
	// the user chose «Trippel!»
	"Trippel!":    {"Trippel!"},
	"Jackpot!":    {"Jackpot!"},
	"Flott!":      {"Flott!"},
	"Knallbra!":   {"Knallbra!"},
	"Rått!":       {"Rått!"},
	"Ny medalje!": {"Ny medalje!", "Medalje!"},
	"Rekordjakt": {"Rekorden er rett framfor deg.",
		"Rekorden er nær. Ikkje gje deg no."},
	"Ny dag": {"Ny dag på rad, ikkje bryt rekkja no.",
		"Ein dag til på rad, godt."},
	"Dagens mål!": {"Dagens mål er nådd, men du stoppar vel ikkje no?",
		"Dagens mål er nådd, litt til?"},
	// a broken streak: how to mend it, and that it is mended
	"40 rette i dag bøter rekkja.": {"40 rette i dag bøter rekkja."},
	"60 rette i dag bøter rekkja.": {"60 rette i dag bøter rekkja."},
	"80 rette i dag bøter rekkja.": {"80 rette i dag bøter rekkja."},
	"Rekkja er bøtt!":              {"Rekkja er bøtt!"},
	"Læraren har bøtt rekkja di!":  {"Læraren har bøtt rekkja di!"},
	// after «Nivå N», a breath, then one of these
	"Nivå-ord": {"No blir det spanande.", "Du er på veg.",
		"Høyr godt etter no.", "Dette klarar du."},
}

// Rhymes are said before an interval's name, rhyming with it: «Fint,
// rein kvint.» Only in nynorsk and bokmål.
var Rhymes = map[string]string{
	"rein kvart":  "Du er smart",
	"tritonus":    "Bonus",
	"vesle sekst": "Dine evner veks",
	"stor sekst":  "Perfekt",
	"rein kvint":  "Fint",
	"stor septim": "Sublim",
}

// CatchUpText is what is said when one comes back after missed days:
// how many right answers today repair the streak (drill.RepairGoal).
// Written out whole for each number of days, so each has its own
// translation (localization.txt); TestCatchUpTexts (internal/game)
// keeps them true to dailyGoal.
func CatchUpText(missed int) string {
	switch missed {
	case 1:
		return "40 rette i dag bøter rekkja."
	case 2:
		return "60 rette i dag bøter rekkja."
	case 3:
		return "80 rette i dag bøter rekkja."
	}
	return ""
}

// FallWord is the key of word j of n as said in a statement: the words
// as ever, the last one falling, settled, «rein oktàv!» («fall2 oktav»),
// in a recording of its own at his usual pitch.
func FallWord(w string, j, n int) string {
	if j == n-1 {
		return "fall2 " + w
	}
	return w
}

// SpokenOf is what the voice says for a line; ranks are the names of
// the ranks, each congratulated in its own words.
func SpokenOf(key string, ranks []string) []string {
	if v, ok := cheers[key]; ok {
		return v
	}
	if strings.HasPrefix(key, "Nivå ") {
		// the rest after a breath (see blitzRight)
		return []string{key + "!"}
	}
	if w, ok := strings.CutPrefix(key, "komma "); ok {
		// the praise with a comma, said as the start of one
		// sentence with the name: «Bra, rein kvint.», of which
		// only «Bra,» and its little pause are kept
		// (packaging/stemme.py, « <| »); the name follows
		var out []string
		seen := map[string]bool{}
		for _, way := range SpokenOf(w, ranks) {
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
		return []string{sentence(Rhymes[name] + ", <| " + name)}
	}
	if w, ok := strings.CutPrefix(key, "fall2 "); ok {
		// falling, settled: said last in a sentence, and cut out of it
		// (packaging/stemme.py); said alone a word rises, as a question
		return []string{sentence("Det var ein | " + w)}
	}
	if name, ok := strings.CutPrefix(key, "Nytt: "); ok {
		return []string{"Nytt intervall. " + Capital(name) +
			". Lytt godt."}
	}
	for _, r := range ranks {
		if key == r+"!" {
			return []string{"Gratulerer. No er du " + r +
				". Det kler deg."}
		}
	}
	// the name of what was heard
	return []string{sentence(Capital(key))}
}

// sentence ends a sentence with a period, unless it has its own end
// mark: «Endeleg!» stays as it is, never «Endeleg!.» (Sak 265).
func sentence(s string) string {
	if strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") ||
		strings.HasSuffix(s, "?") || strings.HasSuffix(s, "…") {
		return s
	}
	return s + "."
}

// Capital starts a sentence with a capital letter, for the voice's tune.
func Capital(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// Texts are all the lines the voice can say, in nynorsk; ranks are the
// names of the ranks, ladder the intervals each level of the endless game
// brings (as drill.Shapes indices).
func Texts(l *localization.Language, ranks []string,
	ladder [][]int) []string {
	lines := []string{"Feil!", "Kjapp deg!", "Ikkje sant?",
		"Høyr skilnaden", "Nivå-ord", "Bra!", "Sånn, ja!",
		"Kombo broten", "Strålande!", "Fantastisk!", "Utruleg!",
		"Ny rekord!", "Stjerne!", "Ein gong til?", "Godt forsøk!",
		"Leksjonen er greidd.",
		"Gull!", "Endeleg!", "komma Endeleg!", "Rekordjakt", "Ny dag",
		"Dagens mål!",
		// the praise that comes before the name of what was heard, with
		// a comma
		"komma Bra!", "komma Sånn, ja!", "komma Strålande!",
		"komma Fantastisk!", "komma Utruleg!", "komma Gull!",
		"komma Ny rekord!", "komma Rekordjakt",
		"komma Du er elektrisk!", "komma Trippel!", "komma Jackpot!",
		"Ny medalje!"}
	// the luck of a right answer, and the rhymes before the names
	lines = append(lines, "komma Flott!", "komma Knallbra!", "komma Rått!")
	for missed := 1; missed <= drill.CatchUpDays; missed++ {
		lines = append(lines, CatchUpText(missed))
	}
	lines = append(lines, "Rekkja er bøtt!", "Læraren har bøtt rekkja di!")
	// a grade lifted (drill.Mastery.GradeUp)
	for n := 2; n <= 6; n++ {
		line := fmt.Sprintf("No fekk du ein %d-ar!", n)
		lines = append(lines, line, "komma "+line)
	}
	// sorted, for a map gives its keys in a new order each time
	for _, name := range slices.Sorted(maps.Keys(Rhymes)) {
		lines = append(lines, "rim "+name)
	}
	for n := 2; n <= 30; n++ {
		// «Nivå 3,» and then its words
		lines = append(lines, fmt.Sprintf("komma Nivå %d", n))
	}
	for _, s := range ladder {
		for _, i := range s {
			name := drill.Shapes[drill.KindInterval][i].Name
			lines = append(lines, "Nytt: "+name)
		}
	}
	for k := range drill.Shapes {
		for _, s := range drill.Shapes[k] {
			lines = append(lines, s.Name)
		}
	}
	lines = append(lines, intervalWords(l)...)
	lines = append(lines, toneNames(l)...)
	for _, r := range ranks {
		lines = append(lines, r+"!")
	}
	return lines
}

// intervalWords are the words of the interval names, one by one: said a
// word to a tone as an interval is played (see nameAsPlayed). Nynorsk and
// bokmål share the recordings of the words they share, so either has the
// words of both; English has only its own.
func intervalWords(l *localization.Language) []string {
	var lines []string
	languages := []*localization.Language{localization.Nynorsk,
		localization.Bokmal}
	if l == localization.English {
		languages = []*localization.Language{localization.English}
	}
	for _, in := range languages {
		for _, s := range drill.Shapes[drill.KindInterval] {
			words := strings.Fields(in.Tr(s.Name))
			lines = append(lines, words...)
			for j, w := range words {
				if f := FallWord(w, j, len(words)); f != w {
					lines = append(lines, f)
				}
			}
		}
	}
	return lines
}

// toneNames are the names of the tones, for the bonus round, each once.
func toneNames(l *localization.Language) []string {
	var tones []string
	for _, usual := range l.AllNoteNames() {
		tones = append(tones, usual)
	}
	sort.Strings(tones)
	return slices.Compact(tones)
}

// Lines gives every line in all three languages, for making the files:
// the file's name, a tab, and the words. Bokmål has a line of its own only
// where it says it otherwise than nynorsk. ranks and ladder as for Texts.
func Lines(ranks []string, ladder [][]int) []string {
	seen := map[string]bool{}
	var out []string
	bokmal, english := localization.Bokmal, localization.English
	for _, t := range Texts(localization.Nynorsk, ranks, ladder) {
		for i, v := range SpokenOf(t, ranks) {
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
	for _, t := range Texts(english, ranks, ladder) {
		if strings.HasPrefix(t, "rim ") {
			continue // the rhymes rhyme only in Norwegian
		}
		for i, v := range SpokenOf(t, ranks) {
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

// pronounced is a line as the speech engine is to be given it, spelt so
// it comes out as said: «ters» is «tærs», «ein» is «éin»; and «sekst» in
// a short line the service will not say, but «seksst» it will, and it
// sounds the same.
func pronounced(line string) string {
	if w, ok := strings.CutPrefix(line, "Sekst"); ok && len(w) <= 1 {
		return "Seksst" + w // the word alone: «Sekst.», «Sekst!»
	}
	words := strings.Fields(line)
	for i, w := range words {
		core := strings.TrimRight(w, ".,!?")
		switch {
		case strings.EqualFold(core, "ein"):
			// the bokmål voice says «ein» as «en»; with the
			// accent it says «ein»
			accent := map[string]string{"e": "é", "E": "É"}
			words[i] = accent[core[:1]] + core[1:] + w[len(core):]
		case strings.EqualFold(core, "ters"):
			words[i] = core[:1] + "ærs" + w[len(core):]
		case strings.EqualFold(core, "sekst") && len(words) <= 5:
			// «seksst»: the service will say it
			words[i] = core[:len(core)-1] + "st" + w[len(core):]
		}
	}
	return strings.Join(words, " ")
}

// IntervalWords are the words the interval names are made of, in nynorsk
// and bokmål, lower case, as written and as spelt for the speech engine:
// for the pronunciation tool (cmd/pronounce), to find the lines that name
// intervals.
func IntervalWords() map[string]bool {
	out := map[string]bool{}
	for _, in := range []*localization.Language{localization.Nynorsk,
		localization.Bokmal} {
		for _, s := range drill.Shapes[drill.KindInterval] {
			for _, w := range strings.Fields(in.Tr(s.Name)) {
				out[strings.ToLower(w)] = true
				said := pronounced(sentence(Capital(w)))
				for _, p := range strings.Fields(said) {
					p = strings.TrimRight(p, ".,!?")
					out[strings.ToLower(p)] = true
				}
			}
		}
	}
	return out
}
