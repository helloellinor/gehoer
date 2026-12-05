package game

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// bokmal is true when the text is shown in bokmål. The program is written
// in nynorsk; every text passes tr on its way to the screen.
var bokmal bool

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
	"ein gong til":                 "en gang til",
	"rett!":                        "riktig!",
	"rett:":                        "riktig:",
	"ikkje greidd":                 "ikke bestått",
	"i denne økta":                 "i denne økten",
	"loggførte":                    "loggført",
	"skrive ned":                   "skrevet ned",
	"rette men seine":              "riktige men sene",
	"hoppa over":                   "hoppet over",
	"for seint":                    "for sent",
	"broten akkord":                "brutt akkord",
	"brotne akkordar":              "brutte akkorder",
	"pentatone skalaer":            "pentatone skalaer",
	"sjå resultatet":               "se resultatet",
	"du spela":                     "du spilte",
	"du svara:":                    "du svarte:",
	"same grunntone":               "samme grunntone",
	"heim":                         "hjem",
	"attende":                      "tilbake",
	// single words
	"eit": "et", "ein": "en", "dei": "de", "kvar": "hver", "kva": "hva",
	"no": "nå", "enno": "ennå", "frå": "fra", "utan": "uten", "sidan": "siden",
	"ikkje": "ikke", "att": "igjen", "kjem": "kommer", "treng": "trenger",
	"spelar": "spiller", "spelemåte": "spillemåte", "sjølv": "selv",
	"høyrt": "hørt", "høyra": "høre", "høyrer": "hører", "gløymt": "glemt",
	"forvekslar": "forveksler", "forvekslingar": "forvekslinger",
	"greidd": "bestått", "greidde": "bestått", "rette": "riktige",
	"leksjonar": "leksjoner", "leksjonane": "leksjonene",
	"rundar": "runder", "bonusrundar": "bonusrunder", "dagar": "dager", "timar": "timer",
	"namn": "navn", "namnet": "navnet", "tonenamn": "tonenavn",
	"akkordar": "akkorder", "sus-akkordar": "sus-akkorder",
	"treklangar": "treklanger", "firklangar": "firklanger",
	"treklangane": "treklangene", "firklangane": "firklangene",
	"kyrkjetoneartane": "kirketoneartene", "kyrkjetoneartar": "kirketonearter",
	"sekstar": "sekster", "septimar": "septimer", "sekundar": "sekunder", "tersar": "terser",
	"intervalla": "intervallene", "øvinga": "øvingen",
	"naturleg": "naturlig", "forminska": "forminsket", "halvforminska": "halvforminsket",
	"forstørra": "forstørret", "rein": "ren", "vesle": "liten", "store": "stor",
	"øvste": "øverste", "skreiv": "skrev", "sein": "sen",
	"høgreklikk": "høyreklikk", "klikk": "klikk",
}

var bokmalKeys = func() []string {
	keys := make([]string, 0, len(toBokmal))
	for k := range toBokmal {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	return keys
}()

var trCache = map[string]string{}

func isLetter(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' }

// tr gives the text in the chosen language.
func tr(s string) string {
	if !bokmal || s == "" {
		return s
	}
	if v, ok := trCache[s]; ok {
		return v
	}
	low := strings.ToLower(s)
	var out strings.Builder
	prev := rune(' ')
	for i := 0; i < len(s); {
		if !isLetter(prev) {
			matched := false
			for _, k := range bokmalKeys {
				if !strings.HasPrefix(low[i:], k) {
					continue
				}
				// lower-casing keeps byte lengths for these letters
				if next, _ := utf8.DecodeRuneInString(s[i+len(k):]); i+len(k) < len(s) && isLetter(next) {
					if last, _ := utf8.DecodeLastRuneInString(k); isLetter(last) {
						continue
					}
				}
				v := toBokmal[k]
				if first, _ := utf8.DecodeRuneInString(s[i:]); unicode.IsUpper(first) {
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
	trCache[s] = v
	return v
}

// langButton switches between nynorsk and bokmål on the home screen.
func (g *Game) langButton() button {
	label := "Nynorsk"
	if bokmal {
		label = "Bokmål"
	}
	w := g.textWidth(label, 22) + 2*pad
	if touch {
		s := g.starChipRect(header(false).stars)
		return button{rect: rl.NewRectangle(s.X-pad-w, s.Y, w, s.Height), label: label, size: 22,
			corners: corners{small, small, small, small}, onPanel: true}
	}
	return button{rect: rl.NewRectangle(ScreenWidth-margin-w, 100, w, 44), label: label, size: 22}
}

func (g *Game) toggleLang() {
	bokmal = !bokmal
	g.progress.Lang = "nynorsk"
	if bokmal {
		g.progress.Lang = "bokmål"
	}
	g.progress.save()
}
