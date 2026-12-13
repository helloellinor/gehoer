package game

// The game's texts: each as written in the code (nn), and as shown in
// bokmål (nb) and English (en). Change the nb and en lines here to
// rewrite a text. The nn line is the key: it must stay as the code has
// it, and nynorsk itself is rewritten where the code has the text.
// «?» marks an English text that looks unfinished. %d, %s and the like
// stand for a number or a word the game puts in; keep them.
//
// Made by cmd/texts, which keeps what is here and adds what is new:
//
//	go run ./cmd/texts -catalog > new.go
//	mv new.go internal/game/catalog_texts.go

var catalog = []wholeText{
	// ---- blitz.go ----

	{
		nn: "Nivå %d",
		nb: "Nivå %d",
		en: "Level %d",
	},

	// ?
	{
		nn: "komma ",
		nb: "komma ",
		en: "komma ",
	},

	// ?
	{
		nn: "Nivå-ord",
		nb: "Nivå-ord",
		en: "Nivå-ord",
	},

	{
		nn: "Nytt: ",
		nb: "Nytt: ",
		en: "New: ",
	},

	{
		nn: "Kjapp deg!",
		nb: "Kjapp deg!",
		en: "Hurry up!",
	},

	{
		nn: "Ein gong til",
		nb: "En gang til",
		en: "Once more",
	},

	{
		nn: "Ein gong til?",
		nb: "En gang til?",
		en: "One more time?",
	},

	{
		nn: "Godt forsøk!",
		nb: "Godt forsøk!",
		en: "Good try!",
	},

	{
		nn: "nivå",
		nb: "nivå",
		en: "level",
	},

	{
		nn: "lengste kombo",
		nb: "lengste kombo",
		en: "longest combo",
	},

	{
		nn: "Høyr skilnaden",
		nb: "Hør forskjellen",
		en: "Hear the difference",
	},

	// ---- cards.go ----

	{
		nn: "om 1 minutt",
		nb: "om 1 minutt",
		en: "in 1 minute",
	},

	{
		nn: "om %d minutt",
		nb: "om %d minutt",
		en: "in %d minutes",
	},

	{
		nn: "om %d timar",
		nb: "om %d timer",
		en: "in %d hours",
	},

	{
		nn: "om 1 time",
		nb: "om 1 time",
		en: "in 1 hour",
	},

	{
		nn: "om %d dagar",
		nb: "om %d dager",
		en: "in %d days",
	},

	// ---- circleoffifths.go ----

	{
		nn: "du svara: ",
		nb: "du svarte: ",
		en: "you answered: ",
	},

	{
		nn: "rett: ",
		nb: "riktig: ",
		en: "correct: ",
	},

	// ---- collection.go ----

	{
		nn: "Sølv",
		nb: "Sølv",
		en: "Silver",
	},

	{
		nn: "F-nøkkel",
		nb: "F-nøkkel",
		en: "Bass clef",
	},

	{
		nn: "Ny medalje!",
		nb: "Ny medalje!",
		en: "New medal!",
	},

	// ---- draw.go ----

	// ?
	{
		nn: "Bokmål",
		nb: "Bokmål",
		en: "Bokmål",
	},

	{
		nn: "På",
		nb: "På",
		en: "On",
	},

	{
		nn: "Fri øving",
		nb: "Fri øving",
		en: "Free practice",
	},

	{
		nn: "Spel om att",
		nb: "Spill igjen",
		en: "Play again",
	},

	{
		nn: "vesle ...",
		nb: "liten ...",
		en: "minor ...",
	},

	{
		nn: "Hald fram",
		nb: "Fortsett",
		en: "Continue",
	},

	{
		nn: "Sjå resultatet",
		nb: "Se resultatet",
		en: "See the result",
	},

	{
		nn: "Hopp over bonus",
		nb: "Hopp over bonus",
		en: "Skip bonus",
	},

	{
		nn: "Ingen kort enno",
		nb: "Ingen kort ennå",
		en: "No cards yet",
	},

	{
		nn: "Kvart intervall, kvar akkord og kvar skala du møter i ein leksjon, blir eit kort her.",
		nb: "Hvert intervall, hver akkord og hver skala du møter i en leksjon, blir et kort her.",
		en: "Every interval, chord and scale you meet in a lesson becomes a card here.",
	},

	{
		nn: "Ferdig for no",
		nb: "Ferdig for nå",
		en: "Done for now",
	},

	{
		nn: "%d av %d rette i denne økta.",
		nb: "%d av %d riktige i denne økten.",
		en: "%d of %d right this session.",
	},

	{
		nn: "Neste kort er klart ",
		nb: "Neste kort er klart ",
		en: "Next card is ready ",
	},

	// ---- exercise_mac.go ----

	{
		nn: "Strålande!",
		nb: "Strålende!",
		en: "Brilliant!",
	},

	// ---- fonts.go ----

	// ?
	{
		nn: "ehør",
		nb: "ehør",
		en: "ehør",
	},

	// ?
	{
		nn: "heim.logo.ståande",
		nb: "hjem.logo.ståande",
		en: "home.logo.ståande",
	},

	// ?
	{
		nn: "Gehør",
		nb: "Gehør",
		en: "Gehør",
	},

	// ---- game.go ----

	{
		nn: "Ikkje sant?",
		nb: "Ikke sant?",
		en: "Right?",
	},

	// ?
	{
		nn: "fall2 ",
		nb: "fall2 ",
		en: "fall2 ",
	},

	// ---- habit.go ----

	{
		nn: "Ny dag",
		nb: "Ny dag",
		en: "New day",
	},

	{
		nn: "Dagens mål!",
		nb: "Dagens mål!",
		en: "Today's goal!",
	},

	// ---- home.go ----

	// ?
	{
		nn: "heim.notelinjer.marg.ståande",
		nb: "hjem.notelinjer.marg.ståande",
		en: "home.notelinjer.marg.ståande",
	},

	// ?
	{
		nn: "heim.logo.ned.ståande",
		nb: "hjem.logo.ned.ståande",
		en: "home.logo.ned.ståande",
	},

	{
		nn: "Det du har lært, att før du gløymer det.",
		nb: "Det du har lært, igjen før du glemmer det.",
		en: "What you have learned, again before you forget it.",
	},

	{
		nn: "Ingen kort enno. Ta ein leksjon først.",
		nb: "Ingen kort ennå. Ta en leksjon først.",
		en: "No cards yet. Take a lesson first.",
	},

	{
		nn: "Ingenting no. Neste kort ",
		nb: "Ingenting nå. Neste kort ",
		en: "Nothing now. Next card ",
	},

	{
		nn: "%d kort er klare no",
		nb: "%d kort er klare nå",
		en: "%d cards are ready now",
	},

	{
		nn: "Medaljene dine.",
		nb: "Medaljene dine.",
		en: "Your medals.",
	},

	{
		nn: "Det du forvekslar oftast.",
		nb: "Det du forveksler oftest.",
		en: "What you mix up most.",
	},

	// ---- juice.go ----

	{
		nn: "Ny rekord!",
		nb: "Ny rekord!",
		en: "New record!",
	},

	{
		nn: "No fekk du ein %d-ar!",
		nb: "Nå fekk du en %d-ar!",
		en: "Now you got a %d-ar!",
	},

	{
		nn: "Du er elektrisk!",
		nb: "Du er elektrisk!",
		en: "You're electric!",
	},

	{
		nn: "Rått!",
		nb: "Rått!",
		en: "Wicked!",
	},

	// ?
	{
		nn: "rim ",
		nb: "rim ",
		en: "rim ",
	},

	{
		nn: "Kombo broten",
		nb: "Kombo brutt",
		en: "Combo broken",
	},

	{
		nn: "Sånn, ja!",
		nb: "Sånn, ja!",
		en: "That's it!",
	},

	{
		nn: "rein kvart",
		nb: "ren kvart",
		en: "perfect fourth",
	},

	{
		nn: "Du er smart",
		nb: "Du er smart",
		en: "You're smart",
	},

	{
		nn: "vesle sekst",
		nb: "liten sekst",
		en: "minor sixth",
	},

	// ?
	{
		nn: "Dine evner veks",
		nb: "Dine evner veks",
		en: "Dine evner veks",
	},

	{
		nn: "stor sekst",
		nb: "stor sekst",
		en: "major sixth",
	},

	{
		nn: "rein kvint",
		nb: "ren kvint",
		en: "perfect fifth",
	},

	{
		nn: "stor septim",
		nb: "stor septim",
		en: "major seventh",
	},

	// ---- keysignatures.go ----

	// ?
	{
		nn: " kryss",
		nb: " kryss",
		en: " kryss",
	},

	// ?
	{
		nn: "Faste forteikn",
		nb: "Faste forteikn",
		en: "Faste forteikn",
	},

	// ---- mac.go ----

	// ?
	{
		nn: "mac.piano.høgd",
		nb: "mac.piano.høgd",
		en: "mac.piano.høgd",
	},

	// ---- metalface.go ----

	// ?
	{
		nn: "Børsta",
		nb: "Børsta",
		en: "Børsta",
	},

	// ---- newversion.go ----

	{
		nn: "Ny versjon",
		nb: "Ny versjon",
		en: "New version",
	},

	{
		nn: "Hentar …",
		nb: "Hentar …",
		en: "Fetching …",
	},

	// ---- programs.go ----

	{
		nn: "forstørra sekund",
		nb: "forstørret sekund",
		en: "augmented second",
	},

	{
		nn: "forminska ters",
		nb: "forminsket ters",
		en: "diminished third",
	},

	{
		nn: "forstørra ters",
		nb: "forstørret ters",
		en: "augmented third",
	},

	{
		nn: "forminska kvart",
		nb: "forminsket kvart",
		en: "diminished fourth",
	},

	{
		nn: "forstørra kvart",
		nb: "forstørret kvart",
		en: "augmented fourth",
	},

	{
		nn: "forminska kvint",
		nb: "forminsket kvint",
		en: "diminished fifth",
	},

	{
		nn: "forstørra kvint",
		nb: "forstørret kvint",
		en: "augmented fifth",
	},

	{
		nn: "forminska sekst",
		nb: "forminsket sekst",
		en: "diminished sixth",
	},

	{
		nn: "forstørra sekst",
		nb: "forstørret sekst",
		en: "augmented sixth",
	},

	{
		nn: "forminska septim",
		nb: "forminsket septim",
		en: "diminished seventh",
	},

	{
		nn: "forminska oktav",
		nb: "forminsket oktav",
		en: "diminished octave",
	},

	{
		nn: "forstørra",
		nb: "forstørret",
		en: "augmented",
	},

	{
		nn: "naturleg moll",
		nb: "naturlig moll",
		en: "natural minor",
	},

	{
		nn: "harmonisk moll",
		nb: "harmonisk moll",
		en: "harmonic minor",
	},

	{
		nn: "melodisk moll",
		nb: "melodisk moll",
		en: "melodic minor",
	},

	{
		nn: "Frå kvint og oktav til alle tolv intervalla, i G- og F-nøkkel.",
		nb: "Fra kvint og oktav til alle tolv intervallene, i G- og F-nøkkel.",
		en: "From fifth and octave to all twelve intervals, in treble and bass clef.",
	},

	{
		nn: "G-nøkkel",
		nb: "G-nøkkel",
		en: "Treble clef",
	},

	// ?
	{
		nn: "Les utan lyd",
		nb: "Les uten lyd",
		en: "Les utan lyd",
	},

	{
		nn: "Tonekjønn",
		nb: "Tonekjønn",
		en: "Major or minor",
	},

	{
		nn: "Dur mot moll på gehør, og dei sju tonetrinna.",
		nb: "Dur mot moll på gehør, og de sju tonetrinna.",
		en: "Major against minor by ear, and the seven scale degrees.",
	},

	{
		nn: "Frå kvint og oktav til alle tolv intervalla, oppover, nedover og i samklang.",
		nb: "Fra kvint og oktav til alle tolv intervallene, oppover, nedover og i samklang.",
		en: "From fifth and octave to all twelve intervals, ascending, descending and harmonic.",
	},

	{
		nn: "Rein kvint og rein oktav",
		nb: "Ren kvint og ren oktav",
		en: "Perfect fifth and perfect octave",
	},

	{
		nn: "Stor ters og rein kvint",
		nb: "Stor ters og ren kvint",
		en: "Major third and perfect fifth",
	},

	{
		nn: "Rein kvart og rein kvint",
		nb: "Ren kvart og ren kvint",
		en: "Perfect fourth and perfect fifth",
	},

	{
		nn: "Kvart, kvint og oktav",
		nb: "Kvart, kvint og oktav",
		en: "Fourth, fifth and octave",
	},

	{
		nn: "Ters, kvart, kvint og oktav",
		nb: "Ters, kvart, kvint og oktav",
		en: "Third, fourth, fifth and octave",
	},

	{
		nn: "Vesle og store ters",
		nb: "Liten og stor ters",
		en: "Minor and major third",
	},

	{
		nn: "Vesle og store sekund",
		nb: "Liten og stor sekund",
		en: "Minor and major second",
	},

	{
		nn: "Sekundar og tersar",
		nb: "Sekunder og terser",
		en: "Seconds and thirds",
	},

	{
		nn: "Tritonus mellom kvart og kvint",
		nb: "Tritonus mellom kvart og kvint",
		en: "Tritone between fourth and fifth",
	},

	{
		nn: "Vesle og store sekst",
		nb: "Liten og stor sekst",
		en: "Minor and major sixth",
	},

	{
		nn: "Vesle og store septim",
		nb: "Liten og stor septim",
		en: "Minor and major seventh",
	},

	{
		nn: "Sekstar og septimar",
		nb: "Sekster og septimer",
		en: "Sixths and sevenths",
	},

	{
		nn: "Alle intervall oppover",
		nb: "Alle intervall oppover",
		en: "All intervals ascending",
	},

	{
		nn: "Alle intervall nedover",
		nb: "Alle intervall nedover",
		en: "All intervals descending",
	},

	{
		nn: "Alle intervall i samklang",
		nb: "Alle intervall i samklang",
		en: "All intervals harmonic",
	},

	{
		nn: "Les: sekundar og tersar",
		nb: "Les: sekunder og terser",
		en: "Read: seconds and thirds",
	},

	{
		nn: "Les: tersar og kvartar",
		nb: "Les: terser og kvartar",
		en: "Read: thirds and fourths",
	},

	{
		nn: "Les: kvartar og kvintar",
		nb: "Les: kvartar og kvintar",
		en: "Read: fourths and fifths",
	},

	{
		nn: "Les: sekstar og septimar",
		nb: "Les: sekster og septimer",
		en: "Read: sixths and sevenths",
	},

	{
		nn: "Les: septimar og oktav",
		nb: "Les: septimer og oktav",
		en: "Read: sevenths and octave",
	},

	{
		nn: "Les: alle forstørra og forminska",
		nb: "Les: alle forstørret og forminsket",
		en: "Read: all augmented and diminished",
	},

	{
		nn: "Intervalla i F-nøkkel, to oktavar lågare: frå kvint og oktav til alle tolv.",
		nb: "Intervallene i F-nøkkel, to oktavar lågare: fra kvint og oktav til alle tolv.",
		en: "The intervals in bass clef, two octaves lower: from fifth and octave to all twelve.",
	},

	{
		nn: "Halvt steg mot heilt steg på ein stige, før notelinja.",
		nb: "Halvt steg mot helt steg på en stige, før notelinja.",
		en: "Half step against whole step on a ladder, before the staff.",
	},

	{
		nn: "Begge nøklane",
		nb: "Begge nøklane",
		en: "Both clefs",
	},

	{
		nn: "Sjå notane og bestem intervallet, så lyder det som fasit.",
		nb: "Se notane og bestem intervallet, så lyder det som fasit.",
		en: "Read the notes and name the interval; then it sounds as the answer.",
	},

	{
		nn: "Kvartar og kvintar",
		nb: "Kvartar og kvintar",
		en: "Fourths and fifths",
	},

	{
		nn: "Alle intervall",
		nb: "Alle intervall",
		en: "All intervals",
	},

	{
		nn: "Treklangar først, så sus-akkordar og firklangar. Brotne akkordar før samklang.",
		nb: "Treklanger først, så sus-akkorder og firklanger. Brutte akkorder før samklang.",
		en: "Triads first, then sus chords and seventh chords. Broken chords before block chords.",
	},

	{
		nn: "Dur og moll, broten akkord",
		nb: "Dur og moll, brutt akkord",
		en: "Major and minor, broken chord",
	},

	{
		nn: "Dur og moll, samklang",
		nb: "Dur og moll, samklang",
		en: "Major and minor, block chord",
	},

	{
		nn: "Dur, moll og forminska",
		nb: "Dur, moll og forminsket",
		en: "Major, minor and diminished",
	},

	{
		nn: "Dur, moll og forstørra",
		nb: "Dur, moll og forstørret",
		en: "Major, minor and augmented",
	},

	{
		nn: "Dei fire treklangane",
		nb: "De fire treklangene",
		en: "The four triads",
	},

	{
		nn: "Sus4 og sus2 mot dur",
		nb: "Sus4 og sus2 mot dur",
		en: "Sus4 and sus2 against major",
	},

	{
		nn: "Treklangar og sus-akkordar",
		nb: "Treklanger og sus-akkorder",
		en: "Triads and sus chords",
	},

	{
		nn: "Dur og dominantseptim",
		nb: "Dur og dominantseptim",
		en: "Major and dominant seventh",
	},

	{
		nn: "Dominantseptim og maj7",
		nb: "Dominantseptim og maj7",
		en: "Dominant seventh and maj7",
	},

	{
		nn: "Moll7, dominantseptim og maj7",
		nb: "Moll7, dominantseptim og maj7",
		en: "Min7, dominant seventh and maj7",
	},

	{
		nn: "Halvforminska og forminska septim",
		nb: "Halvforminsket og forminsket septim",
		en: "Half-diminished and diminished seventh",
	},

	{
		nn: "Dei fem firklangane",
		nb: "De fem firklangene",
		en: "The five seventh chords",
	},

	{
		nn: "Alle akkordar",
		nb: "Alle akkorder",
		en: "All chords",
	},

	{
		nn: "Dur og moll i omvending",
		nb: "Dur og moll i omvending",
		en: "Major and minor inverted",
	},

	{
		nn: "Dei fire treklangane i omvending",
		nb: "De fire treklangene i omvending",
		en: "The four triads inverted",
	},

	{
		nn: "Firklangar i omvending",
		nb: "Firklanger i omvending",
		en: "Seventh chords inverted",
	},

	{
		nn: "Dur og dei tre mollskalaene, pentatone skalaer og kyrkjetoneartane.",
		nb: "Dur og de tre mollskalaene, pentatone skalaer og kirketoneartene.",
		en: "Major and the three minor scales, pentatonic scales and the church modes.",
	},

	{
		nn: "Dur og naturleg moll",
		nb: "Dur og naturlig moll",
		en: "Major and natural minor",
	},

	{
		nn: "Naturleg og harmonisk moll",
		nb: "Naturlig og harmonisk moll",
		en: "Natural and harmonic minor",
	},

	{
		nn: "Dei tre mollskalaene",
		nb: "De tre mollskalaene",
		en: "The three minor scales",
	},

	{
		nn: "Dur og dei tre mollskalaene",
		nb: "Dur og de tre mollskalaene",
		en: "Major and the three minor scales",
	},

	{
		nn: "Durpentaton og mollpentaton",
		nb: "Durpentaton og mollpentaton",
		en: "Major pentatonic and minor pentatonic",
	},

	{
		nn: "Dur, lydisk og miksolydisk",
		nb: "Dur, lydisk og miksolydisk",
		en: "Major, Lydian and Mixolydian",
	},

	{
		nn: "Naturleg moll, dorisk og frygisk",
		nb: "Naturlig moll, dorisk og frygisk",
		en: "Natural minor, Dorian and Phrygian",
	},

	{
		nn: "Dei sju kyrkjetoneartane",
		nb: "De sju kirketoneartene",
		en: "The seven church modes",
	},

	{
		nn: "Alle skalaer oppover",
		nb: "Alle skalaer oppover",
		en: "All scales ascending",
	},

	{
		nn: "Alle skalaer nedover",
		nb: "Alle skalaer nedover",
		en: "All scales descending",
	},

	{
		nn: "Forteikna til kvar toneart, og den parallelle mollen.",
		nb: "Forteikna til hver toneart, og den parallelle mollen.",
		en: "The key signature of every key, and its relative minor.",
	},

	// ?
	{
		nn: "Inga eller eitt forteikn",
		nb: "Inga eller eitt forteikn",
		en: "Inga eller eitt forteikn",
	},

	{
		nn: "Opp til tre",
		nb: "Opp til tre",
		en: "Up to three",
	},

	{
		nn: "Opp til fem",
		nb: "Opp til fem",
		en: "Up to five",
	},

	{
		nn: "Alle toneartane",
		nb: "Alle toneartane",
		en: "All toneartane",
	},

	{
		nn: "Høyr ein skala og svar om han går i dur eller moll.",
		nb: "Hør en skala og svar om han går i dur eller moll.",
		en: "Hear a scale and answer whether it is major or minor.",
	},

	{
		nn: "Dur og harmonisk moll",
		nb: "Dur og harmonisk moll",
		en: "Major and harmonic minor",
	},

	{
		nn: "Dur og melodisk moll",
		nb: "Dur og melodisk moll",
		en: "Major and melodic minor",
	},

	{
		nn: "Høyr ein treklang og svar dur eller moll, slik prøva spør.",
		nb: "Hør en treklang og svar dur eller moll, slik prøva spør.",
		en: "Hear a triad and answer major or minor, as the exam asks.",
	},

	{
		nn: "Dur og moll i samklang",
		nb: "Dur og moll i samklang",
		en: "Major and minor i harmonic",
	},

	{
		nn: "Dur og moll, brotne",
		nb: "Dur og moll, brotne",
		en: "Major and minor, brotne",
	},

	{
		nn: "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
		nb: "En kadens set tonearten, så kommer éin tone: hva trinn er han?",
		en: "A cadence sets the key, then one tone comes: which degree is it?",
	},

	{
		nn: "C, E og G",
		nb: "C, E og G",
		en: "C, E and G",
	},

	{
		nn: "C, F og G",
		nb: "C, F og G",
		en: "C, F and G",
	},

	{
		nn: "C, D og E",
		nb: "C, D og E",
		en: "C, D and E",
	},

	{
		nn: "Frå C til G",
		nb: "Fra C til G",
		en: "From C to G",
	},

	{
		nn: "G, A, H og C",
		nb: "G, A, H og C",
		en: "G, A, B and C",
	},

	{
		nn: "Alle sju i C-dur",
		nb: "Alle sju i C-dur",
		en: "All seven in C major",
	},

	{
		nn: "Alle sju i fleire toneartar",
		nb: "Alle sju i fleire toneartar",
		en: "All seven in several keys",
	},

	{
		nn: "Ein kadens set tonearten, så kjem ein kadens i ein nabotoneart: kva for ein?",
		nb: "En kadens set tonearten, så kommer en kadens i en nabotoneart: hva for en?",
		en: "A cadence sets the key, then a cadence in a neighbouring key: which one?",
	},

	{
		nn: "G og F: eitt steg kvar veg",
		nb: "G og F: eitt steg hver vei",
		en: "G and F: one step each way",
	},

	{
		nn: "Les: C, G og F",
		nb: "Les: C, G og F",
		en: "Read: C, G and F",
	},

	{
		nn: "C og parallellen a-moll",
		nb: "C og parallellen a-moll",
		en: "C and its relative, A minor",
	},

	{
		nn: "G, F og a-moll",
		nb: "G, F og a-moll",
		en: "G, F and A minor",
	},

	{
		nn: "Les: dur og parallellar",
		nb: "Les: dur og parallellar",
		en: "Read: major and relatives",
	},

	{
		nn: "Mollnaboane a, e og d",
		nb: "Mollnaboane a, e og d",
		en: "The minor neighbours A, E and D",
	},

	{
		nn: "Alle naboane til C",
		nb: "Alle naboane til C",
		en: "All the neighbours of C",
	},

	{
		nn: "Les: fleire toneartar",
		nb: "Les: fleire toneartar",
		en: "Read: several keys",
	},

	{
		nn: "Naboane i fleire toneartar",
		nb: "Naboane i fleire toneartar",
		en: "The neighbours in more keys",
	},

	{
		nn: "Alle intervalla utan ende. Vel sjølv retning og kva intervall som er med.",
		nb: "Alle intervallene uten ende. Vel selv retning og hvilke intervaller som er med.",
		en: "All the intervals, without end. Choose the direction and which intervals are in.",
	},

	// ?
	{
		nn: "Alle akkordane utan ende. Vel sjølv kva som er med.",
		nb: "Alle akkordane uten ende. Vel selv hva som er med.",
		en: "All akkordane utan ende. Vel sjølv kva som er med.",
	},

	// ?
	{
		nn: "Alle skalaene utan ende. Vel sjølv kva som er med.",
		nb: "Alle skalaene uten ende. Vel selv hva som er med.",
		en: "All skalaene utan ende. Vel sjølv kva som er med.",
	},

	{
		nn: "Alle sju trinna utan ende, i fleire toneartar.",
		nb: "Alle sju trinna uten ende, i fleire toneartar.",
		en: "All sju trinna utan ende, i fleire keys.",
	},

	{
		nn: "Alle naboane utan ende, i fleire toneartar.",
		nb: "Alle naboane uten ende, i fleire toneartar.",
		en: "All the neighbours, without end, in several keys.",
	},

	// ---- rank.go ----

	{
		nn: "Lærling",
		nb: "Lærling",
		en: "Apprentice",
	},

	// ---- reminder.go ----

	{
		nn: "Det er tid for gjentaking.",
		nb: "Det er tid for gjentagelse.",
		en: "It's time for review.",
	},

	// ---- rhythm.go ----

	{
		nn: "Ta og ta-ka",
		nb: "Ta og ta-ka",
		en: "Ta and ta-ka",
	},

	{
		nn: "Slaget og dei to halvdelane av det.",
		nb: "Slaget og de to halvdelane av det.",
		en: "The beat and its two halves.",
	},

	{
		nn: "Tredelt takt",
		nb: "Tredelt takt",
		en: "Triple meter",
	},

	{
		nn: "Slaget delt i tre: ta-ka-da.",
		nb: "Slaget delt i tre: ta-ka-da.",
		en: "The beat in three: ta-ka-da.",
	},

	{
		nn: "Slaget delt i fire: ti-ki-ti-ki.",
		nb: "Slaget delt i fire: ti-ki-ti-ki.",
		en: "The beat in four: ti-ki-ti-ki.",
	},

	{
		nn: "Lange notar",
		nb: "Lange notar",
		en: "Long notes",
	},

	{
		nn: "Tonar som varer over fleire slag: ta-a.",
		nb: "Tonar som varer over fleire slag: ta-a.",
		en: "Tones that last over several beats: ta-a.",
	},

	{
		nn: "Slag der det er stilt.",
		nb: "Slag der det er stilt.",
		en: "Beats of silence.",
	},

	{
		nn: "To notar bundne saman til éin lang tone.",
		nb: "To notar bundne saman til éin lang tone.",
		en: "Two notes tied into one long tone.",
	},

	{
		nn: "Båe hender slår same rytmen.",
		nb: "Båe hender slår same rytmen.",
		en: "Both hands tap the same rhythm.",
	},

	{
		nn: "Éi hand på slaget, hi midt imillom.",
		nb: "Éi hand på slaget, hi midt imillom.",
		en: "One hand on the beat, the other half way between.",
	},

	{
		nn: "Puls og rytme",
		nb: "Puls og rytme",
		en: "Pulse and rhythm",
	},

	{
		nn: "Éi hand held slaget, hi slår rytmen.",
		nb: "Éi hand held slaget, hi slår rytmen.",
		en: "One hand keeps the beat, the other taps the rhythm.",
	},

	{
		nn: "To rytmar",
		nb: "To rytmar",
		en: "Two rhythms",
	},

	{
		nn: "Kvar hand sin eigen rytme.",
		nb: "Hver hand sin eigen rytme.",
		en: "Each hand its own rhythm.",
	},

	{
		nn: "To mot tre",
		nb: "To mot tre",
		en: "Two against three",
	},

	{
		nn: "Tri slag i éi hand mot to i hi.",
		nb: "Tri slag i éi hand mot to i hi.",
		en: "Three strokes in one hand against two in the other.",
	},

	{
		nn: "Høyr og slå",
		nb: "Hør og slå",
		en: "Hear and tap",
	},

	{
		nn: "Med stavingar",
		nb: "Med stavingar",
		en: "With syllables",
	},

	{
		nn: "Les med stavingar",
		nb: "Les med stavingar",
		en: "Read with syllables",
	},

	{
		nn: "Les og slå",
		nb: "Les og slå",
		en: "Read and tap",
	},

	{
		nn: "Høyr ein rytme, slå han inn og lær å lesa han.",
		nb: "Hør en rytme, slå han inn og lær å lesa han.",
		en: "Hear a rhythm, tap it back and learn to read it.",
	},

	{
		nn: "Slaget og delingane av det, lange notar, pausar og bogar.",
		nb: "Slaget og delingane av det, lange notar, pausar og bogar.",
		en: "The beat and its divisions, long notes, rests and ties.",
	},

	{
		nn: "Båe hender: saman, annankvar og kvar sin rytme.",
		nb: "Båe hender: saman, annankvar og hver sin rytme.",
		en: "Both hands: together, by turns and a rhythm each.",
	},

	{
		nn: "Éi hand",
		nb: "Éi hand",
		en: "One hand",
	},

	{
		nn: "To hender",
		nb: "To hender",
		en: "Two hands",
	},

	{
		nn: "Les og slå taktar utan ende, med alt i.",
		nb: "Les og slå taktar uten ende, med alt i.",
		en: "Read and tap bars without end, with everything in.",
	},

	// ---- rhythmround.go ----

	{
		nn: "Slå",
		nb: "Slå",
		en: "Tap",
	},

	{
		nn: "Høyr att",
		nb: "Hør igjen",
		en: "Hear again",
	},

	{
		nn: "Høgre",
		nb: "Høgre",
		en: "Right",
	},

	// ---- scoreboard.go ----

	{
		nn: "rekord %d",
		nb: "rekord %d",
		en: "record %d",
	},

	{
		nn: "berre %d unna",
		nb: "bare %d unna",
		en: "only %d away",
	},

	{
		nn: "Ferdig for no.",
		nb: "Ferdig for nå.",
		en: "Done for now.",
	},

	{
		nn: "kort att",
		nb: "kort igjen",
		en: "cards left",
	},

	{
		nn: "Neste leksjon",
		nb: "Neste leksjon",
		en: "Next lesson",
	},

	{
		nn: "Du treng %d %%.",
		nb: "Du trenger %d %%.",
		en: "You need %d %%.",
	},

	{
		nn: "Leksjonen er greidd.",
		nb: "Leksjonen er bestått.",
		en: "Lesson passed.",
	},

	// ---- settings.go ----

	{
		nn: "Språk",
		nb: "Språk",
		en: "Language",
	},

	{
		nn: "Påminning",
		nb: "Påminnelse",
		en: "Reminder",
	},

	{
		nn: "Versjon ",
		nb: "Versjon ",
		en: "Version ",
	},

	// ---- statistics.go ----

	{
		nn: "Ingen svar enno.",
		nb: "Ingen svar ennå.",
		en: "No answers yet.",
	},

	{
		nn: "dagar på rad",
		nb: "dager på rad",
		en: "days in a row",
	},

	{
		nn: "Svar dei siste 14 dagane",
		nb: "Svar de siste 14 dagene",
		en: "Answers, the last 14 days",
	},

	{
		nn: "i dag",
		nb: "i dag",
		en: "today",
	},

	{
		nn: "Svar dei siste 6 månadene",
		nb: "Svar de siste 6 månadene",
		en: "Answers, the last 6 months",
	},

	{
		nn: "Rette per intervall",
		nb: "Riktige per intervall",
		en: "Right per interval",
	},

	// ---- texts.go ----

	// ?
	{
		nn: "bokmål",
		nb: "bokmål",
		en: "bokmål",
	},

	// ---- voice.go ----

	// ?
	{
		nn: " sharp",
		nb: " sharp",
		en: " sharp",
	},

	{
		nn: "Sånnja,",
		nb: "Sånnja,",
		en: "That's it,",
	},

	{
		nn: "Sånn, ja,",
		nb: "Sånn, ja,",
		en: "That's it,",
	},

	{
		nn: "Sånnja!",
		nb: "Sånnja!",
		en: "That's it!",
	},

	{
		nn: "Godt høyrt!",
		nb: "Godt hørt!",
		en: "Good ear!",
	},

	{
		nn: "Høyr skilnaden.",
		nb: "Hør forskjellen.",
		en: "Hear the difference.",
	},

	{
		nn: "Oj! Kombo broten!",
		nb: "Oj! Kombo brutt!",
		en: "Oops! Combo broken!",
	},

	{
		nn: "Oi! Der rauk komboen.",
		nb: "Oi! Der røk komboen.",
		en: "Oh! There goes the combo.",
	},

	{
		nn: "Der satt den!",
		nb: "Der satt den!",
		en: "Nailed it!",
	},

	{
		nn: "Strålande. Ikkje stopp no.",
		nb: "Strålende. Ikke stopp nå.",
		en: "Brilliant. Don't stop now.",
	},

	{
		nn: "Strålande! Du høyrer alt.",
		nb: "Strålende! Du hører alt.",
		en: "Brilliant! You hear everything.",
	},

	{
		nn: "Strålande. Fem på rad!",
		nb: "Strålende. Fem på rad!",
		en: "Brilliant. Five in a row!",
	},

	{
		nn: "Fantastisk. Meir!",
		nb: "Fantastisk. Mer!",
		en: "Fantastic. More!",
	},

	{
		nn: "Fantastisk! Sju på rad.",
		nb: "Fantastisk! Sju på rad.",
		en: "Fantastic! Seven in a row.",
	},

	{
		nn: "Fantastisk. Du er i flyt.",
		nb: "Fantastisk. Du er i flyt.",
		en: "Fantastic. You're in the flow.",
	},

	{
		nn: "Utruleg. Du er rå.",
		nb: "Utrolig. Du er rå.",
		en: "Incredible. You're a beast.",
	},

	{
		nn: "Utruleg! Kven er du?",
		nb: "Utrolig! Hvem er du?",
		en: "Incredible! Who are you?",
	},

	{
		nn: "Utruleg. Ikkje stopp no.",
		nb: "Utrolig. Ikke stopp nå.",
		en: "Incredible. Don't stop now.",
	},

	{
		nn: "Ny rekord. Å, du er god. Klarar du meir?",
		nb: "Ny rekord. Å, du er god. Klarer du mer?",
		en: "New record. Oh, you're good. Can you do more?",
	},

	{
		nn: "Ny rekord! Kor høgt kan du gå?",
		nb: "Ny rekord! Hvor høyt kan du gå?",
		en: "New record! How high can you go?",
	},

	{
		nn: "Ny rekord. Sjå på deg.",
		nb: "Ny rekord. Se på deg.",
		en: "New record. Look at you.",
	},

	{
		nn: "Ein gong til? Kom igjen. Eg veit du vil.",
		nb: "En gang til? Kom igjen. Jeg vet du vil.",
		en: "One more time? Come on. I know you want to.",
	},

	{
		nn: "Ein runde til?",
		nb: "En runde til?",
		en: "Another round?",
	},

	{
		nn: "Prøv igjen. Du er nær.",
		nb: "Prøv igjen. Du er nær.",
		en: "Try again. You're close.",
	},

	{
		nn: "Godt forsøk. Men du kan betre enn det.",
		nb: "Godt forsøk. Men du kan bedre enn det.",
		en: "Good try. But you can do better than that.",
	},

	{
		nn: "Nesten. Ein gong til.",
		nb: "Nesten. En gang til.",
		en: "Almost. Once more.",
	},

	{
		nn: "Godt forsøk. Neste blir betre.",
		nb: "Godt forsøk. Neste blir bedre.",
		en: "Good try. The next one will be better.",
	},

	{
		nn: "Leksjonen er greidd. Godt jobba, du.",
		nb: "Leksjonen er bestått. Godt jobbet, du.",
		en: "Lesson passed. Well done, you.",
	},

	{
		nn: "Greidd! Vidare til neste.",
		nb: "Bestått! Videre til neste.",
		en: "Passed! On to the next.",
	},

	{
		nn: "Gull! Dobbel poeng.",
		nb: "Gull! Dobbel poeng.",
		en: "Gold! Double points.",
	},

	{
		nn: "Gull! Dobbelt opp.",
		nb: "Gull! Dobbelt opp.",
		en: "Gold! Double up.",
	},

	{
		nn: "Rekorden er rett framfor deg.",
		nb: "Rekorden er rett foran deg.",
		en: "The record is right in front of you.",
	},

	{
		nn: "Rekorden er nær. Ikkje gje deg no.",
		nb: "Rekorden er nær. Ikke gi deg nå.",
		en: "The record is close. Don't give up now.",
	},

	{
		nn: "Ny dag på rad, ikkje bryt rekkja no.",
		nb: "Ny dag på rad, ikke bryt rekken nå.",
		en: "Another day in a row, don't break the streak now.",
	},

	{
		nn: "Ein dag til på rad, godt.",
		nb: "En dag til på rad, godt.",
		en: "One more day in a row, good.",
	},

	{
		nn: "Dagens mål er nådd, men du stoppar vel ikkje no?",
		nb: "Dagens mål er nådd, men du stopper vel ikke nå?",
		en: "Today's goal is reached, but you're not stopping now, are you?",
	},

	{
		nn: "Dagens mål er nådd, litt til?",
		nb: "Dagens mål er nådd, litt til?",
		en: "Today's goal is reached, a little more?",
	},

	{
		nn: "No blir det spanande.",
		nb: "Nå blir det spennende.",
		en: "Now it gets exciting.",
	},

	{
		nn: "Du er på veg.",
		nb: "Du er på vei.",
		en: "You're on your way.",
	},

	{
		nn: "Høyr godt etter no.",
		nb: "Hør godt etter nå.",
		en: "Listen closely now.",
	},

	{
		nn: "Dette klarar du.",
		nb: "Dette klarer du.",
		en: "You can do this.",
	},

	{
		nn: "Nivå ",
		nb: "Nivå ",
		en: "Level ",
	},

	{
		nn: "Det var ein | ",
		nb: "Det var en | ",
		en: "It was a | ",
	},

	{
		nn: "Nytt intervall. ",
		nb: "Nytt intervall. ",
		en: "New interval. ",
	},

	{
		nn: ". Lytt godt.",
		nb: ". Lytt godt.",
		en: ". Listen well.",
	},

	{
		nn: "Gratulerer. No er du ",
		nb: "Gratulerer. Nå er du ",
		en: "Congratulations. You are now ",
	},

	{
		nn: ". Det kler deg.",
		nb: ". Det kler deg.",
		en: ". It suits you.",
	},

	// ?
	{
		nn: "komma Endeleg!",
		nb: "komma Endeleg!",
		en: "komma Endeleg!",
	},

	{
		nn: "komma Bra!",
		nb: "komma Bra!",
		en: "komma Good!",
	},

	{
		nn: "komma Sånn, ja!",
		nb: "komma Sånn, ja!",
		en: "komma That's it!",
	},

	{
		nn: "komma Strålande!",
		nb: "komma Strålende!",
		en: "komma Brilliant!",
	},

	{
		nn: "komma Fantastisk!",
		nb: "komma Fantastisk!",
		en: "komma Fantastic!",
	},

	{
		nn: "komma Utruleg!",
		nb: "komma Utrolig!",
		en: "komma Incredible!",
	},

	{
		nn: "komma Gull!",
		nb: "komma Gull!",
		en: "komma Gold!",
	},

	{
		nn: "komma Ny rekord!",
		nb: "komma Ny rekord!",
		en: "komma New record!",
	},

	{
		nn: "komma Rekordjakt",
		nb: "komma Rekordjakt",
		en: "komma Record hunt",
	},

	{
		nn: "komma Fint!",
		nb: "komma Fint!",
		en: "komma Nice!",
	},

	{
		nn: "komma Du er elektrisk!",
		nb: "komma Du er elektrisk!",
		en: "komma You're electric!",
	},

	{
		nn: "komma Trippel!",
		nb: "komma Trippel!",
		en: "komma Triple!",
	},

	// ?
	{
		nn: "komma Jackpot!",
		nb: "komma Jackpot!",
		en: "komma Jackpot!",
	},

	{
		nn: "komma Flott!",
		nb: "komma Flott!",
		en: "komma Great!",
	},

	{
		nn: "komma Knallbra!",
		nb: "komma Knallbra!",
		en: "komma Awesome!",
	},

	{
		nn: "komma Rått!",
		nb: "komma Rått!",
		en: "komma Wicked!",
	},

	{
		nn: "komma Nivå %d",
		nb: "komma Nivå %d",
		en: "komma Level %d",
	},

	// ?
	{
		nn: "Minor seven",
		nb: "Minor seven",
		en: "Minor seven",
	},

	// ?
	{
		nn: "Major seven",
		nb: "Major seven",
		en: "Major seven",
	},

	// ?
	{
		nn: " flat",
		nb: " flat",
		en: " flat",
	},

	// ?
	{
		nn: "ærs",
		nb: "ærs",
		en: "ærs",
	},

	// ---- wholehalfsteps.go ----

	// ?
	{
		nn: "Halvt steg",
		nb: "Halvt steg",
		en: "Halvt steg",
	},

	// ?
	{
		nn: "Heilt steg",
		nb: "Helt steg",
		en: "Heilt steg",
	},

	// ?
	{
		nn: "heilt steg",
		nb: "helt steg",
		en: "heilt steg",
	},

	// ?
	{
		nn: "halvt steg",
		nb: "halvt steg",
		en: "halvt steg",
	},
}
