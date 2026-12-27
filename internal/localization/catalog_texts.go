package localization

// The game's texts, whole, in its three languages. Made from
// localization.txt by «go run ./cmd/texts -apply»: rewrite a text
// there, not here.

var catalog = []wholeText{
	// ---- answer.go ----

	{
		key: "Feil!",
		nn:  "Feil!",
		nb:  "Feil!",
		en:  "Wrong!",
	},

	// ---- blitz.go ----

	{
		key: "Nivå %d",
		nn:  "Nivå %d",
		nb:  "Nivå %d",
		en:  "Level %d",
	},

	{
		key: "komma ",
		nn:  "komma ",
		nb:  "komma ",
		en:  "komma ",
	},

	{
		key: "Nivå-ord",
		nn:  "Nivå-ord",
		nb:  "Nivå-ord",
		en:  "Nivå-ord",
	},

	{
		key: "Nytt: ",
		nn:  "Nytt: ",
		nb:  "Nytt: ",
		en:  "New: ",
	},

	{
		key: "Kjapp deg!",
		nn:  "Kjapp deg!",
		nb:  "Kjapp deg!",
		en:  "Hurry up!",
	},

	// ---- cards.go ----

	{
		key: "om 1 minutt",
		nn:  "om 1 minutt",
		nb:  "om 1 minutt",
		en:  "in 1 minute",
	},

	{
		key: "om %d minutt",
		nn:  "om %d minutt",
		nb:  "om %d minutter",
		en:  "in %d minutes",
	},

	{
		key: "om %d timar",
		nn:  "om %d timar",
		nb:  "om %d timer",
		en:  "in %d hours",
	},

	{
		key: "om 1 time",
		nn:  "om 1 time",
		nb:  "om 1 time",
		en:  "in 1 hour",
	},

	{
		key: "om %d dagar",
		nn:  "om %d dagar",
		nb:  "om %d dager",
		en:  "in %d days",
	},

	// ---- collection.go ----

	{
		key: "F-nøkkel",
		nn:  "F-nøkkel",
		nb:  "F-nøkkel",
		en:  "Bass clef",
	},

	// ---- draw.go ----

	{
		key: "vesle ...",
		nn:  "vesle ...",
		nb:  "liten ...",
		en:  "minor ...",
	},

	{
		key: "Hald fram",
		nn:  "Hald fram",
		nb:  "Fortsett",
		en:  "Continue",
	},

	{
		key: "Høyr skilnaden",
		nn:  "Høyr skilnaden",
		nb:  "Hør forskjellen",
		en:  "Hear the difference",
	},

	{
		key: "Hopp over bonus",
		nn:  "Hopp over bonus",
		nb:  "Hopp over bonus",
		en:  "Skip bonus",
	},

	{
		key: "Avslutt spelet",
		nn:  "Avslutt spelet",
		nb:  "Avslutt spillet",
		en:  "End game",
	},

	{
		key: "Sjå resultatet",
		nn:  "Sjå utfallet",
		nb:  "Se utfallet",
		en:  "See the result",
	},

	{
		key: "Fri øving",
		nn:  "Fri øving",
		nb:  "Fri øving",
		en:  "Free practice",
	},

	{
		key: "Tempo %d",
		nn:  "Tempo %d",
		nb:  "Tempo %d",
		en:  "Tempo %d",
	},

	{
		key: " kryss",
		nn:  " kryss",
		nb:  " kryss",
		en:  " sharps",
	},

	{
		key: "Faste forteikn",
		nn:  "Faste forteikn",
		nb:  "Faste fortegn",
		en:  "Key signatures",
	},

	// ---- exercise_mac.go ----

	{
		key: "Strålande!",
		nn:  "Strålande!",
		nb:  "Strålende!",
		en:  "Brilliant!",
	},

	// ---- exercisebuttons.go ----

	{
		key: "Spel om att",
		nn:  "Spel om",
		nb:  "Spill igjen",
		en:  "Play again",
	},

	// ---- fonts.go ----

	{
		key: "heim.logo.ståande",
		nn:  "heim.logo.ståande",
		nb:  "hjem.logo.ståande",
		en:  "home.logo.ståande",
	},

	{
		key: "ehør",
		nn:  "ehør",
		nb:  "ehør",
		en:  "ehør",
	},

	{
		key: "Gehør",
		nn:  "Gehør",
		nb:  "Gehør",
		en:  "Gehør",
	},

	// ---- gameover.go ----

	{
		key: "Ein gong til",
		nn:  "Ein gong til",
		nb:  "En gang til",
		en:  "Once more",
	},

	{
		key: "nivå",
		nn:  "nivå",
		nb:  "nivå",
		en:  "level",
	},

	{
		key: "lengste kombo",
		nn:  "lengste kombo",
		nb:  "lengste kombo",
		en:  "longest combo",
	},

	// ---- habit.go ----

	{
		key: "Ny dag",
		nn:  "Ny dag",
		nb:  "Ny dag",
		en:  "New day",
	},

	{
		key: "Dagens mål!",
		nn:  "Dagens mål!",
		nb:  "Dagens mål!",
		en:  "Today's goal!",
	},

	{
		key: "Læraren har bøtt rekkja di!",
		nn:  "Læraren har bøtt rekkja di!",
		nb:  "Læreren har bøtt rekken din!",
		en:  "Your teacher has repaired your streak!",
	},

	{
		key: "Rekkja er bøtt!",
		nn:  "Rekkja er bøtt!",
		nb:  "Rekken er bøtt!",
		en:  "Streak repaired!",
	},

	// ---- home.go ----

	{
		key: "heim.notelinjer.marg.ståande",
		nn:  "heim.notelinjer.marg.ståande",
		nb:  "hjem.notelinjer.marg.ståande",
		en:  "home.notelinjer.marg.ståande",
	},

	{
		key: "heim.logo.ned.ståande",
		nn:  "heim.logo.ned.ståande",
		nb:  "hjem.logo.ned.ståande",
		en:  "home.logo.ned.ståande",
	},

	// ---- homecards.go ----

	{
		key: "Det du har lært, att før du gløymer det.",
		nn:  "Det du har lært, kjem attende før du får gløymd det.",
		nb:  "Det du har lært, kommer tilbake før du får glemt det.",
		en:  "What you have learned, again before you forget it.",
	},

	{
		key: "Ingen kort enno. Ta ein leksjon først.",
		nn:  "Inkje kort enno. Ta ein leksjon først.",
		nb:  "Intet kort ennå. Ta en leksjon først.",
		en:  "No cards yet. Take a lesson first.",
	},

	{
		key: "Vekeprøva er klar",
		nn:  "Vekeprøva er klar",
		nb:  "Ukeprøven er klar",
		en:  "This week's test is ready",
	},

	{
		key: "Ingenting no. Neste kort ",
		nn:  "Ingenting no. Neste kort ",
		nb:  "Ingenting nå. Neste kort ",
		en:  "Nothing now. Next card ",
	},

	{
		key: "%d kort er klare no",
		nn:  "%d kort er klare no",
		nb:  "%d kort er klare nå",
		en:  "%d cards are ready now",
	},

	{
		key: "Medaljene dine.",
		nn:  "Heidersteikna dine.",
		nb:  "Medaljene dine.",
		en:  "Your medals.",
	},

	{
		key: "Det du forvekslar oftast.",
		nn:  "Det du forvekslar oftast.",
		nb:  "Det du forveksler oftest.",
		en:  "What you mix up most.",
	},

	{
		key: "Medaljene dine og det du forvekslar oftast.",
		nn:  "Heidersteikna dine og det du forvekslar oftast.",
		nb:  "Medaljene dine og det du forveksler oftest.",
		en:  "Your medals and what you mix up most.",
	},

	// ---- juice.go ----

	{
		key: "Ny rekord!",
		nn:  "Ny rekord!",
		nb:  "Ny rekord!",
		en:  "New record!",
	},

	// ---- lead.go ----

	{
		key: "Trippel!",
		nn:  "Trippel!",
		nb:  "Trippel!",
		en:  "Triple!",
	},

	// ---- lesson.go ----

	{
		key: "Neste leksjon",
		nn:  "Neste leksjon",
		nb:  "Neste leksjon",
		en:  "Next lesson",
	},

	// ---- luck.go ----

	{
		key: "Jackpot!",
		nn:  "Jackpot!",
		nb:  "Jackpot!",
		en:  "Jackpot!",
	},

	{
		key: "Rått!",
		nn:  "Rått!",
		nb:  "Rått!",
		en:  "Wicked!",
	},

	{
		key: "Knallbra!",
		nn:  "Knallbra!",
		nb:  "Knallbra!",
		en:  "Awesome!",
	},

	{
		key: "Flott!",
		nn:  "Flott!",
		nb:  "Flott!",
		en:  "Great!",
	},

	// ---- mac.go ----

	{
		key: "mac.piano.høgd",
		nn:  "mac.piano.høgd",
		nb:  "mac.piano.høgd",
		en:  "mac.piano.høgd",
	},

	// ---- medals.go ----

	{
		key: "Sølv",
		nn:  "Sølv",
		nb:  "Sølv",
		en:  "Silver",
	},

	{
		key: "Ny medalje!",
		nn:  "Nytt heidersteikn!",
		nb:  "Ny medalje!",
		en:  "New medal!",
	},

	// ---- newversion.go ----

	{
		key: "Ny versjon",
		nn:  "Ny versjon",
		nb:  "Ny versjon",
		en:  "New version",
	},

	{
		key: "Hentar …",
		nn:  "Hentar …",
		nb:  "Henter …",
		en:  "Fetching …",
	},

	// ---- pages.go ----

	{
		key: "Halvt steg",
		nn:  "Halvt steg",
		nb:  "Halvt steg",
		en:  "Half step",
	},

	{
		key: "Heilt steg",
		nn:  "Heilt steg",
		nb:  "Helt steg",
		en:  "Whole step",
	},

	// ---- praise.go ----

	{
		key: "Bra!",
		nn:  "Bra!",
		nb:  "Bra!",
		en:  "Good!",
	},

	{
		key: "Sånn, ja!",
		nn:  "Slik, ja!",
		nb:  "Sånn, ja!",
		en:  "That's it!",
	},

	{
		key: "Fantastisk!",
		nn:  "Fantastisk!",
		nb:  "Fantastisk!",
		en:  "Fantastic!",
	},

	{
		key: "Utruleg!",
		nn:  "Utruleg!",
		nb:  "Utrolig!",
		en:  "Incredible!",
	},

	// ---- programs.go ----

	{
		key: "forstørra sekund",
		nn:  "forstørra sekund",
		nb:  "forstørret sekund",
		en:  "augmented second",
	},

	{
		key: "forminska ters",
		nn:  "forminska ters",
		nb:  "forminsket ters",
		en:  "diminished third",
	},

	{
		key: "forstørra ters",
		nn:  "forstørra ters",
		nb:  "forstørret ters",
		en:  "augmented third",
	},

	{
		key: "forminska kvart",
		nn:  "forminska kvart",
		nb:  "forminsket kvart",
		en:  "diminished fourth",
	},

	{
		key: "forstørra kvart",
		nn:  "forstørra kvart",
		nb:  "forstørret kvart",
		en:  "augmented fourth",
	},

	{
		key: "forminska kvint",
		nn:  "forminska kvint",
		nb:  "forminsket kvint",
		en:  "diminished fifth",
	},

	{
		key: "forstørra kvint",
		nn:  "forstørra kvint",
		nb:  "forstørret kvint",
		en:  "augmented fifth",
	},

	{
		key: "forminska sekst",
		nn:  "forminska sekst",
		nb:  "forminsket sekst",
		en:  "diminished sixth",
	},

	{
		key: "forstørra sekst",
		nn:  "forstørra sekst",
		nb:  "forstørret sekst",
		en:  "augmented sixth",
	},

	{
		key: "forminska septim",
		nn:  "forminska septim",
		nb:  "forminsket septim",
		en:  "diminished seventh",
	},

	{
		key: "forminska oktav",
		nn:  "forminska oktav",
		nb:  "forminsket oktav",
		en:  "diminished octave",
	},

	{
		key: "forstørra",
		nn:  "forstørra",
		nb:  "forstørret",
		en:  "augmented",
	},

	{
		key: "naturleg moll",
		nn:  "naturleg moll",
		nb:  "naturlig moll",
		en:  "natural minor",
	},

	{
		key: "harmonisk moll",
		nn:  "harmonisk moll",
		nb:  "harmonisk moll",
		en:  "harmonic minor",
	},

	{
		key: "melodisk moll",
		nn:  "melodisk moll",
		nb:  "melodisk moll",
		en:  "melodic minor",
	},

	{
		key: "Frå kvint og oktav til alle tolv intervalla, i G- og F-nøkkel.",
		nn:  "Frå kvint og oktav til alle tolv intervalla, i G- og F-nøkkel.",
		nb: "Fra kvint og oktav til alle tolv intervallene, i G- og " +
			"F-nøkkel.",
		en: "From fifth and octave to all twelve intervals, in treble and " +
			"bass clef.",
	},

	{
		key: "G-nøkkel",
		nn:  "G-nøkkel",
		nb:  "G-nøkkel",
		en:  "Treble clef",
	},

	{
		key: "Les utan lyd",
		nn:  "Les utan lyd",
		nb:  "Les uten lyd",
		en:  "Read in silence",
	},

	{
		key: "Neste steg",
		nn:  "Neste steg",
		nb:  "Neste steg",
		en:  "Next step",
	},

	{
		key: "Tonekjønn",
		nn:  "Tonekjønn",
		nb:  "Tonekjønn",
		en:  "Major or minor",
	},

	{
		key: "Dur mot moll på gehør, og dei sju tonetrinna.",
		nn:  "Dur eller moll på gehør, og dei sju tonetrinna.",
		nb:  "Dur eller moll på gehør, og de sju tonetrinnene.",
		en:  "Major against minor by ear, and the seven scale degrees.",
	},

	{
		key: "Frå kvint og oktav til alle tolv intervalla, oppover, nedover " +
			"og i samklang.",
		nn: "Frå kvint og oktav til alle tolv intervalla, oppover, nedover " +
			"og i samklang.",
		nb: "Fra kvint og oktav til alle tolv intervallene, oppover, " +
			"nedover og i samklang.",
		en: "From fifth and octave to all twelve intervals, ascending, " +
			"descending and harmonic.",
	},

	{
		key: "Rein kvint og rein oktav",
		nn:  "Rein kvint og rein oktav",
		nb:  "Ren kvint og ren oktav",
		en:  "Perfect fifth and perfect octave",
	},

	{
		key: "Stor ters og rein kvint",
		nn:  "Stor ters og rein kvint",
		nb:  "Stor ters og ren kvint",
		en:  "Major third and perfect fifth",
	},

	{
		key: "Rein kvart og rein kvint",
		nn:  "Rein kvart og rein kvint",
		nb:  "Ren kvart og ren kvint",
		en:  "Perfect fourth and perfect fifth",
	},

	{
		key: "Kvart, kvint og oktav",
		nn:  "Kvart, kvint og oktav",
		nb:  "Kvart, kvint og oktav",
		en:  "Fourth, fifth and octave",
	},

	{
		key: "Ters, kvart, kvint og oktav",
		nn:  "Ters, kvart, kvint og oktav",
		nb:  "Ters, kvart, kvint og oktav",
		en:  "Third, fourth, fifth and octave",
	},

	{
		key: "Vesle og store ters",
		nn:  "Vesle og store ters",
		nb:  "Liten og stor ters",
		en:  "Minor and major third",
	},

	{
		key: "Vesle og store sekund",
		nn:  "Vesle og store sekund",
		nb:  "Liten og stor sekund",
		en:  "Minor and major second",
	},

	{
		key: "Sekundar og tersar",
		nn:  "Sekundar og tersar",
		nb:  "Sekunder og terser",
		en:  "Seconds and thirds",
	},

	{
		key: "Tritonus mellom kvart og kvint",
		nn:  "Tritonus mellom kvart og kvint",
		nb:  "Tritonus mellom kvart og kvint",
		en:  "Tritone between fourth and fifth",
	},

	{
		key: "Vesle og store sekst",
		nn:  "Vesle og store sekst",
		nb:  "Liten og stor sekst",
		en:  "Minor and major sixth",
	},

	{
		key: "Vesle og store septim",
		nn:  "Vesle og store septim",
		nb:  "Liten og stor septim",
		en:  "Minor and major seventh",
	},

	{
		key: "Sekstar og septimar",
		nn:  "Sekstar og septimar",
		nb:  "Sekster og septimer",
		en:  "Sixths and sevenths",
	},

	{
		key: "Alle intervall oppover",
		nn:  "Alle intervall oppover",
		nb:  "Alle intervaller oppover",
		en:  "All intervals ascending",
	},

	{
		key: "Alle intervall nedover",
		nn:  "Alle intervall nedover",
		nb:  "Alle intervaller nedover",
		en:  "All intervals descending",
	},

	{
		key: "Alle intervall i samklang",
		nn:  "Alle intervall i samklang",
		nb:  "Alle intervaller i samklang",
		en:  "All intervals harmonic",
	},

	{
		key: "Les: sekundar og tersar",
		nn:  "Les: sekundar og tersar",
		nb:  "Les: sekunder og terser",
		en:  "Read: seconds and thirds",
	},

	{
		key: "Les: tersar og kvartar",
		nn:  "Les: tersar og kvartar",
		nb:  "Les: terser og kvarter",
		en:  "Read: thirds and fourths",
	},

	{
		key: "Les: kvartar og kvintar",
		nn:  "Les: kvartar og kvintar",
		nb:  "Les: kvarter og kvinter",
		en:  "Read: fourths and fifths",
	},

	{
		key: "Les: sekstar og septimar",
		nn:  "Les: sekstar og septimar",
		nb:  "Les: sekster og septimer",
		en:  "Read: sixths and sevenths",
	},

	{
		key: "Les: septimar og oktav",
		nn:  "Les: septimar og oktav",
		nb:  "Les: septimer og oktav",
		en:  "Read: sevenths and octave",
	},

	{
		key: "Les: alle forstørra og forminska",
		nn:  "Les: alle forstørra og forminska",
		nb:  "Les: alle forstørret og forminsket",
		en:  "Read: all augmented and diminished",
	},

	{
		key: "Intervalla i F-nøkkel, to oktavar lågare: frå kvint og oktav " +
			"til alle tolv.",
		nn: "Intervalla i F-nøkkel, to oktavar lågare.",
		nb: "Intervallene i F-nøkkel, to oktaver lavere",
		en: "The intervals in bass clef, two octaves lower.",
	},

	{
		key: "Halvt steg mot heilt steg på ein stige, før notelinja.",
		nn:  "Halvt steg mot heilt steg på ein stige, før notelinja.",
		nb:  "Halvt steg mot helt steg på en stige, før notelinja.",
		en:  "Half step against whole step on a ladder, before the staff.",
	},

	{
		key: "Begge nøklane",
		nn:  "Begge nøklane",
		nb:  "Begge nøklene",
		en:  "Both clefs",
	},

	{
		key: "Sjå notane og bestem intervallet, så lyder det som fasit.",
		nn:  "Sjå notane og bestem intervallet, så lyder det som fasit.",
		nb:  "Se notene og bestem intervallet, så lyder det som fasit.",
		en: "Read the notes and name the interval; then it sounds as the " +
			"answer.",
	},

	{
		key: "Kvartar og kvintar",
		nn:  "Kvartar og kvintar",
		nb:  "Kvarter og kvinter",
		en:  "Fourths and fifths",
	},

	{
		key: "Alle intervall",
		nn:  "Alle intervall",
		nb:  "Alle intervaller",
		en:  "All intervals",
	},

	{
		key: "Treklangar først, så sus-akkordar og firklangar. Brotne " +
			"akkordar før samklang.",
		nn: "Treklangar først, så sus-akkordar og firklangar. Brotne " +
			"akkordar før samklang.",
		nb: "Treklanger først, så sus-akkorder og firklanger. Brutte " +
			"akkorder før samklang.",
		en: "Triads first, then sus chords and seventh chords. Broken " +
			"chords before block chords.",
	},

	{
		key: "Dur og moll, broten akkord",
		nn:  "Dur og moll, broten akkord",
		nb:  "Dur og moll, brutt akkord",
		en:  "Major and minor, broken chord",
	},

	{
		key: "Dur og moll, samklang",
		nn:  "Dur og moll, samklang",
		nb:  "Dur og moll, samklang",
		en:  "Major and minor, block chord",
	},

	{
		key: "Dur, moll og forminska",
		nn:  "Dur, moll og forminska",
		nb:  "Dur, moll og forminsket",
		en:  "Major, minor and diminished",
	},

	{
		key: "Dur, moll og forstørra",
		nn:  "Dur, moll og forstørra",
		nb:  "Dur, moll og forstørret",
		en:  "Major, minor and augmented",
	},

	{
		key: "Dei fire treklangane",
		nn:  "Dei fire treklangane",
		nb:  "De fire treklangene",
		en:  "The four triads",
	},

	{
		key: "Sus4 og sus2 mot dur",
		nn:  "Sus4 og sus2 mot dur",
		nb:  "Sus4 og sus2 mot dur",
		en:  "Sus4 and sus2 against major",
	},

	{
		key: "Treklangar og sus-akkordar",
		nn:  "Treklangar og sus-akkordar",
		nb:  "Treklanger og sus-akkorder",
		en:  "Triads and sus chords",
	},

	{
		key: "Dur og dominantseptim",
		nn:  "Dur og dominantseptim",
		nb:  "Dur og dominantseptim",
		en:  "Major and dominant seventh",
	},

	{
		key: "Dominantseptim og maj7",
		nn:  "Dominantseptim og maj7",
		nb:  "Dominantseptim og maj7",
		en:  "Dominant seventh and maj7",
	},

	{
		key: "Moll7, dominantseptim og maj7",
		nn:  "Moll7, dominantseptim og maj7",
		nb:  "Moll7, dominantseptim og maj7",
		en:  "Min7, dominant seventh and maj7",
	},

	{
		key: "Halvforminska og forminska septim",
		nn:  "Halvforminska og forminska septim",
		nb:  "Halvforminsket og forminsket septim",
		en:  "Half-diminished and diminished seventh",
	},

	{
		key: "Dei fem firklangane",
		nn:  "Dei fem firklangane",
		nb:  "De fem firklangene",
		en:  "The five seventh chords",
	},

	{
		key: "Alle akkordar",
		nn:  "Alle akkordar",
		nb:  "Alle akkorder",
		en:  "All chords",
	},

	{
		key: "Dur og moll i omvending",
		nn:  "Dur og moll i omvending",
		nb:  "Dur og moll i omvending",
		en:  "Major and minor inverted",
	},

	{
		key: "Dei fire treklangane i omvending",
		nn:  "Dei fire treklangane i omvending",
		nb:  "De fire treklangene i omvending",
		en:  "The four triads inverted",
	},

	{
		key: "Firklangar i omvending",
		nn:  "Firklangar i omvending",
		nb:  "Firklanger i omvending",
		en:  "Seventh chords inverted",
	},

	{
		key: "Dur og dei tre mollskalaene, pentatone skalaer og " +
			"kyrkjetoneartane.",
		nn: "Dur og dei tre mollskalaene, pentatone skalaer og " +
			"kyrkjetoneartane.",
		nb: "Dur og de tre mollskalaene, pentatone skalaer og " +
			"kirketoneartene.",
		en: "Major and the three minor scales, pentatonic scales and the " +
			"church modes.",
	},

	{
		key: "Dur og naturleg moll",
		nn:  "Dur og naturleg moll",
		nb:  "Dur og naturlig moll",
		en:  "Major and natural minor",
	},

	{
		key: "Naturleg og harmonisk moll",
		nn:  "Naturleg og harmonisk moll",
		nb:  "Naturlig og harmonisk moll",
		en:  "Natural and harmonic minor",
	},

	{
		key: "Dei tre mollskalaene",
		nn:  "Dei tre mollskalaene",
		nb:  "De tre mollskalaene",
		en:  "The three minor scales",
	},

	{
		key: "Dur og dei tre mollskalaene",
		nn:  "Dur og dei tre mollskalaene",
		nb:  "Dur og de tre mollskalaene",
		en:  "Major and the three minor scales",
	},

	{
		key: "Durpentaton og mollpentaton",
		nn:  "Durpentaton og mollpentaton",
		nb:  "Durpentaton og mollpentaton",
		en:  "Major pentatonic and minor pentatonic",
	},

	{
		key: "Dur, lydisk og miksolydisk",
		nn:  "Dur, lydisk og miksolydisk",
		nb:  "Dur, lydisk og miksolydisk",
		en:  "Major, Lydian and Mixolydian",
	},

	{
		key: "Naturleg moll, dorisk og frygisk",
		nn:  "Naturleg moll, dorisk og frygisk",
		nb:  "Naturlig moll, dorisk og frygisk",
		en:  "Natural minor, Dorian and Phrygian",
	},

	{
		key: "Dei sju kyrkjetoneartane",
		nn:  "Dei sju kyrkjetoneartane",
		nb:  "De sju kirketoneartene",
		en:  "The seven church modes",
	},

	{
		key: "Alle skalaer oppover",
		nn:  "Alle skalaer oppover",
		nb:  "Alle skalaer oppover",
		en:  "All scales ascending",
	},

	{
		key: "Alle skalaer nedover",
		nn:  "Alle skalaer nedover",
		nb:  "Alle skalaer nedover",
		en:  "All scales descending",
	},

	{
		key: "Forteikna til kvar toneart, og den parallelle mollen.",
		nn:  "Forteikna til kvar toneart, og den parallelle mollen.",
		nb:  "Fortegnene til hver toneart, og den parallelle mollen.",
		en:  "The key signature of every key, and its relative minor.",
	},

	{
		key: "Inga eller eitt forteikn",
		nn:  "Inga eller eitt forteikn",
		nb:  "Ingen eller ett fortegn",
		en:  "None or one sharp or flat",
	},

	{
		key: "Opp til tre",
		nn:  "Opp til tre",
		nb:  "Opp til tre",
		en:  "Up to three",
	},

	{
		key: "Opp til fem",
		nn:  "Opp til fem",
		nb:  "Opp til fem",
		en:  "Up to five",
	},

	{
		key: "Alle toneartane",
		nn:  "Alle toneartane",
		nb:  "Alle toneartene",
		en:  "All the keys",
	},

	{
		key: "Høyr ein skala og svar om han går i dur eller moll.",
		nn:  "Høyr ein skala og svar om han går i dur eller moll.",
		nb:  "Hør en skala og svar om den går i dur eller moll.",
		en:  "Hear a scale and answer whether it is major or minor.",
	},

	{
		key: "Dur og harmonisk moll",
		nn:  "Dur og harmonisk moll",
		nb:  "Dur og harmonisk moll",
		en:  "Major and harmonic minor",
	},

	{
		key: "Dur og melodisk moll",
		nn:  "Dur og melodisk moll",
		nb:  "Dur og melodisk moll",
		en:  "Major and melodic minor",
	},

	{
		key: "Høyr ein treklang og svar dur eller moll, slik prøva spør.",
		nn:  "Høyr ein treklang og svar dur eller moll, slik prøva spør.",
		nb:  "Hør en treklang og svar dur eller moll, slik prøven spør.",
		en:  "Hear a triad and answer major or minor, as the exam asks.",
	},

	{
		key: "Dur og moll i samklang",
		nn:  "Dur og moll i samklang",
		nb:  "Dur og moll i samklang",
		en:  "Major and minor i harmonic",
	},

	{
		key: "Dur og moll, brotne",
		nn:  "Dur og moll, brotne",
		nb:  "Dur og moll, brutte",
		en:  "Major and minor, broken",
	},

	{
		key: "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
		nn:  "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
		nb: "En kadens setter tonearten, så kommer én tone: hvilket trinn " +
			"er den?",
		en: "A cadence sets the key, then one tone comes: which degree is " +
			"it?",
	},

	{
		key: "C, E og G",
		nn:  "C, E og G",
		nb:  "C, E og G",
		en:  "C, E and G",
	},

	{
		key: "C, F og G",
		nn:  "C, F og G",
		nb:  "C, F og G",
		en:  "C, F and G",
	},

	{
		key: "C, D og E",
		nn:  "C, D og E",
		nb:  "C, D og E",
		en:  "C, D and E",
	},

	{
		key: "Frå C til G",
		nn:  "Frå C til G",
		nb:  "Fra C til G",
		en:  "From C to G",
	},

	{
		key: "G, A, H og C",
		nn:  "G, A, H og C",
		nb:  "G, A, H og C",
		en:  "G, A, B and C",
	},

	{
		key: "Alle sju i C-dur",
		nn:  "Alle sju i C-dur",
		nb:  "Alle sju i C-dur",
		en:  "All seven in C major",
	},

	{
		key: "Alle sju i fleire toneartar",
		nn:  "Alle sju i fleire toneartar",
		nb:  "Alle sju i flere tonearter",
		en:  "All seven in several keys",
	},

	{
		key: "Høyr ein tone i skalaen, og finn neste steg opp eller ned.",
		nn:  "Høyr ein tone i skalaen, og finn neste steg opp eller ned.",
		nb:  "Hør en tone i skalaen, og finn neste steg opp eller ned.",
		en:  "Hear a tone of the scale, and find the next step up or down.",
	},

	{
		key: "Harmonisk moll",
		nn:  "Harmonisk moll",
		nb:  "Harmonisk moll",
		en:  "Harmonic minor",
	},

	{
		key: "Ein kadens set tonearten, så kjem ein kadens i ein " +
			"nabotoneart: kva for ein?",
		nn: "Eit forspel set tonearten, så kjem ein kadens i ein " +
			"nabotoneart: kva for ein?",
		nb: "Et forspill setter tonearten, så kommer en kadens i en " +
			"nabotoneart: hva for en?",
		en: "A cadence sets the key, then a cadence in a neighbouring key: " +
			"which one?",
	},

	{
		key: "G og F: eitt steg kvar veg",
		nn:  "G og F: eitt steg kvar veg",
		nb:  "G og F: ett steg hver vei",
		en:  "G and F: one step each way",
	},

	{
		key: "Les: C, G og F",
		nn:  "Les: C, G og F",
		nb:  "Les: C, G og F",
		en:  "Read: C, G and F",
	},

	{
		key: "C og parallellen a-moll",
		nn:  "C og parallellen a-moll",
		nb:  "C og parallellen a-moll",
		en:  "C and its relative, A minor",
	},

	{
		key: "G, F og a-moll",
		nn:  "G, F og a-moll",
		nb:  "G, F og a-moll",
		en:  "G, F and A minor",
	},

	{
		key: "Les: dur og parallellar",
		nn:  "Les: dur og parallellar",
		nb:  "Les: dur og paralleller",
		en:  "Read: major and relatives",
	},

	{
		key: "Mollnaboane a, e og d",
		nn:  "Mollnaboane a, e og d",
		nb:  "Mollnaboene a, e og d",
		en:  "The minor neighbours A, E and D",
	},

	{
		key: "Alle naboane til C",
		nn:  "Alle naboane til C",
		nb:  "Alle naboene til C",
		en:  "All the neighbours of C",
	},

	{
		key: "Les: fleire toneartar",
		nn:  "Les: fleire toneartar",
		nb:  "Les: flere tonearter",
		en:  "Read: several keys",
	},

	{
		key: "Naboane i fleire toneartar",
		nn:  "Naboane i fleire toneartar",
		nb:  "Naboene i flere tonearter",
		en:  "The neighbours in more keys",
	},

	{
		key: "Alle intervalla utan ende. Vel sjølv retning og kva intervall " +
			"som er med.",
		nn: "Unedelege intervallar. Vel sjølv retning og kva intervall som " +
			"er med.",
		nb: "Uendelige intervaller. Velg selv retning og hvilke som er med.",
		en: "All the intervals, without end. Choose the direction and which " +
			"intervals are in.",
	},

	{
		key: "Alle akkordane utan ende. Vel sjølv kva som er med.",
		nn:  "Uendelege akkordar. Vel sjølv kva som er med.",
		nb:  "Uendelige akkorder. Velg selv hva som er med.",
		en:  "All the chords, without end. Choose which are in.",
	},

	{
		key: "Alle skalaene utan ende. Vel sjølv kva som er med.",
		nn:  "Uendelege skalaer. Vel sjølv kva som er med.",
		nb:  "Uendelige skalaer. Velg selv hva som er med.",
		en:  "All the scales, without end. Choose which are in.",
	},

	{
		key: "Alle sju trinna utan ende, i fleire toneartar.",
		nn:  "Sju trinn utan ende, i fleire toneartar.",
		nb:  "Syv trinn uten ende, i flere tonearter.",
		en:  "All seven degrees, without end, in several keys.",
	},

	{
		key: "Alle naboane utan ende, i fleire toneartar.",
		nn:  "Alle naboane utan ende, i fleire toneartar.",
		nb:  "Alle naboene uten ende, i flere tonearter.",
		en:  "All the neighbours, without end, in several keys.",
	},

	// ---- quizhost.go ----

	{
		key: "Ikkje sant?",
		nn:  "Ikkje sant?",
		nb:  "Ikke sant?",
		en:  "Right?",
	},

	// ---- rank.go ----

	{
		key: "Lærling",
		nn:  "Lærling",
		nb:  "Lærling",
		en:  "Apprentice",
	},

	// ---- reminder.go ----

	{
		key: "Det er tid for gjentaking.",
		nn:  "Det er tid for gjentaking.",
		nb:  "Det er tid for gjentagelse.",
		en:  "It's time for review.",
	},

	{
		key: "Ein liten runde med øyret?",
		nn:  "Ein liten runde med øyret?",
		nb:  "En liten runde med øret?",
		en:  "A quick round for your ear?",
	},

	{
		key: "%d dagar på rad. Ein runde i dag òg?",
		nn:  "%d dagar på rad. Ein runde i dag òg?",
		nb:  "%d dager på rad. En runde i dag også?",
		en:  "%d days in a row. A round today too?",
	},

	// ---- review.go ----

	{
		key: "kort att",
		nn:  "kort att",
		nb:  "kort igjen",
		en:  "cards left",
	},

	{
		key: "Vekeprøve",
		nn:  "Vekeprøve",
		nb:  "Ukeprøve",
		en:  "Weekly test",
	},

	{
		key: "førre veke",
		nn:  "førre veke",
		nb:  "forrige uke",
		en:  "last week",
	},

	{
		key: "Sjå svara",
		nn:  "Sjå svara",
		nb:  "Se svarene",
		en:  "See answers",
	},

	{
		key: "Vidare til korta",
		nn:  "Vidare til korta",
		nb:  "Videre til kortene",
		en:  "On to the cards",
	},

	// ---- reward.go ----

	{
		key: "rim ",
		nn:  "rim ",
		nb:  "rim ",
		en:  "rim ",
	},

	{
		key: "No fekk du ein %d-ar!",
		nn:  "No fekk du ein %d-ar!",
		nb:  "Nå fikk du en %d-er!",
		en:  "Now you got a %d!",
	},

	{
		key: "Endeleg!",
		nn:  "Endeleg!",
		nb:  "Endelig!",
		en:  "At last!",
	},

	{
		key: "Gull!",
		nn:  "Gull!",
		nb:  "Gull!",
		en:  "Gold!",
	},

	{
		key: "Du er elektrisk!",
		nn:  "Du er elektrisk!",
		nb:  "Du er elektrisk!",
		en:  "You're electric!",
	},

	{
		key: "Kombo broten",
		nn:  "Kombo broten",
		nb:  "Kombo brutt",
		en:  "Combo broken",
	},

	{
		key: "Stjerne!",
		nn:  "Stjerne!",
		nb:  "Stjerne!",
		en:  "Star!",
	},

	// ---- rhythm.go ----

	{
		key: "Ta og ta-ka",
		nn:  "Ta og ta-ka",
		nb:  "Ta og ta-ka",
		en:  "Ta and ta-ka",
	},

	{
		key: "Slaget og dei to halvdelane av det.",
		nn:  "Slaget og dei to halvdelane av det.",
		nb:  "Slaget og de to halvdelene av det.",
		en:  "The beat and its two halves.",
	},

	{
		key: "Tredelt takt",
		nn:  "Tredelt takt",
		nb:  "Tredelt takt",
		en:  "Triple meter",
	},

	{
		key: "Slaget delt i tre: ta-ka-da.",
		nn:  "Slaget delt i tre: ta-ka-da.",
		nb:  "Slaget delt i tre: ta-ka-da.",
		en:  "The beat in three: ta-ka-da.",
	},

	{
		key: "Slaget delt i fire: ti-ki-ti-ki.",
		nn:  "Slaget delt på fire: ta-ka-ta-ka.",
		nb:  "Slaget delt på fire: ta-ka-ta-ka.",
		en:  "The beat in four: ta-ka-ta-ka.",
	},

	{
		key: "Lange notar",
		nn:  "Lange notar",
		nb:  "Lange noter",
		en:  "Long notes",
	},

	{
		key: "Tonar som varer over fleire slag: ta-a.",
		nn:  "Tonar som varer i fleire slag: ta-a.",
		nb:  "Toner som varer i flere slag: ta-a.",
		en:  "Tones that last over several beats: ta-a.",
	},

	{
		key: "Slag der det er stilt.",
		nn:  "Slag der det er stilt.",
		nb:  "Slag der det er stilt.",
		en:  "Beats of silence.",
	},

	{
		key: "To notar bundne saman til éin lang tone.",
		nn:  "To notar bundne saman til éin lang tone.",
		nb:  "To noter bundet sammen til én lang tone.",
		en:  "Two notes tied into one long tone.",
	},

	{
		key: "Båe hender slår same rytmen.",
		nn:  "Båe hender slår same rytmen.",
		nb:  "Begge hender slår samme rytme.",
		en:  "Both hands tap the same rhythm.",
	},

	{
		key: "Éi hand på slaget, hi midt imillom.",
		nn:  "Éi hand på slaget, hi midt imillom.",
		nb:  "Én hånd på slaget, den andre midt imellom.",
		en:  "One hand on the beat, the other half way between.",
	},

	{
		key: "Puls og rytme",
		nn:  "Puls og rytme",
		nb:  "Puls og rytme",
		en:  "Pulse and rhythm",
	},

	{
		key: "Éi hand held slaget, hi slår rytmen.",
		nn:  "Éi hand held slaget, hi slår rytmen.",
		nb:  "Én hånd holder slaget, den andre slår rytmen.",
		en:  "One hand keeps the beat, the other taps the rhythm.",
	},

	{
		key: "To rytmar",
		nn:  "To rytmar",
		nb:  "To rytmer",
		en:  "Two rhythms",
	},

	{
		key: "Kvar hand sin eigen rytme.",
		nn:  "Kvar hand sin eigen rytme.",
		nb:  "Hver hånd sin egen rytme.",
		en:  "Each hand its own rhythm.",
	},

	{
		key: "To mot tre",
		nn:  "To mot tre",
		nb:  "To mot tre",
		en:  "Two against three",
	},

	{
		key: "Tri slag i éi hand mot to i hi.",
		nn:  "Tre slag i éi hand mot to i hi.",
		nb:  "Tre slag i én hånd mot to i den andre.",
		en:  "Three strokes in one hand against two in the other.",
	},

	{
		key: "Høyr og slå",
		nn:  "Høyr og slå",
		nb:  "Hør og slå",
		en:  "Hear and tap",
	},

	{
		key: "Med stavingar",
		nn:  "Med stavingar",
		nb:  "Med stavelser",
		en:  "With syllables",
	},

	{
		key: "Les med stavingar",
		nn:  "Les med stavingar",
		nb:  "Les med stavelser",
		en:  "Read with syllables",
	},

	{
		key: "Les og slå",
		nn:  "Les og slå",
		nb:  "Les og slå",
		en:  "Read and tap",
	},

	{
		key: "Finn feilen",
		nn:  "Finn feilen",
		nb:  "Finn feilen",
		en:  "Find the mistake",
	},

	{
		key: "Høyr ein rytme, slå han inn og lær å lesa han.",
		nn:  "Høyr ein rytme, slå han inn og lær å lesa han.",
		nb:  "Hør en rytme, slå den inn og lær å lese den.",
		en:  "Hear a rhythm, tap it back and learn to read it.",
	},

	{
		key: "Slaget og delingane av det, lange notar, pausar og bogar.",
		nn:  "Slaget og delingane av det, lange notar, pausar og bogar.",
		nb:  "Slaget og delingene av det, lange noter, pauser og buer.",
		en:  "The beat and its divisions, long notes, rests and ties.",
	},

	{
		key: "Båe hender: saman, annankvar og kvar sin rytme.",
		nn:  "Båe hender: saman, annankvar og kvar sin rytme.",
		nb:  "Begge hender: sammen, annenhver og hver sin rytme.",
		en:  "Both hands: together, by turns and a rhythm each.",
	},

	{
		key: "Éi hand",
		nn:  "Éi hand",
		nb:  "Én hånd",
		en:  "One hand",
	},

	{
		key: "To hender",
		nn:  "To hender",
		nb:  "To hender",
		en:  "Two hands",
	},

	{
		key: "Les og slå taktar utan ende, med alt i.",
		nn:  "Les og slå taktar utan ende, med alt i.",
		nb:  "Les og slå takter uten ende, med alt i.",
		en:  "Read and tap bars without end, with everything in.",
	},

	// ---- round.go ----

	{
		key: "Slå",
		nn:  "Slå",
		nb:  "Slå",
		en:  "Tap",
	},

	{
		key: "Høyr att",
		nn:  "Høyr att",
		nb:  "Hør igjen",
		en:  "Hear again",
	},

	{
		key: "Høgre",
		nn:  "Høgre",
		nb:  "Høyre",
		en:  "Right",
	},

	// ---- rows.go ----

	{
		key: "Bokmål",
		nn:  "Bokmål",
		nb:  "Bokmål",
		en:  "Bokmål",
	},

	{
		key: "På",
		nn:  "På",
		nb:  "På",
		en:  "On",
	},

	// ---- scoreboard.go ----

	{
		key: "Leksjonen er greidd.",
		nn:  "Leksjonen er greidd.",
		nb:  "Leksjonen er bestått.",
		en:  "Lesson passed.",
	},

	{
		key: "Godt forsøk!",
		nn:  "Godt forsøk!",
		nb:  "Godt forsøk!",
		en:  "Good try!",
	},

	{
		key: "Du treng %d %%.",
		nn:  "Du treng %d %%.",
		nb:  "Du trenger %d %%.",
		en:  "You need %d %%.",
	},

	{
		key: "Ferdig for no.",
		nn:  "Ferdig for no.",
		nb:  "Ferdig for nå.",
		en:  "Done for now.",
	},

	{
		key: "Vidare til korta?",
		nn:  "Vidare til korta?",
		nb:  "Videre til kortene?",
		en:  "On to the cards?",
	},

	{
		key: "Ein gong til?",
		nn:  "Ein gong til?",
		nb:  "En gang til?",
		en:  "One more time?",
	},

	{
		key: "rekord %d",
		nn:  "rekord %d",
		nb:  "rekord %d",
		en:  "record %d",
	},

	{
		key: "berre %d unna",
		nn:  "berre %d unna",
		nb:  "bare %d unna",
		en:  "only %d away",
	},

	// ---- screens.go ----

	{
		key: "Ingen kort enno",
		nn:  "Ingen kort enno",
		nb:  "Ingen kort ennå",
		en:  "No cards yet",
	},

	{
		key: "Kvart intervall, kvar akkord og kvar skala du møter i ein " +
			"leksjon, blir eit kort her.",
		nn: "Kvart intervall, kvar akkord og kvar skala du møter i ein " +
			"leksjon, blir eit kort her.",
		nb: "Hvert intervall, hver akkord og hver skala du møter i en " +
			"leksjon, blir et kort her.",
		en: "Every interval, chord and scale you meet in a lesson becomes a " +
			"card here.",
	},

	{
		key: "Ferdig for no",
		nn:  "Ferdig for no",
		nb:  "Ferdig for nå",
		en:  "Done for now",
	},

	{
		key: "Neste kort er klart ",
		nn:  "Neste kort er klart ",
		nb:  "Neste kort er klart ",
		en:  "Next card is ready ",
	},

	// ---- settings.go ----

	{
		key: "Språk",
		nn:  "Språk",
		nb:  "Språk",
		en:  "Language",
	},

	{
		key: "Påminning",
		nn:  "Påminning",
		nb:  "Påminnelse",
		en:  "Reminder",
	},

	{
		key: "Versjon ",
		nn:  "Versjon ",
		nb:  "Versjon ",
		en:  "Version ",
	},

	// ---- statistics.go ----

	{
		key: "Ingen svar enno.",
		nn:  "Ingen svar enno.",
		nb:  "Ingen svar ennå.",
		en:  "No answers yet.",
	},

	{
		key: "Svar dei siste 14 dagane",
		nn:  "Svar dei siste 14 dagane",
		nb:  "Svar de siste 14 dagene",
		en:  "Answers, the last 14 days",
	},

	{
		key: "i dag",
		nn:  "i dag",
		nb:  "i dag",
		en:  "today",
	},

	{
		key: "Svar dei siste 6 månadene",
		nn:  "Svar dei siste 6 månadene",
		nb:  "Svar de siste 6 månedene",
		en:  "Answers, the last 6 months",
	},

	{
		key: "dagar på rad",
		nn:  "dagar på rad",
		nb:  "dager på rad",
		en:  "days in a row",
	},

	{
		key: "Rette per intervall",
		nn:  "Rette per intervall",
		nb:  "Riktige per intervall",
		en:  "Right per interval",
	},

	// ---- voicefiles.go ----

	{
		key: " sharp",
		nn:  " sharp",
		nb:  " sharp",
		en:  " sharp",
	},

	// ---- voicelines.go ----

	{
		key: "Sånnja,",
		nn:  "Slik, ja,",
		nb:  "Sånnja,",
		en:  "That's it,",
	},

	{
		key: "Sånn, ja,",
		nn:  "Slik, ja,",
		nb:  "Sånn, ja,",
		en:  "That's it,",
	},

	{
		key: "Sånnja!",
		nn:  "Sånnja!",
		nb:  "Sånnja!",
		en:  "That's it!",
	},

	{
		key: "Fint!",
		nn:  "Fint!",
		nb:  "Fint!",
		en:  "Nice!",
	},

	{
		key: "Godt høyrt!",
		nn:  "Godt høyrt!",
		nb:  "Godt hørt!",
		en:  "Good ear!",
	},

	{
		key: "Høyr skilnaden.",
		nn:  "Høyr skilnaden.",
		nb:  "Hør forskjellen.",
		en:  "Hear the difference.",
	},

	{
		key: "Oj! Kombo broten!",
		nn:  "Oj! Kombo broten!",
		nb:  "Oj! Kombo brutt!",
		en:  "Oops! Combo broken!",
	},

	{
		key: "Oi! Der rauk komboen.",
		nn:  "Oi! Der rauk komboen.",
		nb:  "Oi! Der røk komboen.",
		en:  "Oh! There goes the combo.",
	},

	{
		key: "Der satt den!",
		nn:  "Der satt den!",
		nb:  "Der satt den!",
		en:  "Nailed it!",
	},

	{
		key: "Akkurat!",
		nn:  "Akkurat!",
		nb:  "Akkurat!",
		en:  "Exactly!",
	},

	{
		key: "Strålande. Ikkje stopp no.",
		nn:  "Strålande. Ikkje stopp no.",
		nb:  "Strålende. Ikke stopp nå.",
		en:  "Brilliant. Don't stop now.",
	},

	{
		key: "Strålande! Du høyrer alt.",
		nn:  "Strålande! Du høyrer alt.",
		nb:  "Strålende! Du hører alt.",
		en:  "Brilliant! You hear everything.",
	},

	{
		key: "Strålande. Fem på rad!",
		nn:  "Strålande. Fem på rad!",
		nb:  "Strålende. Fem på rad!",
		en:  "Brilliant. Five in a row!",
	},

	{
		key: "Fantastisk. Meir!",
		nn:  "Fantastisk. Meir!",
		nb:  "Fantastisk. Mer!",
		en:  "Fantastic. More!",
	},

	{
		key: "Fantastisk! Sju på rad.",
		nn:  "Fantastisk! Sju på rad.",
		nb:  "Fantastisk! Sju på rad.",
		en:  "Fantastic! Seven in a row.",
	},

	{
		key: "Fantastisk. Du er i flyt.",
		nn:  "Fantastisk. Du er i flyt.",
		nb:  "Fantastisk. Du er i flyt.",
		en:  "Fantastic. You're in the flow.",
	},

	{
		key: "Utruleg. Du er rå.",
		nn:  "Utruleg. Du er rå.",
		nb:  "Utrolig. Du er rå.",
		en:  "Incredible. You're a beast.",
	},

	{
		key: "Utruleg! Kven er du?",
		nn:  "Utruleg! Kven er du?",
		nb:  "Utrolig! Hvem er du?",
		en:  "Incredible! Who are you?",
	},

	{
		key: "Utruleg. Ikkje stopp no.",
		nn:  "Utruleg. Ikkje stopp no.",
		nb:  "Utrolig. Ikke stopp nå.",
		en:  "Incredible. Don't stop now.",
	},

	{
		key: "Ny rekord. Å, du er god. Klarar du meir?",
		nn:  "Ny rekord. Å, du er god. Klarar du meir?",
		nb:  "Ny rekord. Å, du er god. Klarer du mer?",
		en:  "New record. Oh, you're good. Can you do more?",
	},

	{
		key: "Ny rekord! Kor høgt kan du gå?",
		nn:  "Ny rekord! Kor høgt kan du gå?",
		nb:  "Ny rekord! Hvor høyt kan du gå?",
		en:  "New record! How high can you go?",
	},

	{
		key: "Ny rekord. Sjå på deg.",
		nn:  "Ny rekord. Sjå på deg.",
		nb:  "Ny rekord. Se på deg.",
		en:  "New record. Look at you.",
	},

	{
		key: "Ein gong til? Kom igjen. Eg veit du vil.",
		nn:  "Ein gong til? Kom igjen. Eg veit du vil.",
		nb:  "En gang til? Kom igjen. Jeg vet du vil.",
		en:  "One more time? Come on. I know you want to.",
	},

	{
		key: "Ein runde til?",
		nn:  "Ein runde til?",
		nb:  "En runde til?",
		en:  "Another round?",
	},

	{
		key: "Prøv igjen. Du er nær.",
		nn:  "Prøv igjen. Du er nær.",
		nb:  "Prøv igjen. Du er nær.",
		en:  "Try again. You're close.",
	},

	{
		key: "Godt forsøk. Men du kan betre enn det.",
		nn:  "Godt forsøk. Men du kan betre enn det.",
		nb:  "Godt forsøk. Men du kan bedre enn det.",
		en:  "Good try. But you can do better than that.",
	},

	{
		key: "Nesten. Ein gong til.",
		nn:  "Nesten. Ein gong til.",
		nb:  "Nesten. En gang til.",
		en:  "Almost. Once more.",
	},

	{
		key: "Godt forsøk. Neste blir betre.",
		nn:  "Godt forsøk. Neste blir betre.",
		nb:  "Godt forsøk. Neste blir bedre.",
		en:  "Good try. The next one will be better.",
	},

	{
		key: "Leksjonen er greidd. Godt jobba, du.",
		nn:  "Leksjonen er greidd. Godt jobba, du.",
		nb:  "Leksjonen er bestått. Godt jobbet, du.",
		en:  "Lesson passed. Well done, you.",
	},

	{
		key: "Greidd! Vidare til neste.",
		nn:  "Greidd! Vidare til neste.",
		nb:  "Bestått! Videre til neste.",
		en:  "Passed! On to the next.",
	},

	{
		key: "Gull! Dobbel poeng.",
		nn:  "Gull! Dobbel poeng.",
		nb:  "Gull! Dobbel poeng.",
		en:  "Gold! Double points.",
	},

	{
		key: "Gull! Dobbelt opp.",
		nn:  "Gull! Dobbelt opp.",
		nb:  "Gull! Dobbelt opp.",
		en:  "Gold! Double up.",
	},

	{
		key: "Medalje!",
		nn:  "Heidersteikn!",
		nb:  "Medalje!",
		en:  "Medal!",
	},

	{
		key: "Rekorden er rett framfor deg.",
		nn:  "Rekorden er rett framfor deg.",
		nb:  "Rekorden er rett foran deg.",
		en:  "The record is right in front of you.",
	},

	{
		key: "Rekorden er nær. Ikkje gje deg no.",
		nn:  "Rekorden er nær. Ikkje gje deg no.",
		nb:  "Rekorden er nær. Ikke gi deg nå.",
		en:  "The record is close. Don't give up now.",
	},

	{
		key: "Ny dag på rad, ikkje bryt rekkja no.",
		nn:  "Ny dag på rad, ikkje bryt rekkja no.",
		nb:  "Ny dag på rad, ikke bryt rekken nå.",
		en:  "Another day in a row, don't break the streak now.",
	},

	{
		key: "Ein dag til på rad, godt.",
		nn:  "Ein dag til på rad, godt.",
		nb:  "En dag til på rad, godt.",
		en:  "One more day in a row, good.",
	},

	{
		key: "Dagens mål er nådd, men du stoppar vel ikkje no?",
		nn:  "Dagens mål er nådd, men du stoppar vel ikkje no?",
		nb:  "Dagens mål er nådd, men du stopper vel ikke nå?",
		en:  "Today's goal is reached, but you're not stopping now, are you?",
	},

	{
		key: "Dagens mål er nådd, litt til?",
		nn:  "Dagens mål er nådd, litt til?",
		nb:  "Dagens mål er nådd, litt til?",
		en:  "Today's goal is reached, a little more?",
	},

	{
		key: "40 rette i dag bøter rekkja.",
		nn:  "40 rette i dag bøter rekkja.",
		nb:  "40 riktige i dag bøter rekken.",
		en:  "40 right today repairs your streak.",
	},

	{
		key: "60 rette i dag bøter rekkja.",
		nn:  "60 rette i dag bøter rekkja.",
		nb:  "60 riktige i dag bøter rekken.",
		en:  "60 right today repairs your streak.",
	},

	{
		key: "80 rette i dag bøter rekkja.",
		nn:  "80 rette i dag bøter rekkja.",
		nb:  "80 riktige i dag bøter rekken.",
		en:  "80 right today repairs your streak.",
	},

	{
		key: "No blir det spanande.",
		nn:  "No blir det spanande.",
		nb:  "Nå blir det spennende.",
		en:  "Now it gets exciting.",
	},

	{
		key: "Du er på veg.",
		nn:  "Du er på veg.",
		nb:  "Du er på vei.",
		en:  "You're on your way.",
	},

	{
		key: "Høyr godt etter no.",
		nn:  "Høyr godt etter no.",
		nb:  "Hør godt etter nå.",
		en:  "Listen closely now.",
	},

	{
		key: "Dette klarar du.",
		nn:  "Dette klarar du.",
		nb:  "Dette klarer du.",
		en:  "You can do this.",
	},

	{
		key: "rein kvart",
		nn:  "rein kvart",
		nb:  "ren kvart",
		en:  "perfect fourth",
	},

	{
		key: "Du er smart",
		nn:  "Du er smart",
		nb:  "Du er smart",
		en:  "You're smart",
	},

	{
		key: "vesle sekst",
		nn:  "vesle sekst",
		nb:  "liten sekst",
		en:  "minor sixth",
	},

	{
		key: "Dine evner veks",
		nn:  "Dine evner veks",
		nb:  "Evnene dine vokser",
		en:  "Your skills are growing!",
	},

	{
		key: "stor sekst",
		nn:  "stor sekst",
		nb:  "stor sekst",
		en:  "major sixth",
	},

	{
		key: "rein kvint",
		nn:  "rein kvint",
		nb:  "ren kvint",
		en:  "perfect fifth",
	},

	{
		key: "stor septim",
		nn:  "stor septim",
		nb:  "stor septim",
		en:  "major seventh",
	},

	{
		key: "komma No fekk du ein 2-ar!",
		nn:  "komma No fekk du ein 2-ar!",
		nb:  "komma Nå fikk du en 2-er!",
		en:  "komma Now you got a 2!",
	},

	{
		key: "komma No fekk du ein 3-ar!",
		nn:  "komma No fekk du ein 3-ar!",
		nb:  "komma Nå fikk du en 3-er!",
		en:  "komma Now you got a 3!",
	},

	{
		key: "komma No fekk du ein 4-ar!",
		nn:  "komma No fekk du ein 4-ar!",
		nb:  "komma Nå fikk du en 4-er!",
		en:  "komma Now you got a 4!",
	},

	{
		key: "komma No fekk du ein 5-ar!",
		nn:  "komma No fekk du ein 5-ar!",
		nb:  "komma Nå fikk du en 5-er!",
		en:  "komma Now you got a 5!",
	},

	{
		key: "komma No fekk du ein 6-ar!",
		nn:  "komma No fekk du ein 6-ar!",
		nb:  "komma Nå fikk du en 6-er!",
		en:  "komma Now you got a 6!",
	},

	{
		key: "fall2 ",
		nn:  "fall2 ",
		nb:  "fall2 ",
		en:  "fall2 ",
	},

	{
		key: "Nivå ",
		nn:  "Nivå ",
		nb:  "Nivå ",
		en:  "Level ",
	},

	{
		key: "Det var ein | ",
		nn:  "Det var ein | ",
		nb:  "Det var en | ",
		en:  "It was a | ",
	},

	{
		key: "Nytt intervall. ",
		nn:  "Nytt intervall. ",
		nb:  "Nytt intervall. ",
		en:  "New interval. ",
	},

	{
		key: ". Lytt godt.",
		nn:  ". Lytt godt.",
		nb:  ". Lytt godt.",
		en:  ". Listen well.",
	},

	{
		key: "Gratulerer. No er du ",
		nn:  "Gratulerer. No er du ",
		nb:  "Gratulerer. Nå er du ",
		en:  "Congratulations. You are now ",
	},

	{
		key: ". Det kler deg.",
		nn:  ". Det kler deg.",
		nb:  ". Det kler deg.",
		en:  ". It suits you.",
	},

	{
		key: "Du treng 80 %.",
		nn:  "Du treng 80 %.",
		nb:  "Du trenger 80 %.",
		en:  "You need 80 %.",
	},

	{
		key: "komma Endeleg!",
		nn:  "komma Endeleg!",
		nb:  "komma Endelig!",
		en:  "komma At last!",
	},

	{
		key: "komma Bra!",
		nn:  "komma Bra!",
		nb:  "komma Bra!",
		en:  "komma Good!",
	},

	{
		key: "komma Sånn, ja!",
		nn:  "komma Slik, ja!",
		nb:  "komma Sånn, ja!",
		en:  "komma That's it!",
	},

	{
		key: "komma Strålande!",
		nn:  "komma Strålande!",
		nb:  "komma Strålende!",
		en:  "komma Brilliant!",
	},

	{
		key: "komma Fantastisk!",
		nn:  "komma Fantastisk!",
		nb:  "komma Fantastisk!",
		en:  "komma Fantastic!",
	},

	{
		key: "komma Utruleg!",
		nn:  "komma Utruleg!",
		nb:  "komma Utrolig!",
		en:  "komma Incredible!",
	},

	{
		key: "komma Gull!",
		nn:  "komma Gull!",
		nb:  "komma Gull!",
		en:  "komma Gold!",
	},

	{
		key: "komma Ny rekord!",
		nn:  "komma Ny rekord!",
		nb:  "komma Ny rekord!",
		en:  "komma New record!",
	},

	{
		key: "komma Rekordjakt",
		nn:  "komma Rekordjakt",
		nb:  "komma Rekordjakt",
		en:  "komma Record hunt",
	},

	{
		key: "komma Du er elektrisk!",
		nn:  "komma Du er elektrisk!",
		nb:  "komma Du er elektrisk!",
		en:  "komma You're electric!",
	},

	{
		key: "komma Trippel!",
		nn:  "komma Trippel!",
		nb:  "komma Trippel!",
		en:  "komma Triple!",
	},

	{
		key: "komma Jackpot!",
		nn:  "komma Jackpot!",
		nb:  "komma Jackpot!",
		en:  "komma Jackpot!",
	},

	{
		key: "komma Flott!",
		nn:  "komma Flott!",
		nb:  "komma Flott!",
		en:  "komma Great!",
	},

	{
		key: "komma Knallbra!",
		nn:  "komma Knallbra!",
		nb:  "komma Knallbra!",
		en:  "komma Awesome!",
	},

	{
		key: "komma Rått!",
		nn:  "komma Rått!",
		nb:  "komma Rått!",
		en:  "komma Wicked!",
	},

	{
		key: "komma Nivå %d",
		nn:  "komma Nivå %d",
		nb:  "komma Nivå %d",
		en:  "komma Level %d",
	},

	{
		key: "Minor seven",
		nn:  "Minor seven",
		nb:  "Minor seven",
		en:  "Minor seven",
	},

	{
		key: "Major seven",
		nn:  "Major seven",
		nb:  "Major seven",
		en:  "Major seven",
	},

	{
		key: " flat",
		nn:  " flat",
		nb:  " flat",
		en:  " flat",
	},

	{
		key: "ærs",
		nn:  "ærs",
		nb:  "ærs",
		en:  "ærs",
	},
}
