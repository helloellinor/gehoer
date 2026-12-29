package localization

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// French is never turned word by word: the adjective comes after its noun
// and agrees with it («vesle ters» is «tierce mineure»), so a line put
// together that way would be wrong more often than right. A text is found
// whole, in the catalog or in toFrench, or it is one the game has built
// of whole texts, a number or a name, and is taken apart as it was put
// together (frenchOf).
//
// The player is «tu»: the game is a friend with a dry tongue.

// ThinSpace is the narrow space, which breaks no line, that French has
// before ! ? : ; and % and inside « ». No font of the game's has it: the
// game makes it itself (kit.loadFont).
const ThinSpace = '\u202f'

// thin is ThinSpace as a text.
const thin = string(ThinSpace)

// toFrench holds the texts that are not in the catalog, which has none of
// a single plain word: keys lower case, a capital first letter kept.
var toFrench = map[string]string{
	// the menus
	"spel":          "jouer",
	"gjentaking":    "révision",
	"repetisjon":    "révision",
	"samling":       "collection",
	"tal":           "stats",
	"yting":         "résultats",
	"innstillingar": "réglages",
	"stemme":        "voix",
	"risting":       "vibrations",
	"tangentnamn":   "nom des touches",
	"konto":         "compte",
	"av":            "non",
	"heim":          "accueil",
	"attende":       "retour",
	"neste":         "suivant",
	"pause":         "pause",
	"lytt":          "écouter",
	"leksjon":       "leçon",
	"leksjonar":     "leçons",
	"ferdig":        "terminé",
	"alle":          "tous",
	"mellomrom":     "espace",
	"return":        "entrée",
	"esc":           "échap",
	"nynorsk":       "nynorsk",
	"bokmål":        "bokmål",
	"français":      "français",
	"gehør":         "gehør",
	"alfa":          "alfa", // in the name's picture (kit.Stage)

	// what is learned
	"intervall":    "intervalles",
	"akkordar":     "accords",
	"skala":        "gamme",
	"skalaer":      "gammes",
	"treklang":     "accord de trois sons",
	"tonetrinn":    "degrés",
	"tonestige":    "tons et demi-tons",
	"kvintsirkel":  "cycle des quintes",
	"rytme":        "rythme",
	"sekstendelar": "doubles croches",
	"pausar":       "silences",
	"bindebogar":   "liaisons",
	"saman":        "ensemble",
	"annankvar":    "en alternance",
	"venstre":      "gauche",
	"oppover":      "ascendant",
	"nedover":      "descendant",
	"samklang":     "harmonique",
	"grunntonen?":  "la fondamentale" + thin + "?",

	// intervals wider than an octave (IntervalName), and those the
	// catalog lacks
	"vesle sekund":     "seconde mineure",
	"stor sekund":      "seconde majeure",
	"vesle ters":       "tierce mineure",
	"stor ters":        "tierce majeure",
	"rein kvart":       "quarte juste",
	"rein kvint":       "quinte juste",
	"vesle sekst":      "sixte mineure",
	"stor sekst":       "sixte majeure",
	"vesle septim":     "septième mineure",
	"stor septim":      "septième majeure",
	"rein oktav":       "octave juste",
	"prim":             "unisson",
	"tritonus":         "triton",
	"oktav":            "octave",
	"%d oktav":         "%d octaves",
	"ukjent intervall": "intervalle inconnu",

	// chords and scales: «accord» and «mode» are masculine
	"dur":            "majeur",
	"moll":           "mineur",
	"forminska":      "diminué",
	"sus4":           "sus4",
	"sus2":           "sus2",
	"dominantseptim": "septième de dominante",
	"maj7":           "majeur 7",
	"moll7":          "mineur 7",
	"halvforminska":  "demi-diminué",
	"dorisk":         "dorien",
	"frygisk":        "phrygien",
	"lydisk":         "lydien",
	"miksolydisk":    "mixolydien",
	"lokrisk":        "locrien",
	"durpentaton":    "pentatonique majeure",
	"mollpentaton":   "pentatonique mineure",

	// how many signs a key has (signature.signsLabel)
	"ingen": "aucune", "1 kryss": "1 dièse", "%d kryss": "%d dièses",
	"1 b": "1 bémol", "%d b": "%d bémols",

	// the ranks
	"nybyrjar":      "débutant",
	"spelemann":     "instrumentiste",
	"musikant":      "musicien",
	"kantor":        "chef de chœur",
	"organist":      "organiste",
	"kapellmeister": "maître de chapelle",
	"maestro":       "maestro",
	"virtuos":       "virtuose",
	"meister":       "maître",

	// counts, and the medals
	"svar": "réponses", "rette": "justes", "prosent": "pour cent",
	"stjerner": "étoiles", "rekord": "record",
	// the two lines beside a new record: «Ny», «rekord!» (scoreboard)
	"ny": "record", "rekord!": "battu" + thin + "!",
	"svara": "répondu", "spelt": "joué",
	"forvekslingar": "confusions", "no": "maintenant",
	"gull": "or", "bronse": "bronze",
	"rekordjakt": "record en vue",
	// praise as it leads into a name, without its mark (voice.SpokenOf)
	"rekorden er rett framfor deg": "le record est juste devant toi",
	"ikkjesant?":                   "pas vrai" + thin + "?",

	// the syllables of the rhythms are the game's own, in every language
	"ta": "ta", "ka": "ka", "ta-a": "ta-a", "ta-ka": "ta-ka",
	"ta-ka-da": "ta-ka-da", "ta-da": "ta-da", "ti": "ti", "ki": "ki",
	"da": "da", "ti-ki-ti-ki": "ti-ki-ti-ki",
}

// A letter alone is never turned into a tone's name, though c is do: it may
// as well be the F key, a hand or a syllable. The tones have NoteNames.

// frenchParts are the texts the game puts another text after or before:
// «Neste kort er klart » and «. Lytt godt.». The longest come first.
var frenchParts struct {
	before, after []wholeText
}

// frenchPatterns are the texts with a number in them, by their pattern:
// what stands for the number is always %d, and %% is one sign.
var frenchPatterns map[string]string

// frenchLeads are the first sentences of the texts that have more, without
// the mark they end with.
var frenchLeads map[string]string

// frenchMade is every text that is French already: a text can pass Tr
// twice on its way to the screen, and is then left as it is.
var frenchMade map[string]bool

// missedFrench is told of each text there was no French for. Only the
// tests set it.
var missedFrench func(s string)

// OnMissedFrench has f told of each text that has no French, for tests;
// nil for nobody.
func OnMissedFrench(f func(s string)) {
	missedFrench = f
	French.cache = map[string]string{}
}

// readFrench makes the French texts ready from the catalog.
func readFrench(texts []wholeText) {
	French.whole = map[string]string{}
	frenchPatterns, frenchMade = map[string]string{}, map[string]bool{}
	frenchLeads = map[string]string{}
	frenchParts.before, frenchParts.after = nil, nil
	keep := func(key, fr string) {
		frenchMade[fr], frenchMade[Capital(fr)] = true, true
		if strings.Contains(key, "%d") {
			key = strings.ReplaceAll(key, "%%", "%")
			fr = strings.ReplaceAll(fr, "%%", "%")
			frenchPatterns[key] = fr
		}
	}
	for key, fr := range toFrench {
		keep(key, fr)
	}
	for _, t := range texts {
		if t.fr == "" {
			continue // cmd/texts -check stops the build for it
		}
		French.whole[t.key] = t.fr
		keep(t.key, t.fr)
		// its first sentence alone: praise that leads into a name is
		// cut there, «Rekorden er nær,» (voice.SpokenOf)
		at, end := strings.IndexAny(t.key, ".!?"),
			strings.IndexAny(t.fr, ".!?")
		if at > 0 && end > 0 && at < len(t.key)-1 {
			frenchLeads[t.key[:at]] = bareFrench(t.fr[:end])
		}
		switch {
		case strings.HasSuffix(t.key, " "):
			frenchParts.before = append(frenchParts.before, t)
		case strings.HasPrefix(t.key, ". "):
			frenchParts.after = append(frenchParts.after, t)
		}
	}
	for _, l := range [][]wholeText{frenchParts.before,
		frenchParts.after} {
		slices.SortStableFunc(l, func(a, b wholeText) int {
			return len(b.key) - len(a.key)
		})
	}
	French.cache = map[string]string{}
}

// inFrench is s in French, or s itself when there is no French for it.
func (l *Language) inFrench(s string) string {
	if v, ok := l.cache[s]; ok {
		return v
	}
	v, ok := frenchOf(s)
	if !ok {
		v = s
		if missedFrench != nil && !pieceOfFrench(s) {
			missedFrench(s)
		}
	}
	l.cache[s] = v
	if ok {
		// asked for once more, it is French already
		if _, known := l.cache[v]; !known {
			l.cache[v] = v
		}
	}
	return v
}

// pieceOfFrench reports whether s is French already, though no text of
// its own: a line of a longer one, which the game measures and draws a
// line at a time, two texts said as one, or the name of a tone, a key or
// an interval. It is so when each word of it is a word of the French
// texts. A letter alone is no word.
func pieceOfFrench(s string) bool {
	if frenchWords == nil {
		frenchWords = map[string]bool{}
		add := func(s string) {
			for _, w := range wordsOf(s) {
				frenchWords[w] = true
			}
		}
		for fr := range frenchMade {
			add(fr)
		}
		for name := range French.AllNoteNames() {
			add(name)
		}
		for i := range 12 {
			add(French.IntervalShort(i))
			add(French.KeyName(i, true))
		}
	}
	for _, w := range wordsOf(s) {
		if utf8.RuneCountInString(w) > 1 && !frenchWords[w] {
			return false
		}
	}
	return true
}

// frenchWords are the words of all French texts, made when asked for.
var frenchWords map[string]bool

// wordsOf are the words of a text, in small letters, the numbers left out.
func wordsOf(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && r != '#'
	})
}

// number is a number in a text.
var number = regexp.MustCompile(`[0-9]+`)

// frenchOf is s in French, and whether it was found: whole, or taken
// apart where the game put it together.
func frenchOf(s string) (string, bool) {
	if v, ok := frenchWhole(s); ok {
		return v, true
	}
	if strings.IndexFunc(s, unicode.IsLetter) < 0 {
		// a number, a sign: «87%» is «87 %»
		return percentApart(s), true
	}
	if v, ok := frenchCounted(s); ok {
		return v, true
	}
	for _, p := range frenchParts.before {
		rest, ok := strings.CutPrefix(s, p.key)
		if !ok || rest == "" {
			continue
		}
		v, found := frenchOf(rest)
		if !found && p.key != "Versjon " {
			return "", false // a version is no text
		}
		if !found {
			v = rest
		}
		return p.fr + v, true
	}
	for _, p := range frenchParts.after {
		if rest, ok := strings.CutSuffix(s, p.key); ok {
			v, found := frenchOf(rest)
			return v + p.fr, found
		}
	}
	return frenchJoined(s)
}

// frenchWhole finds s as one text, a capital first letter or none.
func frenchWhole(s string) (string, bool) {
	if v, ok := French.whole[s]; ok {
		return v, true
	}
	if frenchMade[s] {
		return s, true
	}
	first, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s, true
	}
	low := string(unicode.ToLower(first)) + s[n:]
	for _, key := range []string{s, low, Capital(s)} {
		v, ok := toFrench[key]
		if !ok {
			v, ok = French.whole[key]
		}
		if !ok {
			continue
		}
		if unicode.IsUpper(first) {
			return Capital(v), true
		}
		f, n := utf8.DecodeRuneInString(v)
		return string(unicode.ToLower(f)) + v[n:], true
	}
	return "", false
}

// frenchCounted finds a text by its pattern, «om %d dagar», and puts its
// numbers into the French one, in the order they stand.
func frenchCounted(s string) (string, bool) {
	numbers := number.FindAllString(s, -1)
	if len(numbers) == 0 {
		return "", false
	}
	pattern := number.ReplaceAllString(s, "%d")
	v, ok := frenchPatterns[pattern]
	if !ok {
		return "", false
	}
	for _, n := range numbers {
		v = strings.Replace(v, "%d", n, 1)
	}
	return v, true
}

// frenchJoined takes apart what the game joins with signs of its own:
// a heading and what follows it, an interval and its octaves, a rank and
// its number, and the mark that ends a line.
func frenchJoined(s string) (string, bool) {
	for _, sign := range []struct{ nn, fr string }{
		{": ", thin + ": "}, {" + ", " + "}, {" · ", " · "},
		{", <| ", ", <| "}, {" <| ", " <| "}} {
		if a, b, ok := strings.Cut(s, sign.nn); ok {
			first, one := frenchOf(a)
			second, two := frenchOf(b)
			return first + sign.fr + second, one && two
		}
	}
	// «Bra.», where the text is «Bra!» or «bra»
	if n := len(s) - 1; n > 0 && strings.ContainsRune(".!?,", rune(s[n])) {
		mark := s[n:]
		if mark == "!" || mark == "?" {
			mark = thin + mark
		}
		if v, ok := frenchOf(s[:n]); ok {
			return v + mark, true
		}

	}
	// «Bra» of «Bra!», «Rekorden er nær» of «Rekorden er nær. Ikkje …»
	if v, ok := frenchWhole(s + "!"); ok {
		return bareFrench(strings.TrimSuffix(v, "!")), true
	}
	if v, ok := frenchLeads[s]; ok {
		return v, true
	}
	// «Meister 2»
	if at := strings.LastIndexByte(s, ' '); at > 0 &&
		number.FindString(s[at+1:]) == s[at+1:] {
		v, ok := frenchOf(s[:at])
		return v + s[at:], ok
	}
	return "", false
}

// bareFrench is a text without the thin space it ends with.
func bareFrench(s string) string { return strings.TrimRight(s, thin) }

// percentApart sets a thin space between a number and its per cent sign.
func percentApart(s string) string {
	s = strings.ReplaceAll(s, " %", "%")
	return strings.ReplaceAll(s, "%", thin+"%")
}

// frenchLetters are the names of the white keys in French, from do.
var frenchLetters = [...]string{"do", "ré", "mi", "fa", "sol", "la", "si"}

// frenchNoteNames are the names of a tone in French. The sharp and the
// flat are written short, do# and mib, as French songbooks do where the
// font has no signs of its own, and the usual name comes first. What a
// player may type besides are the words, and either without its accents:
// not every keyboard has them.
func frenchNoteNames(diatonic int, accidental string) []string {
	letter := frenchLetters[diatonic%7]
	short, long := "", ""
	switch accidental {
	case "sharp":
		short, long = "#", "dièse"
	case "flat":
		short, long = "b", "bémol"
	case "doublesharp":
		short, long = "##", "doubledièse"
	case "doubleflat":
		short, long = "bb", "doublebémol"
	}
	names := []string{letter + short}
	add := func(name string) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	add(Plain(letter + short))
	if long != "" {
		add(letter + long)
		add(Plain(letter + long))
	}
	return names
}

// Plain is a note's name without its accents, as some type it.
func Plain(name string) string { return plainLetters.Replace(name) }

var plainLetters = strings.NewReplacer("é", "e", "è", "e")

// frenchSigns are the signs of a short name written out.
var frenchSigns = strings.NewReplacer("#", " dièse", "b", " bémol")

// frenchMinor ends a minor key's short name, «La m», which no line parts.
const frenchMinor = string(ThinSpace) + "m"

// frenchKeyName is a key's name in full: «Mi bémol majeur». short is its
// short name, or a minor key's with the « m» it ends on.
func frenchKeyName(short string, minor bool) string {
	mode := " majeur"
	if minor {
		short = strings.TrimSuffix(short, frenchMinor)
		mode = " mineur"
	}
	return frenchSigns.Replace(short) + mode
}
