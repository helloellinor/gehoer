package localization

// englishAlone are the words turned only where they are the whole text: they
// are English words too, and in the list below «No cards yet» would become
// «Now cards yet».
var englishAlone = map[string]string{
	"no":    "now",
	"spelt": "played",
}

// toEnglish maps nynorsk to English, as toBokmal does to bokmål: keys
// lower case, longer keys first, whole words only, a capital first
// letter kept. English is not nynorsk word for word, so whole lines
// stand here first; the single words after them make the names of
// intervals, chords and scales, and the lines built with numbers.
var toEnglish = map[string]string{
	// the home screen and the menus
	"fri øving":                 "free practice",
	"gjentaking":                "review",
	"repetisjon":                "review",
	"samling":                   "collection",
	"tal":                       "stats",
	"yting":                     "performance",
	"innstillingar":             "settings",
	"språk":                     "language",
	"stemme":                    "voice",
	"risting":                   "vibration",
	"påminning":                 "reminder",
	"tangentnamn":               "key names",
	"konto":                     "account",
	"versjon":                   "version",
	"ny versjon":                "new version",
	"hentar …":                  "fetching …",
	"på":                        "on",
	"av":                        "off",
	"heim":                      "home",
	"attende":                   "back",
	"neste":                     "next",
	"pause":                     "pause",
	"lytt":                      "listen",
	"mellomrom":                 "space",
	"medaljene dine.":           "your medals.",
	"det du forvekslar oftast.": "what you mix up most.",
	"det du har lært, att før du gløymer det.": "what you have " +
		"learned, again before you forget it.",
	"alle intervalla utan ende. vel sjølv retning og kva intervall " +
		"som er med.": "all the intervals, without end. Choose the " +
		"direction and which intervals are in.",
	"alle naboane utan ende, i fleire toneartar.": "all the " +
		"neighbours, without end, in several keys.",
	"leksjonar":               "lessons",
	"rytme":                   "rhythm",
	"les: c, g og f":          "read: C, G and F",
	"les: dur og parallellar": "read: major and relatives",
	"les: fleire toneartar":   "read: several keys",
	"éi hand":                 "one hand",
	"to hender":               "two hands",
	"slaget og delingane av det, lange notar, pausar og bogar.": "the " +
		"beat and its divisions, long notes, rests and ties.",
	"båe hender: saman, annankvar og kvar sin rytme.": "both hands: " +
		"together, by turns and a rhythm each.",
	"høyr ein rytme, slå han inn og lær å lesa han.": "hear a " +
		"rhythm, tap it back and learn to read it.",
	"les og slå taktar utan ende, med alt i.": "read and tap " +
		"bars without end, with everything in.",
	"ta og ta-ka":  "ta and ta-ka",
	"tredelt takt": "triple meter",
	"sekstendelar": "sixteenths",
	"lange notar":  "long notes",
	"pausar":       "rests",
	"bindebogar":   "ties",
	"slaget og dei to halvdelane av det.": "the beat and its " +
		"two halves.",
	"slaget delt i tre: ta-ka-da.":      "the beat in three: ta-ka-da.",
	"slaget delt på fire: ta-ka-ta-ka.": "the beat in four: ta-ka-ta-ka.",
	"tonar som varer over fleire slag: ta-a.": "tones that last " +
		"over several beats: ta-a.",
	"slag der det er stilt.": "beats of silence.",
	"to notar bundne saman til éin lang tone.": "two notes tied " +
		"into one long tone.",
	"høyr og slå":       "hear and tap",
	"med stavingar":     "with syllables",
	"les med stavingar": "read with syllables",
	"les og slå":        "read and tap",
	"saman":             "together",
	"tonestige":         "tone ladder",
	"prosent":           "percent",
	"annankvar":         "by turns",
	"puls og rytme":     "pulse and rhythm",
	"to rytmar":         "two rhythms",
	"to mot tre":        "two against three",
	"båe hender slår same rytmen.": "both hands tap the same " +
		"rhythm.",
	"éi hand på slaget, hi midt imillom.": "one hand on the beat, " +
		"the other half way between.",
	"éi hand held slaget, hi slår rytmen.": "one hand keeps the " +
		"beat, the other taps the rhythm.",
	"kvar hand sin eigen rytme.": "each hand its own rhythm.",
	"tri slag i éi hand mot to i hi.": "three strokes in one hand " +
		"against two in the other.",
	"venstre":  "left",
	"høgre":    "right",
	"slå":      "tap",
	"høyr att": "hear again",
	"ferdig":   "done",
	"ingen kort enno. ta ein leksjon først.": "no cards yet. " +
		"Take a lesson first.",
	"ingen kort enno":          "no cards yet",
	"ingenting no. neste kort": "nothing now. Next card",
	"kort er klare no":         "cards are ready now",
	"neste kort er klart":      "next card is ready",
	"kvart intervall, kvar akkord og kvar skala du møter i ein " +
		"leksjon, blir eit kort her.": "every interval, chord and " +
		"scale you meet in a lesson becomes a card here.",
	"om 1 minutt":                "in 1 minute",
	"om 1 time":                  "in 1 hour",
	"om":                         "in",
	"minutt":                     "minutes",
	"timar":                      "hours",
	"dagar":                      "days",
	"det er tid for gjentaking.": "it's time for review.",

	// a round and its end
	"ferdig for no.":       "done for now.",
	"ferdig for no":        "done for now",
	"hald fram":            "continue",
	"hopp over bonus":      "skip bonus",
	"sjå resultatet":       "see the result",
	"spel om att":          "play again",
	"spel":                 "play",
	"ein gong til":         "once more",
	"lengste kombo":        "longest combo",
	"nivå":                 "level",
	"nytt:":                "new:",
	"grunntonen?":          "the root?",
	"du svara:":            "you answered:",
	"rett:":                "correct:",
	"leksjonen er greidd.": "lesson passed.",
	"neste leksjon":        "next lesson",
	"kort att":             "cards left",
	"berre":                "only",
	"unna":                 "away",
	"du treng":             "you need",
	"rekord":               "record",
	"ny":                   "new",
	"leksjon":              "lesson",
	"kort":                 "cards",

	// the statistics
	"ingen svar enno.":          "no answers yet.",
	"rette per intervall":       "right per interval",
	"forvekslingar":             "mix-ups",
	"svar dei siste 14 dagane":  "answers, the last 14 days",
	"svar dei siste 6 månadene": "answers, the last 6 months",
	"dagar på rad":              "days in a row",
	"svara":                     "answered",
	"i dag":                     "today",
	"svar":                      "answers",
	"rette":                     "right",
	"stjerner":                  "stars",
	"stjerne":                   "star",
	"feil":                      "wrong",

	// medals and ranks
	"bronse":    "bronze",
	"sølv":      "silver",
	"gull":      "gold",
	"nybyrjar":  "Beginner",
	"lærling":   "Apprentice",
	"spelemann": "Fiddler",
	"musikant":  "Musician",
	"kantor":    "Cantor",
	"virtuos":   "Virtuoso",
	"meister":   "Master",

	// what the voice says, and the short words on the screen
	"bra":                   "good",
	"fint":                  "nice",
	"flott":                 "great",
	"knallbra":              "awesome",
	"rått":                  "wicked",
	"godt høyrt":            "good ear",
	"kjapp deg!":            "hurry up!",
	"ikkje sant?":           "right?",
	"ikkjesant?":            "right?",
	"høyr skilnaden":        "hear the difference",
	"kombo broten":          "combo broken",
	"oj! kombo broten!":     "oops! Combo broken!",
	"oi! der rauk komboen.": "oh! There goes the combo.",
	"sånn, ja":              "that's it",
	"sånnja":                "that's it",
	"der satt den":          "nailed it",
	"akkurat":               "exactly",
	"strålande":             "brilliant",
	"ikkje stopp no.":       "don't stop now.",
	"du høyrer alt.":        "you hear everything.",
	"fem på rad!":           "five in a row!",
	"fantastisk":            "fantastic",
	"meir!":                 "more!",
	"sju på rad.":           "seven in a row.",
	"du er i flyt.":         "you're in the flow.",
	"utruleg":               "incredible",
	"du er rå.":             "you're a beast.",
	"kven er du?":           "who are you?",
	"ny rekord":             "new record",
	"å, du er god. klarar du meir?": "oh, you're good. " +
		"Can you do more?",
	"kor høgt kan du gå?":        "how high can you go?",
	"sjå på deg.":                "look at you.",
	"ein gong til?":              "one more time?",
	"kom igjen. eg veit du vil.": "come on. I know you want to.",
	"ein runde til?":             "another round?",
	"prøv igjen. du er nær.":     "try again. You're close.",
	"godt forsøk":                "good try",
	"men du kan betre enn det.":  "but you can do better than that.",
	"nesten. ein gong til.":      "almost. Once more.",
	"neste blir betre.":          "the next one will be better.",
	"godt jobba, du.":            "well done, you.",
	"greidd! vidare til neste.":  "passed! On to the next.",
	"dobbel poeng.":              "double points.",
	"dobbelt opp.":               "double up.",
	"du er elektrisk":            "you're electric",
	"du er smart":                "you're smart",
	"trippel":                    "triple",
	"tredobbelt":                 "treble",
	"ny medalje":                 "new medal",
	"medalje":                    "medal",
	"rekordjakt":                 "record hunt",
	"rekorden er rett framfor deg.": "the record is right in " +
		"front of you.",
	"rekorden er nær. ikkje gje deg no.": "the record is close. " +
		"Don't give up now.",
	// the start alone, said before a name with a comma
	"rekorden er rett framfor deg": "the record is right in front " +
		"of you",
	"rekorden er nær": "the record is close",
	"ny dag på rad, ikkje bryt rekkja no.": "another day in a " +
		"row, don't break the streak now.",
	"ein dag til på rad, godt.": "one more day in a row, good.",
	"ny dag":                    "new day",
	"dagens mål":                "today's goal",
	"dagens mål er nådd, men du stoppar vel ikkje no?": "today's " +
		"goal is reached, but you're not stopping now, are you?",
	"dagens mål er nådd, litt til?": "today's goal is reached, " +
		"a little more?",
	"no blir det spanande.": "now it gets exciting.",
	"du er på veg.":         "you're on your way.",
	"høyr godt etter no.":   "listen closely now.",
	"dette klarar du.":      "you can do this.",
	"nytt intervall.":       "new interval.",
	"lytt godt.":            "listen well.",
	"gratulerer.":           "congratulations.",
	"no er du":              "you are now",
	"det kler deg.":         "it suits you.",
	"det var ein":           "it was a",

	// the programs and their lessons
	"intervalla i f-nøkkel, to oktavar lågare: frå kvint og oktav " +
		"til alle tolv.": "the intervals in bass clef, two octaves " +
		"lower: from fifth and octave to all twelve.",
	"frå kvint og oktav til alle tolv intervalla, oppover, nedover " +
		"og i samklang.": "from fifth and octave to all twelve " +
		"intervals, ascending, descending and harmonic.",
	"treklangar først, så sus-akkordar og firklangar. brotne " +
		"akkordar før samklang.": "triads first, then sus chords " +
		"and seventh chords. Broken chords before block chords.",
	"dur og dei tre mollskalaene, pentatone skalaer og " +
		"kyrkjetoneartane.": "major and the three minor scales, " +
		"pentatonic scales and the church modes.",
	"ein kadens set tonearten, så kjem éin tone: kva trinn er " +
		"han?": "a cadence sets the key, then one tone comes: " +
		"which degree is it?",
	"ein kadens set tonearten, så kjem ein kadens i ein " +
		"nabotoneart: kva for ein?": "a cadence sets the key, then " +
		"a cadence in a neighbouring key: which one?",
	"tonetrinn i ein toneart, og nabotoneartane i " +
		"kvintsirkelen.": "degrees of a key, and the neighbouring " +
		"keys on the circle of fifths.",
	"frå kvint og oktav til alle tolv intervalla, i g- og " +
		"f-nøkkel.": "from fifth and octave to all twelve " +
		"intervals, in treble and bass clef.",
	"g og f: eitt steg kvar veg":       "G and F: one step each way",
	"c og parallellen a-moll":          "C and its relative, A minor",
	"g, f og a-moll":                   "G, F and A minor",
	"mollnaboane a, e og d":            "the minor neighbours A, E and D",
	"alle naboane til c":               "all the neighbours of C",
	"naboane i fleire toneartar":       "the neighbours in more keys",
	"kvintsirkel":                      "circle of fifths",
	"toneartar":                        "keys",
	"g-nøkkel":                         "treble clef",
	"f-nøkkel":                         "bass clef",
	"tritonus mellom kvart og kvint":   "tritone between fourth and fifth",
	"alle intervall i samklang":        "all intervals harmonic",
	"dur og moll, broten akkord":       "major and minor, broken chord",
	"dur og moll, samklang":            "major and minor, block chord",
	"dei fire treklangane i omvending": "the four triads inverted",
	"dei fire treklangane":             "the four triads",
	"sus4 og sus2 mot dur":             "sus4 and sus2 against major",
	"treklangar og sus-akkordar":       "triads and sus chords",
	"dei fem firklangane":              "the five seventh chords",
	"dur og moll i omvending":          "major and minor inverted",
	"firklangar i omvending":           "seventh chords inverted",
	"dei tre mollskalaene":             "the three minor scales",
	"dur og dei tre mollskalaene":      "major and the three minor scales",
	"naturleg og harmonisk moll":       "natural and harmonic minor",
	"dei sju kyrkjetoneartane":         "the seven church modes",
	"alle sju i c-dur":                 "all seven in C major",
	"alle sju i fleire toneartar":      "all seven in several keys",
	"frå c til g":                      "from C to G",
	"g, a, h og c":                     "G, A, B and C",
	"rein kvint oppover":               "perfect fifth ascending",
	"alle":                             "all",
	"les:":                             "read:",
	"og":                               "and",
	"oppover":                          "ascending",
	"nedover":                          "descending",
	"samklang":                         "harmonic",
	"intervall":                        "intervals",
	"akkordar":                         "chords",
	"akkord":                           "chord",
	"skalaer":                          "scales",
	"skala":                            "scale",
	"tonetrinn":                        "scale degrees",

	// the names of intervals, chords and scales, word by word
	"vesle":          "minor",
	"stor":           "major",
	"store":          "major",
	"rein":           "perfect",
	"forminska":      "diminished",
	"forstørra":      "augmented",
	"halvforminska":  "half-diminished",
	"tritonus":       "tritone",
	"prim":           "unison",
	"sekund":         "second",
	"ters":           "third",
	"kvart":          "fourth",
	"kvint":          "fifth",
	"sekst":          "sixth",
	"septim":         "seventh",
	"oktav":          "octave",
	"sekundar":       "seconds",
	"tersar":         "thirds",
	"kvartar":        "fourths",
	"kvintar":        "fifths",
	"sekstar":        "sixths",
	"septimar":       "sevenths",
	"dur":            "major",
	"moll":           "minor",
	"moll7":          "min7",
	"h":              "B", // the tone, a degree's name: B in English
	"dominantseptim": "dominant seventh",
	"naturleg":       "natural",
	"harmonisk":      "harmonic",
	"melodisk":       "melodic",
	"dorisk":         "Dorian",
	"frygisk":        "Phrygian",
	"lydisk":         "Lydian",
	"miksolydisk":    "Mixolydian",
	"lokrisk":        "Locrian",
	"durpentaton":    "major pentatonic",
	"mollpentaton":   "minor pentatonic",

	// home cards, lessons and headings missed before (2026-12-13)
	"tonekjønn":     "major or minor",
	"begge nøklane": "both clefs",
	"opp til tre":   "up to three",
	"opp til fem":   "up to five",
	"dur mot moll på gehør, og dei sju tonetrinna.": "major against " +
		"minor by ear, and the seven scale degrees.",
	"forteikna til kvar toneart, og den parallelle mollen.": "the " +
		"key signature of every key, and its relative minor.",
	"halvt steg mot heilt steg på ein stige, før notelinja.": "half " +
		"step against whole step on a ladder, before the staff.",
	"høyr ein skala og svar om han går i dur eller moll.": "hear a " +
		"scale and answer whether it is major or minor.",
	"høyr ein treklang og svar dur eller moll, slik prøva spør.": "hear " +
		"a triad and answer major or minor, as the exam asks.",
	"sjå notane og bestem intervallet, så lyder det som fasit.": "read " +
		"the notes and name the interval; then it sounds " +
		"as the answer.",

	// the grade you rise to (reward.go, voicelines.go)
	"no fekk du ein": "now you got a",
	"2-ar":           "2", "3-ar": "3", "4-ar": "4",
	"5-ar": "5", "6-ar": "6",

	// the count of signs on the circle (signsLabel): «3 kryss», «2 b».
	// The flats stand one by one: «b» alone is a note name elsewhere.
	"ingen":   "none",
	"1 kryss": "1 sharp",
	"kryss":   "sharps",
	"1 b":     "1 flat", "2 b": "2 flats", "3 b": "3 flats",
	"4 b": "4 flats", "5 b": "5 flats", "6 b": "6 flats",
}
