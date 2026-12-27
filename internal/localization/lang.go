package localization

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The program is written in nynorsk; every text passes Tr on its way
// to the screen, into the language the game is shown in (Kit.Tongue,
// internal/kit).

// Language is one language the game can be shown in.
type Language struct {
	Name  string            // as kept in the game's progress
	Label string            // its own name for itself, on the button
	words map[string]string // from nynorsk; none for nynorsk itself
	keys  []string          // the keys of words, longest first
	cache map[string]string // a text is turned once
	whole map[string]string // whole texts, from the catalog
}

func newLanguage(name, label string, words map[string]string) *Language {
	return &Language{name, label, words, longestFirst(words),
		map[string]string{}, nil}
}

// the languages. French, last, has no word list: it is turned whole
// (french.go)
var (
	Nynorsk = newLanguage("nynorsk", "Nynorsk", nil)
	Bokmal  = newLanguage("bokmål", "Bokmål", toBokmal)
	English = newLanguage("english", "English", toEnglish)
	French  = newLanguage("français", "Français", nil)
)

// Languages are all of them, in the order the button goes through them.
var Languages = []*Language{Nynorsk, Bokmal, English, French}

// Spoken reports whether the voice has recordings in the language. In one
// that has none the game writes what would be said, and says nothing.
func (l *Language) Spoken() bool { return l != French }

// Norwegian reports whether the language is one of the two Norwegian ones,
// which share the note names and the rhymes.
func (l *Language) Norwegian() bool { return l == Nynorsk || l == Bokmal }

// LanguageNamed is the language of that name, or nynorsk for a name it
// does not know.
func LanguageNamed(name string) *Language {
	for _, l := range Languages {
		if l.Name == name {
			return l
		}
	}
	return Nynorsk
}

// SystemLanguage is the language the game starts in until one is chosen
// in it: bokmål, English or French when the phone, computer or browser is
// set to that, else nynorsk. The questions are the platform's
// (SystemBokmal and the rest of game.Platform); one it cannot answer is
// nil, and counts as no.
func SystemLanguage(bokmal, english, french func() bool) *Language {
	switch {
	case bokmal != nil && bokmal():
		return Bokmal
	case english != nil && english():
		return English
	case french != nil && french():
		return French
	}
	return Nynorsk
}

// toBokmal maps nynorsk words and phrases to bokmål. Keys are lower case;
// a capital first letter in the text is kept. Longer keys win, and a key
// only matches whole words.
var toBokmal = map[string]string{
	// whole sentences and fixed phrases
	"vel eit program":              "velg et program",
	"kvart program":                "hvert program",
	"kvart intervall":              "hvert intervall",
	"kvart svar":                   "hvert svar",
	"kva akkord høyrer du?":        "hvilken akkord hører du?",
	"kva intervall høyrer du?":     "hvilket intervall hører du?",
	"kva skala høyrer du?":         "hvilken skala hører du?",
	"kva intervall":                "hvilke intervaller",
	"kva du forvekslar":            "hva du forveksler",
	"det lette til det vanskelege": "det lette til det vanskelige",
	"spel om att":                  "spill igjen",
	"hald fram":                    "fortsett",
	"høyr skilnaden":               "hør forskjellen",
	"høgreklikk for å ta bort eller leggja til": "høyreklikk for " +
		"å ta bort eller legge til",
	"ein gong til":        "en gang til",
	"rett!":               "riktig!",
	"rett:":               "riktig:",
	"ikkje greidd":        "ikke bestått",
	"loggførte":           "loggført",
	"skrive ned":          "skrevet ned",
	"rette men seine":     "riktige men sene",
	"hoppa over":          "hoppet over",
	"for seint":           "for sent",
	"broten akkord":       "brutt akkord",
	"kombo broten":        "kombo brutt",
	"strålande!":          "strålende!",
	"utruleg!":            "utrolig!",
	"for seint.":          "for sent.",
	"berre":               "bare",
	"spel":                "spill",
	"nybyrjar":            "nybegynner",
	"heilt":               "helt",
	"klarar":              "klarer",
	"jobba":               "jobbet",
	"betre":               "bedre",
	"gong":                "gang",
	"spanande":            "spennende",
	"kva tone?":           "hvilken tone?",
	"ikkjesant":           "ikkesant",
	"dagane":              "dagene",
	"svara":               "svart",
	"spelt":               "spilt",
	"rette per intervall": "riktige per intervall",
	"dagar på rad":        "dager på rad",
	"strålande":           "strålende",
	"utruleg":             "utrolig",
	"høyr":                "hør",
	"kven":                "hvem",
	"meir":                "mer",
	"eg":                  "jeg",
	"veit":                "vet",
	"vidare":              "videre",
	"gje":                 "gi",
	"kor":                 "hvor",
	"høgt":                "høyt",
	"sjå":                 "se",
	"rauk":                "røk",
	"veg":                 "vei",
	"innstillingar":       "innstillinger",
	"gjentaking":          "gjentagelse",
	"yting":               "ytelse",
	"påminning":           "påminnelse",
	"tangentnamn":         "tangentnavn",
	"det du har lært, att før du gløymer det.": "det du har lært, " +
		"igjen før du glemmer det.",
	"det er tid for gjentaking.": "det er tid for gjentagelse.",
	"rekkja":                     "rekken",
	"stoppar":                    "stopper",
	"framfor":                    "foran",
	"spelemann":                  "spillemann",
	"meister":                    "mester",
	"brotne akkordar":            "brutte akkorder",
	"pentatone skalaer":          "pentatone skalaer",
	"sjå resultatet":             "se resultatet",
	"du spela":                   "du spilte",
	"du svara:":                  "du svarte:",
	"same grunntone":             "samme grunntone",
	"heim":                       "hjem",
	"attende":                    "tilbake",
	// single words
	"eit": "et", "ein": "en", "dei": "de", "kvar": "hver", "kva": "hva",
	"no": "nå", "enno": "ennå", "frå": "fra", "utan": "uten", "sidan": "siden",
	"ikkje": "ikke", "att": "igjen", "kjem": "kommer", "treng": "trenger",
	"spelar": "spiller", "spelemåte": "spillemåte", "sjølv": "selv",
	"høyrt": "hørt", "høyra": "høre", "høyrer": "hører", "gløymt": "glemt",
	"forvekslar": "forveksler", "oftast": "oftest",
	"forvekslingar": "forvekslinger", "greidd": "bestått",
	"greidde": "bestått", "rette": "riktige",
	"leksjonar": "leksjoner", "leksjonane": "leksjonene",
	"rundar": "runder", "bonusrundar": "bonusrunder",
	"dagar": "dager", "timar": "timer",
	"namn": "navn", "namnet": "navnet", "tonenamn": "tonenavn",
	"akkordar": "akkorder", "sus-akkordar": "sus-akkorder",
	"treklangar": "treklanger", "firklangar": "firklanger",
	"treklangane": "treklangene", "firklangane": "firklangene",
	"kyrkjetoneartane": "kirketoneartene", "kyrkjetoneartar": "kirketonearter",
	"sekstar": "sekster", "septimar": "septimer",
	"sekundar": "sekunder", "tersar": "terser",
	"intervalla": "intervallene", "øvinga": "øvingen",
	"naturleg": "naturlig", "forminska": "forminsket",
	"halvforminska": "halvforminsket", "forstørra": "forstørret",
	"tal": "tall", "rein": "ren", "vesle": "liten", "store": "stor",
	"øvste": "øverste", "skreiv": "skrev", "sein": "sen",
	"høgreklikk": "høyreklikk", "klikk": "klikk",
}

// longestFirst are the keys of a word list, longest first.
func longestFirst(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return len(keys[i]) > len(keys[j])
	})
	return keys
}

// Words are the words of a text in any of the languages, parted where a
// line may break: at an ordinary space. strings.Fields parts at the narrow
// space before a French «!» too, and leaves the sign alone on a line.
func Words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\n' || r == '\t'
	})
}

// inWord reports whether r is a part of a word: a letter, a digit or a
// hyphen («sus-akkord» is one word, and so is «r5»).
func inWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-'
}

// Tr gives s, which is nynorsk, in the language l: whole from the
// catalog, or, when it is not there, word by word (catalog.go). French is
// never turned word by word (french.go).
func (l *Language) Tr(s string) string {
	if v, ok := l.whole[s]; ok {
		return v
	}
	if l == French {
		return l.inFrench(s)
	}
	if s == "" || l.words == nil {
		return s
	}
	return l.turn(s)
}

// turn puts s, which is nynorsk, into the language by its word list;
// the result is kept in its cache.
func (l *Language) turn(s string) string {
	if v, ok := l.cache[s]; ok {
		return v
	}
	low := strings.ToLower(s)
	var out strings.Builder
	prev := rune(' ')
	for i := 0; i < len(s); {
		if !inWord(prev) {
			matched := false
			for _, k := range l.keys {
				if !strings.HasPrefix(low[i:], k) {
					continue
				}
				// lower-casing keeps byte lengths for these letters
				next, _ := utf8.DecodeRuneInString(s[i+len(k):])
				if i+len(k) < len(s) && inWord(next) {
					end, _ := utf8.DecodeLastRuneInString(k)
					if inWord(end) {
						continue
					}
				}
				v := l.words[k]
				first, _ := utf8.DecodeRuneInString(s[i:])
				if unicode.IsUpper(first) {
					f, n := utf8.DecodeRuneInString(v)
					v = string(unicode.ToUpper(f)) + v[n:]
				}
				out.WriteString(v)
				i += len(k)
				prev, _ = utf8.DecodeLastRuneInString(k)
				matched = true
				break
			}
			if matched {
				continue
			}
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		out.WriteRune(r)
		prev = r
		i += n
	}
	v := out.String()
	l.cache[s] = v
	return v
}
