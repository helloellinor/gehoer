package voice

import (
	"strings"

	"gehoer/internal/localization"
)

// How the French lines are written for the speech engine. Nobody reads
// these words: the file is left out of the list of texts (cmd/texts).

// frenchFall is the sentence a word is cut out of, falling, as «Det var ein
// | oktav.» is. In French the word that comes last is mostly the adjective,
// so it follows a noun it agrees with: «C'était une tierce | majeure.».
func frenchFall(w string) string {
	noun := "une quinte"
	switch w {
	case "triton":
		noun = "un"
	case "mineure", "majeure":
		noun = "une tierce"
	case "augmentée":
		noun = "une seconde"
	case "diminuée":
		noun = "une septième"
	}
	return "C’était " + noun + " | " + w + "."
}

// frenchSpoken writes out what the speech engine cannot read.
var frenchSpoken = strings.NewReplacer(string(localization.ThinSpace), " ",
	"’", "'", "Sus4", "Sus quatre", "Sus2", "Sus deux",
	"eur 7", "eur sept") // «Majeur 7.», «Mineur 7.»

// saidInFrench writes the names of the tones out, «Do#.» as «Do dièse.» and
// «Sib.» as «Si bémol.», and puts plain spaces and apostrophes in.
func saidInFrench(line string) string {
	core := strings.TrimRight(line, ".")
	for _, sign := range [][2]string{{"#", " dièse"}, {"b", " bémol"}} {
		tone, ok := strings.CutSuffix(core, sign[0])
		if ok && !strings.Contains(core, " ") {
			return tone + sign[1] + "."
		}
	}
	return frenchSpoken.Replace(line)
}
