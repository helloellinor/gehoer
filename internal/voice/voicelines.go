package voice

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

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

// said is way, one of the ways of the line text (SpokenOf), in the
// language l: what the recording holds, and, by shown, what the screen
// writes.
//
// Praise that leads into a name has its own entry in localization.txt,
// «komma Endeleg!», and the recording's file is named after what it says
// there. The words are taken from the same entry, so the file, the voice
// and the screen cannot come to say three different things. A lead that is
// not the entry's own word («Fint,» for «komma Bra!») is turned by itself.
func said(l *localization.Language, text, way string) string {
	lead, name, ok := strings.Cut(way, " <| ")
	if !ok {
		w, falls := strings.CutPrefix(text, "fall2 ")
		if falls && l == localization.French {
			return frenchFall(w)
		}
		return l.Tr(way)
	}
	word, ok := strings.CutPrefix(text, "komma ")
	if ok && bare(word) == bare(lead) {
		whole := strings.TrimPrefix(l.Tr(text), "komma ")
		return bare(whole) + ", <| " + l.Tr(name)
	}
	if strings.HasPrefix(text, "rim ") {
		// a rhyme stands in localization.txt without its comma
		return bare(l.Tr(bare(lead))) + ", <| " + l.Tr(name)
	}
	return l.Tr(lead) + " <| " + l.Tr(name)
}

// shown is how said is written on the screen.
func shown(l *localization.Language, text, way string) string {
	if spelt := ShownAs(way); !strings.HasPrefix(way, spelt) {
		return l.Tr(spelt) // said in one breath: «Sånnja!»
	}
	return ShownAs(said(l, text, way))
}

// Written are all the ways the line text may be written on the screen in the
// language l; ranks as for SpokenOf.
func Written(l *localization.Language, text string, ranks []string) []string {
	ways := slices.Clone(SpokenOf(text, ranks))
	for i, way := range ways {
		ways[i] = shown(l, text, way)
	}
	return ways
}

// bare is a line without the mark it ends with.
// French has a narrow space before it.
func bare(line string) string {
	return strings.TrimRight(line, ".,!?"+string(localization.ThinSpace))
}

// cheers are what the voice says for a short word on the screen: the
// screen stays short, the voice eggs you on, low and teasing. A new way goes
// last: the recordings are numbered as the ways stand. Which is said is
// chosen by pick; the moments that come often have the most.
//
// The test of a line: a kind, dry music teacher would say it aloud, just
// then. No pictures, nothing translated, nothing to think over (the user,
// 2026-12-28).
var cheers = map[string][]string{
	"Feil!":      {"Feil!"},
	"Kjapp deg!": {"Kjapp deg!"},
	// one breath; written as it is meant
	"Ikkje sant?":    {"Ikkjesant?"},
	"Høyr skilnaden": {"Høyr skilnaden."},
	"Kombo broten": {"Oj! Kombo broten!", "Oi! Der rauk komboen.",
		"Det skjer dei beste.", "Slikt skjer.",
		"Det gjer ingenting.", "Då byrjar vi på nytt.",
		"Moro så lenge det varte."},
	"Ny rekord!": {"Ny rekord. Å, du er god. Klarar du meir?",
		"Ny rekord! Kor høgt kan du gå?", "Ny rekord. Sjå på deg.",
		"Ny rekord. Gratulerer!", "Ny rekord. Godt jobba."},
	// one short word: won by reading as often as by ear, and by those
	// doing well already
	"Stjerne!": {"Stjerne!"},
	"Ein gong til?": {"Ein gong til? Kom igjen. Eg veit du vil.",
		"Ein runde til?", "Prøv igjen. Du er nær.",
		"Eg har tid, om du har.", "Skal vi ta ein til?",
		"Klar for neste runde?"},
	// «Ein gong til?» comes right after, so none of these asks for it
	"Godt forsøk!": {"Godt forsøk. Men du kan betre enn det.",
		"Godt forsøk. Neste blir betre.", "Heiderleg innsats.",
		"Det er slik vi lærer.", "Det sit snart.", "Det kjem seg.",
		"Godt jobba."},
	"Leksjonen er greidd.": {"Leksjonen er greidd. Godt jobba, du.",
		"Greidd! Vidare til neste.", "Greidd. Eg tvilte aldri.",
		"Den leksjonen er i boks."},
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
		"Rekorden er nær. Ikkje gje deg no.", "Det luktar rekord."},
	"Ny dag": {"Ny dag på rad, ikkje bryt rekkja no.",
		"Ein dag til på rad, godt.", "Fint at du kom.",
		"Då er vi i gang.", "God start."},
	"Dagens mål!": {"Dagens mål er nådd, men du stoppar vel ikkje no?",
		"Dagens mål er nådd, litt til?",
		"Dagens mål er nådd. No er det lov å kvila.",
		"Dagens mål er i boks. Godt gjort."},
	// a broken streak: how to mend it, and that it is mended
	"40 rette i dag bøter rekkja.": {"40 rette i dag bøter rekkja."},
	"60 rette i dag bøter rekkja.": {"60 rette i dag bøter rekkja."},
	"80 rette i dag bøter rekkja.": {"80 rette i dag bøter rekkja."},
	"Rekkja er bøtt!":              {"Rekkja er bøtt!"},
	"Læraren har bøtt rekkja di!":  {"Læraren har bøtt rekkja di!"},
	// after «Nivå N», a breath, then one of these: true on any level
	"Nivå-ord": {"No blir det spanande.", "Du er på veg.",
		"Høyr godt etter no.", "Dette klarar du.",
		"Slett ikkje verst.", "Då held vi fram.", "Senk skuldrene.",
		"No blir det hakket vanskelegare.", "Ta det med ro.",
		"Dette går bra.", "Godt jobba.", "Stå på."},
}

// praises are the ways to praise a right answer, each with the comma that
// leads into the name of what was heard: «Fint, rein kvint.» praise.PickLead
// tells which are said when.
var praises = map[string][]string{
	"Bra!": {"Bra,", "Fint,", "Flott,", "Godt høyrt,", "Nettopp,",
		"Stemmer,", "Heilt rett,", "Den tok du,"},
	// one breath, more push
	"Sånn, ja!": {"Sånnja,", "Der satt den,", "Akkurat,", "Bra jobba,",
		"Slik, ja,"},
	"Strålande!": {"Strålande,", "Framifrå,", "Glimrande,",
		"Veldig bra,", "Steikje bra!"},
	"Fantastisk!": {"Fantastisk,", "Imponerande,", "For eit gehør,",
		"Kjempebra,"},
	// only true of a run (praise.RunWord)
	"Tre på rad!": {"Tre på rad,"},
	"Fem på rad!": {"Fem på rad,", "Dette sit,"},
	"Sju på rad!": {"Sju på rad,", "Du er i flyt,"},
	"Utruleg!":    {"Utruleg,", "Eg er mållaus,", "Du er rå,"},
	"Ny rekord!":  {"Ny rekord,", "Rekorden er din,"},
	"Rekordjakt": {"Rekorden er rett framfor deg,", "Rekorden er nær,",
		"Det luktar rekord,"},
	"Gull!":    {"Gull,", "Reint gull,"},
	"Endeleg!": {"Endeleg,", "No sat den,", "Der losna det,", "Der kom det,"},
}

// favourites are ways the user would hear more often than the others of
// their line, but never twice running (Voice.favourite). Each has how many
// chances in ten it gets when its line is said: 8 makes it nearly every
// other time, 4 between every third and every fourth.
var favourites = map[string]int{
	"Sånnja,":      8,
	"Steikje bra!": 4,
}

// Rhymes are said before an interval's name, rhyming with it: «Fint,
// rein kvint.» Only in nynorsk and bokmål (Language.Norwegian).
var Rhymes = map[string][]string{
	"rein kvart":  {"Du er smart", "Soleklart"},
	"tritonus":    {"Bonus", "Fullt fokus"},
	"vesle sekst": {"Dine evner veks"},
	"stor sekst":  {"Perfekt", "Korrekt"},
	"rein kvint":  {"Fint", "Reint og fint", "Kjempefint", "Veldig fint"},
	"stor septim": {"Sublim"},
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

// gradeLeads are what is said when an answer lifts a shape's grade
// (drill.Mastery.GradeUp, 2 to 6), before the shape's name. Written out
// whole, as in CatchUpText: a line put together with its number is not in
// localization.txt, and was turned word by word, half of it left in
// nynorsk («Nå fekk du en 2-ar!»).
var gradeLeads = []string{
	"komma No fekk du ein 2-ar!",
	"komma No fekk du ein 3-ar!",
	"komma No fekk du ein 4-ar!",
	"komma No fekk du ein 5-ar!",
	"komma No fekk du ein 6-ar!",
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
		for _, lead := range praises[w] {
			out = append(out, lead+" <| rein kvint.")
		}
		if out != nil {
			return out
		}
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
		var out []string
		for _, rhyme := range Rhymes[name] {
			out = append(out, sentence(rhyme+", <| "+name))
		}
		return out
	}
	if w, ok := strings.CutPrefix(key, "fall2 "); ok {
		// falling, settled: said last in a sentence, and cut out of it
		// (packaging/stemme.py); said alone a word rises, as a question
		return []string{sentence("Det var ein | " + w)}
	}
	if name, ok := strings.CutPrefix(key, "Nytt: "); ok {
		return []string{"Nytt intervall. " +
			localization.Capital(name) + ". Lytt godt."}
	}
	for _, r := range ranks {
		if key == r+"!" {
			return []string{"Gratulerer. No er du " + r +
				". Det kler deg."}
		}
	}
	// the name of what was heard, with a capital for the voice's tune
	return []string{sentence(localization.Capital(key))}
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

// Texts are all the lines the voice can say, in nynorsk; ranks are the
// names of the ranks, ladder the intervals each level of the endless game
// brings (as drill.Shapes indices).
//
// Only what the game asks for stands here. The praise of a right answer
// always leads into the name of what was heard, so it has its «komma»
// line and none alone; a new record is told of in both ways.
func Texts(l *localization.Language, ranks []string,
	ladder [][]int) []string {
	lines := []string{"Feil!", "Kjapp deg!", "Ikkje sant?",
		"Høyr skilnaden", "Nivå-ord", "Kombo broten", "Ny rekord!",
		"Stjerne!", "Ein gong til?", "Godt forsøk!",
		"Leksjonen er greidd.", "Rekordjakt", "Ny dag", "Dagens mål!",
		// the end boards' (scoreboard.closing); 80 is
		// drill.PassPercent, held to it by TestNothingIsSilent
		"Du treng 80 %.", "Ferdig for no.", "Vidare til korta?",
		// the praise that comes before the name of what was heard, with
		// a comma
		"komma Endeleg!",
		"komma Bra!", "komma Sånn, ja!", "komma Strålande!",
		"komma Tre på rad!", "komma Fem på rad!", "komma Sju på rad!",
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
	lines = append(lines, gradeLeads...)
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
// words of both; the others have only their own.
func intervalWords(l *localization.Language) []string {
	var lines []string
	languages := []*localization.Language{localization.Nynorsk,
		localization.Bokmal}
	if !l.Norwegian() {
		languages = []*localization.Language{l}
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

// Lines gives every line in all four languages, for making the files:
// the file's name, a tab, and the words. Bokmål has a line of its own only
// where it says it otherwise than nynorsk, or where the file is named
// otherwise, and so is not found by nynorsk's name. ranks and ladder as
// for Texts.
func Lines(ranks []string, ladder [][]int) []string {
	seen := map[string]bool{}
	var out []string
	nynorsk, bokmal := localization.Nynorsk, localization.Bokmal
	for _, t := range Texts(nynorsk, ranks, ladder) {
		for i, v := range SpokenOf(t, ranks) {
			nn := variantSlug(nynorsk.Tr(t), i)
			words := said(nynorsk, t, v)
			if !seen[nn] {
				seen[nn] = true
				out = append(out, nn+"\t"+pronounced(words))
			}
			bm, slug := said(bokmal, t, v),
				variantSlug(bokmal.Tr(t), i)
			if bm == words && slug == nn {
				continue // one file serves both
			}
			slug = "bm-" + slug
			if !seen[slug] {
				seen[slug] = true
				out = append(out, slug+"\t"+pronounced(bm))
			}
		}
	}
	// English and French: every line its own file, en- or fr-, with the
	// language's own note names and interval words
	for _, l := range []*localization.Language{localization.English,
		localization.French} {
		for _, t := range Texts(l, ranks, ladder) {
			if strings.HasPrefix(t, "rim ") {
				continue // they rhyme only in Norwegian
			}
			if l == localization.French && len(t) == 1 {
				continue // C is «do» there, and has its line
			}
			for i, v := range SpokenOf(t, ranks) {
				slug := ownFiles(l) + variantSlug(l.Tr(t), i)
				if !seen[slug] {
					seen[slug] = true
					out = append(out, slug+"\t"+
						spelt(l, said(l, t, v)))
				}
			}
		}
	}
	return out
}

// spelt is a line as the speech engine is to be given it in l.
func spelt(l *localization.Language, line string) string {
	switch l {
	case localization.English:
		return saidInEnglish(line)
	case localization.French:
		return saidInFrench(line)
	}
	return pronounced(line)
}

// gradeNames writes the grades out for the speech engine. It reads «5-ar»
// as a number and an ending, where one says a word: «femmar». Only what
// is said changes: the screen and the file's name keep the number.
var gradeNames = strings.NewReplacer(
	"2-ar", "toar", "3-ar", "trear", "4-ar", "firar",
	"5-ar", "femmar", "6-ar", "seksar",
	"2-er", "toer", "3-er", "treer", "4-er", "firer",
	"5-er", "femmer", "6-er", "sekser")

// englishGrades are the same in English, where a grade is a number and the
// comma before the name: «Now you got a 5,». Only for that line: in
// «Level 12,» it would make «1two».
var englishGrades = strings.NewReplacer("2,", "two,", "3,", "three,",
	"4,", "four,", "5,", "five,", "6,", "six,")

// saidInEnglish spells the note names and the grades out for the speech
// engine: «C#.» is «C sharp.», «Bb.» is «B flat.».
func saidInEnglish(line string) string {
	if strings.Contains(line, "got") {
		line = englishGrades.Replace(line)
	}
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
// sounds the same. The grades are written out (gradeNames).
func pronounced(line string) string {
	line = gradeNames.Replace(line)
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
				said := pronounced(sentence(
					localization.Capital(w)))
				for _, p := range strings.Fields(said) {
					p = strings.TrimRight(p, ".,!?")
					out[strings.ToLower(p)] = true
				}
			}
		}
	}
	return out
}
