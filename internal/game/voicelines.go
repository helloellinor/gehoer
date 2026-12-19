package game

import (
	"fmt"
	"gehoer/internal/drill"
	"sort"
	"strings"
	"unicode"

	"gehoer/internal/localization"
)

// What the voice says: its lines, the cheers it picks among, and the
// lists that the recordings are made from (cmd/voicelines).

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
	// a broken streak: how to mend it, and that it is mended
	"40 rette i dag bøter rekkja.": {"40 rette i dag bøter rekkja."},
	"60 rette i dag bøter rekkja.": {"60 rette i dag bøter rekkja."},
	"80 rette i dag bøter rekkja.": {"80 rette i dag bøter rekkja."},
	"Rekkja er bøtt!":              {"Rekkja er bøtt!"},
	"Læraren har bøtt rekkja di!":  {"Læraren har bøtt rekkja di!"},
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
		return []string{sentence(rhymes[name] + ", <| " + name)}
	}
	if w, ok := strings.CutPrefix(key, "fall2 "); ok {
		// falling, settled: said last in a sentence, and cut out of it
		// (packaging/stemme.py); said alone a word rises, as a question
		return []string{sentence("Det var ein | " + w)}
	}
	if name, ok := strings.CutPrefix(key, "Nytt: "); ok {
		return []string{"Nytt intervall. " + capital(name) + ". Lytt godt."}
	}
	for r := range rankNames {
		if key == rankName(r)+"!" {
			return []string{"Gratulerer. No er du " + rankName(r) + ". Det kler deg."}
		}
	}
	return []string{sentence(capital(key))} // the name of what was heard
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
	for missed := 1; missed <= drill.CatchUpDays; missed++ {
		lines = append(lines, catchUpText(missed))
	}
	lines = append(lines, "Rekkja er bøtt!", "Læraren har bøtt rekkja di!")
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
			lines = append(lines, "Nytt: "+drill.Shapes[drill.KindInterval][i].Name)
		}
	}
	for k := range drill.Shapes {
		for _, s := range drill.Shapes[k] {
			lines = append(lines, s.Name)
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
		for _, s := range drill.Shapes[drill.KindInterval] {
			words := strings.Fields(in.Tr(s.Name))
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
		for _, s := range drill.Shapes[drill.KindInterval] {
			for _, w := range strings.Fields(in.Tr(s.Name)) {
				out[strings.ToLower(w)] = true
				for _, p := range strings.Fields(pronounced(sentence(capital(w)))) {
					out[strings.ToLower(strings.TrimRight(p, ".,!?"))] = true
				}
			}
		}
	}
	return out
}
