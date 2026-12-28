package localization

// The game's texts, whole, in its four languages. Made from
// localization.txt by «go run ./cmd/texts -apply»: rewrite a text
// there, not here.

var catalog = []wholeText{
	// ---- answer.go ----

	{
		key: "Feil!",
		nn:  "Feil!",
		nb:  "Feil!",
		en:  "Wrong!",
		fr:  "Faux\u202f!",
	},

	{
		key: "Grunntonen?",
		nn:  "Grunntonen?",
		nb:  "Grunntonen?",
		en:  "The root?",
		fr:  "La fondamentale\u202f?",
	},

	// ---- blitz.go ----

	{
		key: "Nivå %d",
		nn:  "Nivå %d",
		nb:  "Nivå %d",
		en:  "Level %d",
		fr:  "Niveau %d",
	},

	{
		key: "komma ",
		nn:  "komma ",
		nb:  "komma ",
		en:  "komma ",
		fr:  "komma ",
	},

	{
		key: "Nivå-ord",
		nn:  "Nivå-ord",
		nb:  "Nivå-ord",
		en:  "Nivå-ord",
		fr:  "Nivå-ord",
	},

	{
		key: "Nytt: ",
		nn:  "Nytt: ",
		nb:  "Nytt: ",
		en:  "New: ",
		fr:  "Nouveau\u202f: ",
	},

	{
		key: "Kjapp deg!",
		nn:  "Kjapp deg!",
		nb:  "Kjapp deg!",
		en:  "Hurry up!",
		fr:  "Plus vite\u202f!",
	},

	// ---- cards.go ----

	{
		key: "om 1 minutt",
		nn:  "om 1 minutt",
		nb:  "om 1 minutt",
		en:  "in 1 minute",
		fr:  "dans 1 minute",
	},

	{
		key: "om %d minutt",
		nn:  "om %d minutt",
		nb:  "om %d minutter",
		en:  "in %d minutes",
		fr:  "dans %d minutes",
	},

	{
		key: "om %d timar",
		nn:  "om %d timar",
		nb:  "om %d timer",
		en:  "in %d hours",
		fr:  "dans %d heures",
	},

	{
		key: "om 1 time",
		nn:  "om 1 time",
		nb:  "om 1 time",
		en:  "in 1 hour",
		fr:  "dans 1 heure",
	},

	{
		key: "om %d dagar",
		nn:  "om %d dagar",
		nb:  "om %d dager",
		en:  "in %d days",
		fr:  "dans %d jours",
	},

	// ---- collection.go ----

	{
		key: "F-nøkkel",
		nn:  "F-nøkkel",
		nb:  "F-nøkkel",
		en:  "Bass clef",
		fr:  "Clé de fa",
	},

	// ---- draw.go ----

	{
		key: "vesle ...",
		nn:  "vesle ...",
		nb:  "liten ...",
		en:  "minor ...",
		fr:  "… mineure",
	},

	{
		key: "Hald fram",
		nn:  "Hald fram",
		nb:  "Fortsett",
		en:  "Continue",
		fr:  "Continuer",
	},

	{
		key: "Høyr skilnaden",
		nn:  "Høyr skilnaden",
		nb:  "Hør forskjellen",
		en:  "Hear the difference",
		fr:  "Écouter la différence",
	},

	{
		key: "Hopp over bonus",
		nn:  "Hopp over bonus",
		nb:  "Hopp over bonus",
		en:  "Skip bonus",
		fr:  "Passer le bonus",
	},

	{
		key: "Avslutt spelet",
		nn:  "Avslutt spelet",
		nb:  "Avslutt spillet",
		en:  "End game",
		fr:  "Terminer la partie",
	},

	{
		key: "Sjå resultatet",
		nn:  "Sjå utfallet",
		nb:  "Se utfallet",
		en:  "See the result",
		fr:  "Voir le résultat",
	},

	{
		key: "Fri øving",
		nn:  "Fri øving",
		nb:  "Fri øving",
		en:  "Free practice",
		fr:  "Exercice libre",
	},

	{
		key: "Tempo %d",
		nn:  "Tempo %d",
		nb:  "Tempo %d",
		en:  "Tempo %d",
		fr:  "Tempo %d",
	},

	{
		key: "Høgre",
		nn:  "Høgre",
		nb:  "Høyre",
		en:  "Right",
		fr:  "Droite",
	},

	{
		key: " kryss",
		nn:  " kryss",
		nb:  " kryss",
		en:  " sharps",
		fr:  " dièses",
	},

	{
		key: "Faste forteikn",
		nn:  "Faste forteikn",
		nb:  "Faste fortegn",
		en:  "Key signatures",
		fr:  "Armures",
	},

	// ---- exercise_mac.go ----

	{
		key: "Strålande!",
		nn:  "Strålande!",
		nb:  "Strålende!",
		en:  "Brilliant!",
		fr:  "Brillant\u202f!",
	},

	// ---- exercisebuttons.go ----

	{
		key: "Spel om att",
		nn:  "Spel om",
		nb:  "Spill igjen",
		en:  "Play again",
		fr:  "Rejouer",
	},

	// ---- fonts.go ----

	{
		key: "heim.logo.ståande",
		nn:  "heim.logo.ståande",
		nb:  "hjem.logo.ståande",
		en:  "home.logo.ståande",
		fr:  "heim.logo.ståande",
	},

	{
		key: "Gehør",
		nn:  "Gehør",
		nb:  "Gehør",
		en:  "Gehør",
		fr:  "Gehør",
	},

	{
		key: "ehør",
		nn:  "ehør",
		nb:  "ehør",
		en:  "ehør",
		fr:  "ehør",
	},

	// ---- gameover.go ----

	{
		key: "Ein gong til",
		nn:  "Ein gong til",
		nb:  "En gang til",
		en:  "Once more",
		fr:  "Encore une fois",
	},

	// ---- gameparts.go ----

	{
		key: "Ny rekord!",
		nn:  "Ny rekord!",
		nb:  "Ny rekord!",
		en:  "New record!",
		fr:  "Nouveau record\u202f!",
	},

	{
		key: "rekord %d",
		nn:  "rekord %d",
		nb:  "rekord %d",
		en:  "record %d",
		fr:  "record %d",
	},

	{
		key: "lengste kombo",
		nn:  "lengste kombo",
		nb:  "lengste kombo",
		en:  "longest combo",
		fr:  "meilleur combo",
	},

	// ---- habit.go ----

	{
		key: "Ny dag",
		nn:  "Ny dag",
		nb:  "Ny dag",
		en:  "New day",
		fr:  "Nouveau jour",
	},

	{
		key: "Dagens mål!",
		nn:  "Dagens mål!",
		nb:  "Dagens mål!",
		en:  "Today's goal!",
		fr:  "Objectif du jour\u202f!",
	},

	{
		key: "Læraren har bøtt rekkja di!",
		nn:  "Læraren har bøtt rekkja di!",
		nb:  "Læreren har bøtt rekken din!",
		en:  "Your teacher has repaired your streak!",
		fr:  "Ton prof a réparé ta série\u202f!",
	},

	{
		key: "Rekkja er bøtt!",
		nn:  "Rekkja er bøtt!",
		nb:  "Rekken er bøtt!",
		en:  "Streak repaired!",
		fr:  "Série réparée\u202f!",
	},

	// ---- home.go ----

	{
		key: "heim.notelinjer.marg.ståande",
		nn:  "heim.notelinjer.marg.ståande",
		nb:  "hjem.notelinjer.marg.ståande",
		en:  "home.notelinjer.marg.ståande",
		fr:  "heim.notelinjer.marg.ståande",
	},

	{
		key: "heim.logo.ned.ståande",
		nn:  "heim.logo.ned.ståande",
		nb:  "hjem.logo.ned.ståande",
		en:  "home.logo.ned.ståande",
		fr:  "heim.logo.ned.ståande",
	},

	// ---- homecards.go ----

	{
		key: "Det du har lært, att før du gløymer det.",
		nn:  "Det du har lært, kjem attende før du får gløymd det.",
		nb:  "Det du har lært, kommer tilbake før du får glemt det.",
		en:  "What you have learned, again before you forget it.",
		fr:  "Ce que tu as appris, juste avant que tu l’oublies.",
	},

	{
		key: "Ingen kort enno. Ta ein leksjon først.",
		nn:  "Inkje kort enno. Ta ein leksjon først.",
		nb:  "Intet kort ennå. Ta en leksjon først.",
		en:  "No cards yet. Take a lesson first.",
		fr:  "Pas encore de cartes. Fais d’abord une leçon.",
	},

	{
		key: "Vekeprøva er klar",
		nn:  "Vekeprøva er klar",
		nb:  "Ukeprøven er klar",
		en:  "This week's test is ready",
		fr:  "Le test de la semaine est prêt",
	},

	{
		key: "Ingenting no. Neste kort ",
		nn:  "Ingenting no. Neste kort ",
		nb:  "Ingenting nå. Neste kort ",
		en:  "Nothing now. Next card ",
		fr:  "Rien pour l’instant. Prochaine carte ",
	},

	{
		key: "%d kort er klare no",
		nn:  "%d kort er klare no",
		nb:  "%d kort er klare nå",
		en:  "%d cards are ready now",
		fr:  "%d cartes sont prêtes",
	},

	{
		key: "Medaljene dine.",
		nn:  "Heidersteikna dine.",
		nb:  "Medaljene dine.",
		en:  "Your medals.",
		fr:  "Tes médailles.",
	},

	{
		key: "Det du forvekslar oftast.",
		nn:  "Det du forvekslar oftast.",
		nb:  "Det du forveksler oftest.",
		en:  "What you mix up most.",
		fr:  "Ce que tu confonds le plus.",
	},

	{
		key: "Medaljene dine og det du forvekslar oftast.",
		nn:  "Heidersteikna dine og det du forvekslar oftast.",
		nb:  "Medaljene dine og det du forveksler oftest.",
		en:  "Your medals and what you mix up most.",
		fr:  "Tes médailles et ce que tu confonds le plus.",
	},

	// ---- lead.go ----

	{
		key: "Trippel!",
		nn:  "Trippel!",
		nb:  "Trippel!",
		en:  "Triple!",
		fr:  "Triple\u202f!",
	},

	// ---- lesson.go ----

	{
		key: "Neste leksjon",
		nn:  "Neste leksjon",
		nb:  "Neste leksjon",
		en:  "Next lesson",
		fr:  "Leçon suivante",
	},

	// ---- luck.go ----

	{
		key: "Jackpot!",
		nn:  "Jackpot!",
		nb:  "Jackpot!",
		en:  "Jackpot!",
		fr:  "Jackpot\u202f!",
	},

	{
		key: "Rått!",
		nn:  "Rått!",
		nb:  "Rått!",
		en:  "Wicked!",
		fr:  "Énorme\u202f!",
	},

	{
		key: "Knallbra!",
		nn:  "Knallbra!",
		nb:  "Knallbra!",
		en:  "Awesome!",
		fr:  "Génial\u202f!",
	},

	{
		key: "Flott!",
		nn:  "Flott!",
		nb:  "Flott!",
		en:  "Great!",
		fr:  "Super\u202f!",
	},

	// ---- mac.go ----

	{
		key: "mac.piano.høgd",
		nn:  "mac.piano.høgd",
		nb:  "mac.piano.høgd",
		en:  "mac.piano.høgd",
		fr:  "mac.piano.høgd",
	},

	// ---- medals.go ----

	{
		key: "Sølv",
		nn:  "Sølv",
		nb:  "Sølv",
		en:  "Silver",
		fr:  "Argent",
	},

	{
		key: "Ny medalje!",
		nn:  "Nytt heidersteikn!",
		nb:  "Ny medalje!",
		en:  "New medal!",
		fr:  "Nouvelle médaille\u202f!",
	},

	// ---- newversion.go ----

	{
		key: "Ny versjon",
		nn:  "Ny versjon",
		nb:  "Ny versjon",
		en:  "New version",
		fr:  "Nouvelle version",
	},

	{
		key: "Hentar …",
		nn:  "Hentar …",
		nb:  "Henter …",
		en:  "Fetching …",
		fr:  "Téléchargement…",
	},

	// ---- nopicture.go ----

	{
		key: "Gehør får ikkje til å vise noko på denne telefonen, og må " +
			"lukke seg.",
		nn: "Gehør får ikkje til å vise noko på denne telefonen, og må " +
			"lukke seg.",
		nb: "Gehør får ikke til å vise noe på denne telefonen, og må lukke " +
			"seg.",
		en: "Gehør can’t show anything on this phone, and has to close.",
		fr: "Le jeu n’arrive à rien afficher sur ce téléphone et doit se " +
			"fermer.",
	},

	{
		key: "Gehør mista biletet og må lukke seg. Det du har gjort, er " +
			"lagra. Opne spelet på nytt.",
		nn: "Gehør mista biletet og må lukke seg. Det du har gjort, er " +
			"lagra. Opne spelet på nytt.",
		nb: "Gehør mistet bildet og må lukke seg. Det du har gjort, er " +
			"lagret. Åpne spillet på nytt.",
		en: "Gehør lost its picture and has to close. What you have done is " +
			"saved. Open the game again.",
		fr: "Le jeu a perdu l’image et doit se fermer. Ce que tu as fait " +
			"est enregistré. Rouvre-le.",
	},

	{
		key: "Lukk Gehør",
		nn:  "Lukk Gehør",
		nb:  "Lukk Gehør",
		en:  "Close Gehør",
		fr:  "Fermer le jeu",
	},

	{
		key: "Telefonen er full, og Gehør får ikkje plass til filene sine. " +
			"Frigjer %d MB og opne spelet på nytt. Det du har gjort, er " +
			"lagra.",
		nn: "Telefonen er full, og Gehør får ikkje plass til filene sine. " +
			"Frigjer %d MB og opne spelet på nytt. Det du har gjort, er " +
			"lagra.",
		nb: "Telefonen er full, og Gehør får ikke plass til filene sine. " +
			"Frigjør %d MB og åpne spillet på nytt. Det du har gjort, er " +
			"lagret.",
		en: "The phone is full, and there is no room for Gehør’s files. " +
			"Free %d MB and open the game again. What you have done is " +
			"saved.",
		fr: "Le téléphone est plein, et le jeu n’a pas la place pour ses " +
			"fichiers. Libère %d Mo et rouvre le jeu. Ce que tu as fait est " +
			"enregistré.",
	},

	{
		key: "Gehør får ikkje lese filene sine og må lukke seg. Start " +
			"telefonen på nytt, og opne spelet igjen. Det du har gjort, er " +
			"lagra.",
		nn: "Gehør får ikkje lese filene sine og må lukke seg. Start " +
			"telefonen på nytt, og opne spelet igjen. Det du har gjort, er " +
			"lagra.",
		nb: "Gehør får ikke lest filene sine og må lukke seg. Start " +
			"telefonen på nytt, og åpne spillet igjen. Det du har gjort, er " +
			"lagret.",
		en: "Gehør can’t read its files and has to close. Restart the phone " +
			"and open the game again. What you have done is saved.",
		fr: "Le jeu n’arrive pas à lire ses fichiers et doit se fermer. " +
			"Redémarre le téléphone et rouvre le jeu. Ce que tu as fait est " +
			"enregistré.",
	},

	// ---- pages.go ----

	{
		key: "Halvt steg",
		nn:  "Halvt steg",
		nb:  "Halvt steg",
		en:  "Half step",
		fr:  "Demi-ton",
	},

	{
		key: "Heilt steg",
		nn:  "Heilt steg",
		nb:  "Helt steg",
		en:  "Whole step",
		fr:  "Ton",
	},

	// ---- praise.go ----

	{
		key: "Bra!",
		nn:  "Bra!",
		nb:  "Bra!",
		en:  "Good!",
		fr:  "Bien\u202f!",
	},

	{
		key: "Sånn, ja!",
		nn:  "Slik, ja!",
		nb:  "Sånn, ja!",
		en:  "That's it!",
		fr:  "Voilà\u202f!",
	},

	{
		key: "Fantastisk!",
		nn:  "Fantastisk!",
		nb:  "Fantastisk!",
		en:  "Fantastic!",
		fr:  "Fantastique\u202f!",
	},

	{
		key: "Utruleg!",
		nn:  "Utruleg!",
		nb:  "Utrolig!",
		en:  "Incredible!",
		fr:  "Incroyable\u202f!",
	},

	// ---- programs.go ----

	{
		key: "forstørra sekund",
		nn:  "forstørra sekund",
		nb:  "forstørret sekund",
		en:  "augmented second",
		fr:  "seconde augmentée",
	},

	{
		key: "forminska ters",
		nn:  "forminska ters",
		nb:  "forminsket ters",
		en:  "diminished third",
		fr:  "tierce diminuée",
	},

	{
		key: "forstørra ters",
		nn:  "forstørra ters",
		nb:  "forstørret ters",
		en:  "augmented third",
		fr:  "tierce augmentée",
	},

	{
		key: "forminska kvart",
		nn:  "forminska kvart",
		nb:  "forminsket kvart",
		en:  "diminished fourth",
		fr:  "quarte diminuée",
	},

	{
		key: "forstørra kvart",
		nn:  "forstørra kvart",
		nb:  "forstørret kvart",
		en:  "augmented fourth",
		fr:  "quarte augmentée",
	},

	{
		key: "forminska kvint",
		nn:  "forminska kvint",
		nb:  "forminsket kvint",
		en:  "diminished fifth",
		fr:  "quinte diminuée",
	},

	{
		key: "forstørra kvint",
		nn:  "forstørra kvint",
		nb:  "forstørret kvint",
		en:  "augmented fifth",
		fr:  "quinte augmentée",
	},

	{
		key: "forminska sekst",
		nn:  "forminska sekst",
		nb:  "forminsket sekst",
		en:  "diminished sixth",
		fr:  "sixte diminuée",
	},

	{
		key: "forstørra sekst",
		nn:  "forstørra sekst",
		nb:  "forstørret sekst",
		en:  "augmented sixth",
		fr:  "sixte augmentée",
	},

	{
		key: "forminska septim",
		nn:  "forminska septim",
		nb:  "forminsket septim",
		en:  "diminished seventh",
		fr:  "septième diminuée",
	},

	{
		key: "forminska oktav",
		nn:  "forminska oktav",
		nb:  "forminsket oktav",
		en:  "diminished octave",
		fr:  "octave diminuée",
	},

	{
		key: "forstørra",
		nn:  "forstørra",
		nb:  "forstørret",
		en:  "augmented",
		fr:  "augmenté",
	},

	{
		key: "naturleg moll",
		nn:  "naturleg moll",
		nb:  "naturlig moll",
		en:  "natural minor",
		fr:  "mineur naturel",
	},

	{
		key: "harmonisk moll",
		nn:  "harmonisk moll",
		nb:  "harmonisk moll",
		en:  "harmonic minor",
		fr:  "mineur harmonique",
	},

	{
		key: "melodisk moll",
		nn:  "melodisk moll",
		nb:  "melodisk moll",
		en:  "melodic minor",
		fr:  "mineur mélodique",
	},

	{
		key: "Frå kvint og oktav til alle tolv intervalla, i G- og F-nøkkel.",
		nn:  "Frå kvint og oktav til alle tolv intervalla, i G- og F-nøkkel.",
		nb: "Fra kvint og oktav til alle tolv intervallene, i G- og " +
			"F-nøkkel.",
		en: "From fifth and octave to all twelve intervals, in treble and " +
			"bass clef.",
		fr: "De la quinte et l’octave aux douze intervalles, en clé de sol " +
			"et en clé de fa.",
	},

	{
		key: "G-nøkkel",
		nn:  "G-nøkkel",
		nb:  "G-nøkkel",
		en:  "Treble clef",
		fr:  "Clé de sol",
	},

	{
		key: "Les utan lyd",
		nn:  "Les utan lyd",
		nb:  "Les uten lyd",
		en:  "Read in silence",
		fr:  "Lire sans le son",
	},

	{
		key: "Neste steg",
		nn:  "Neste steg",
		nb:  "Neste steg",
		en:  "Next step",
		fr:  "Degré suivant",
	},

	{
		key: "Tonekjønn",
		nn:  "Tonekjønn",
		nb:  "Tonekjønn",
		en:  "Major or minor",
		fr:  "Majeur ou mineur",
	},

	{
		key: "Dur mot moll på gehør, og dei sju tonetrinna.",
		nn:  "Dur eller moll på gehør, og dei sju tonetrinna.",
		nb:  "Dur eller moll på gehør, og de sju tonetrinnene.",
		en:  "Major against minor by ear, and the seven scale degrees.",
		fr:  "Majeur ou mineur à l’oreille, et les sept degrés de la gamme.",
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
		fr: "De la quinte et l’octave aux douze intervalles, ascendants, " +
			"descendants et harmoniques.",
	},

	{
		key: "Rein kvint og rein oktav",
		nn:  "Rein kvint og rein oktav",
		nb:  "Ren kvint og ren oktav",
		en:  "Perfect fifth and perfect octave",
		fr:  "Quinte juste et octave juste",
	},

	{
		key: "Stor ters og rein kvint",
		nn:  "Stor ters og rein kvint",
		nb:  "Stor ters og ren kvint",
		en:  "Major third and perfect fifth",
		fr:  "Tierce majeure et quinte juste",
	},

	{
		key: "Rein kvart og rein kvint",
		nn:  "Rein kvart og rein kvint",
		nb:  "Ren kvart og ren kvint",
		en:  "Perfect fourth and perfect fifth",
		fr:  "Quarte juste et quinte juste",
	},

	{
		key: "Kvart, kvint og oktav",
		nn:  "Kvart, kvint og oktav",
		nb:  "Kvart, kvint og oktav",
		en:  "Fourth, fifth and octave",
		fr:  "Quarte, quinte et octave",
	},

	{
		key: "Ters, kvart, kvint og oktav",
		nn:  "Ters, kvart, kvint og oktav",
		nb:  "Ters, kvart, kvint og oktav",
		en:  "Third, fourth, fifth and octave",
		fr:  "Tierce, quarte, quinte et octave",
	},

	{
		key: "Vesle og store ters",
		nn:  "Vesle og store ters",
		nb:  "Liten og stor ters",
		en:  "Minor and major third",
		fr:  "Tierce mineure ou majeure",
	},

	{
		key: "Vesle og store sekund",
		nn:  "Vesle og store sekund",
		nb:  "Liten og stor sekund",
		en:  "Minor and major second",
		fr:  "Seconde mineure ou majeure",
	},

	{
		key: "Sekundar og tersar",
		nn:  "Sekundar og tersar",
		nb:  "Sekunder og terser",
		en:  "Seconds and thirds",
		fr:  "Secondes et tierces",
	},

	{
		key: "Tritonus mellom kvart og kvint",
		nn:  "Tritonus mellom kvart og kvint",
		nb:  "Tritonus mellom kvart og kvint",
		en:  "Tritone between fourth and fifth",
		fr:  "Triton, entre quarte et quinte",
	},

	{
		key: "Vesle og store sekst",
		nn:  "Vesle og store sekst",
		nb:  "Liten og stor sekst",
		en:  "Minor and major sixth",
		fr:  "Sixte mineure ou majeure",
	},

	{
		key: "Vesle og store septim",
		nn:  "Vesle og store septim",
		nb:  "Liten og stor septim",
		en:  "Minor and major seventh",
		fr:  "Septième mineure ou majeure",
	},

	{
		key: "Sekstar og septimar",
		nn:  "Sekstar og septimar",
		nb:  "Sekster og septimer",
		en:  "Sixths and sevenths",
		fr:  "Sixtes et septièmes",
	},

	{
		key: "Alle intervall oppover",
		nn:  "Alle intervall oppover",
		nb:  "Alle intervaller oppover",
		en:  "All intervals ascending",
		fr:  "Tous les intervalles ascendants",
	},

	{
		key: "Alle intervall nedover",
		nn:  "Alle intervall nedover",
		nb:  "Alle intervaller nedover",
		en:  "All intervals descending",
		fr:  "Tous les intervalles descendants",
	},

	{
		key: "Alle intervall i samklang",
		nn:  "Alle intervall i samklang",
		nb:  "Alle intervaller i samklang",
		en:  "All intervals harmonic",
		fr:  "Tous les intervalles harmoniques",
	},

	{
		key: "Les: sekundar og tersar",
		nn:  "Les: sekundar og tersar",
		nb:  "Les: sekunder og terser",
		en:  "Read: seconds and thirds",
		fr:  "Lire\u202f: secondes et tierces",
	},

	{
		key: "Les: tersar og kvartar",
		nn:  "Les: tersar og kvartar",
		nb:  "Les: terser og kvarter",
		en:  "Read: thirds and fourths",
		fr:  "Lire\u202f: tierces et quartes",
	},

	{
		key: "Les: kvartar og kvintar",
		nn:  "Les: kvartar og kvintar",
		nb:  "Les: kvarter og kvinter",
		en:  "Read: fourths and fifths",
		fr:  "Lire\u202f: quartes et quintes",
	},

	{
		key: "Les: sekstar og septimar",
		nn:  "Les: sekstar og septimar",
		nb:  "Les: sekster og septimer",
		en:  "Read: sixths and sevenths",
		fr:  "Lire\u202f: sixtes et septièmes",
	},

	{
		key: "Les: septimar og oktav",
		nn:  "Les: septimar og oktav",
		nb:  "Les: septimer og oktav",
		en:  "Read: sevenths and octave",
		fr:  "Lire\u202f: septièmes et octave",
	},

	{
		key: "Les: alle forstørra og forminska",
		nn:  "Les: alle forstørra og forminska",
		nb:  "Les: alle forstørret og forminsket",
		en:  "Read: all augmented and diminished",
		fr:  "Lire\u202f: augmentés et diminués",
	},

	{
		key: "Intervalla i F-nøkkel, to oktavar lågare: frå kvint og oktav " +
			"til alle tolv.",
		nn: "Intervalla i F-nøkkel, to oktavar lågare.",
		nb: "Intervallene i F-nøkkel, to oktaver lavere",
		en: "The intervals in bass clef, two octaves lower.",
		fr: "Les intervalles en clé de fa, deux octaves plus bas.",
	},

	{
		key: "Halvt steg mot heilt steg på ein stige, før notelinja.",
		nn:  "Halvt steg mot heilt steg på ein stige, før notelinja.",
		nb:  "Halvt steg mot helt steg på en stige, før notelinja.",
		en:  "Half step against whole step on a ladder, before the staff.",
		fr:  "Demi-ton ou ton, sur une échelle, avant de passer à la portée.",
	},

	{
		key: "Begge nøklane",
		nn:  "Begge nøklane",
		nb:  "Begge nøklene",
		en:  "Both clefs",
		fr:  "Les deux clés",
	},

	{
		key: "Sjå notane og bestem intervallet, så lyder det som fasit.",
		nn:  "Sjå notane og bestem intervallet, så lyder det som fasit.",
		nb:  "Se notene og bestem intervallet, så lyder det som fasit.",
		en: "Read the notes and name the interval; then it sounds as the " +
			"answer.",
		fr: "Lis les notes et nomme l’intervalle\u202f; il sonne ensuite, " +
			"en guise de corrigé.",
	},

	{
		key: "Kvartar og kvintar",
		nn:  "Kvartar og kvintar",
		nb:  "Kvarter og kvinter",
		en:  "Fourths and fifths",
		fr:  "Quartes et quintes",
	},

	{
		key: "Alle intervall",
		nn:  "Alle intervall",
		nb:  "Alle intervaller",
		en:  "All intervals",
		fr:  "Tous les intervalles",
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
		fr: "Les accords de trois sons d’abord, puis les accords sus et les " +
			"accords de septième. Arpégés avant d’être plaqués.",
	},

	{
		key: "Dur og moll, broten akkord",
		nn:  "Dur og moll, broten akkord",
		nb:  "Dur og moll, brutt akkord",
		en:  "Major and minor, broken chord",
		fr:  "Majeur et mineur, arpégés",
	},

	{
		key: "Dur og moll, samklang",
		nn:  "Dur og moll, samklang",
		nb:  "Dur og moll, samklang",
		en:  "Major and minor, block chord",
		fr:  "Majeur et mineur, plaqués",
	},

	{
		key: "Dur, moll og forminska",
		nn:  "Dur, moll og forminska",
		nb:  "Dur, moll og forminsket",
		en:  "Major, minor and diminished",
		fr:  "Majeur, mineur et diminué",
	},

	{
		key: "Dur, moll og forstørra",
		nn:  "Dur, moll og forstørra",
		nb:  "Dur, moll og forstørret",
		en:  "Major, minor and augmented",
		fr:  "Majeur, mineur et augmenté",
	},

	{
		key: "Dei fire treklangane",
		nn:  "Dei fire treklangane",
		nb:  "De fire treklangene",
		en:  "The four triads",
		fr:  "Les quatre accords de trois sons",
	},

	{
		key: "Sus4 og sus2 mot dur",
		nn:  "Sus4 og sus2 mot dur",
		nb:  "Sus4 og sus2 mot dur",
		en:  "Sus4 and sus2 against major",
		fr:  "Sus4 et sus2 face au majeur",
	},

	{
		key: "Treklangar og sus-akkordar",
		nn:  "Treklangar og sus-akkordar",
		nb:  "Treklanger og sus-akkorder",
		en:  "Triads and sus chords",
		fr:  "Accords de 3 sons et sus",
	},

	{
		key: "Dur og dominantseptim",
		nn:  "Dur og dominantseptim",
		nb:  "Dur og dominantseptim",
		en:  "Major and dominant seventh",
		fr:  "Majeur et septième de dominante",
	},

	{
		key: "Dominantseptim og maj7",
		nn:  "Dominantseptim og maj7",
		nb:  "Dominantseptim og maj7",
		en:  "Dominant seventh and maj7",
		fr:  "Septième de dominante et majeur 7",
	},

	{
		key: "Moll7, dominantseptim og maj7",
		nn:  "Moll7, dominantseptim og maj7",
		nb:  "Moll7, dominantseptim og maj7",
		en:  "Min7, dominant seventh and maj7",
		fr:  "Mineur 7, dominante et majeur 7",
	},

	{
		key: "Halvforminska og forminska septim",
		nn:  "Halvforminska og forminska septim",
		nb:  "Halvforminsket og forminsket septim",
		en:  "Half-diminished and diminished seventh",
		fr:  "Demi-diminué et septième diminuée",
	},

	{
		key: "Dei fem firklangane",
		nn:  "Dei fem firklangane",
		nb:  "De fem firklangene",
		en:  "The five seventh chords",
		fr:  "Les cinq accords de septième",
	},

	{
		key: "Alle akkordar",
		nn:  "Alle akkordar",
		nb:  "Alle akkorder",
		en:  "All chords",
		fr:  "Tous les accords",
	},

	{
		key: "Dur og moll i omvending",
		nn:  "Dur og moll i omvending",
		nb:  "Dur og moll i omvending",
		en:  "Major and minor inverted",
		fr:  "Majeur et mineur, renversés",
	},

	{
		key: "Dei fire treklangane i omvending",
		nn:  "Dei fire treklangane i omvending",
		nb:  "De fire treklangene i omvending",
		en:  "The four triads inverted",
		fr:  "Accords de 3 sons renversés",
	},

	{
		key: "Firklangar i omvending",
		nn:  "Firklangar i omvending",
		nb:  "Firklanger i omvending",
		en:  "Seventh chords inverted",
		fr:  "Accords de 7e renversés",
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
		fr: "Le majeur et les trois mineurs, les gammes pentatoniques et " +
			"les modes.",
	},

	{
		key: "Dur og naturleg moll",
		nn:  "Dur og naturleg moll",
		nb:  "Dur og naturlig moll",
		en:  "Major and natural minor",
		fr:  "Majeur et mineur naturel",
	},

	{
		key: "Naturleg og harmonisk moll",
		nn:  "Naturleg og harmonisk moll",
		nb:  "Naturlig og harmonisk moll",
		en:  "Natural and harmonic minor",
		fr:  "Mineur naturel ou harmonique",
	},

	{
		key: "Dei tre mollskalaene",
		nn:  "Dei tre mollskalaene",
		nb:  "De tre mollskalaene",
		en:  "The three minor scales",
		fr:  "Les trois gammes mineures",
	},

	{
		key: "Dur og dei tre mollskalaene",
		nn:  "Dur og dei tre mollskalaene",
		nb:  "Dur og de tre mollskalaene",
		en:  "Major and the three minor scales",
		fr:  "Majeur et les trois mineurs",
	},

	{
		key: "Durpentaton og mollpentaton",
		nn:  "Durpentaton og mollpentaton",
		nb:  "Durpentaton og mollpentaton",
		en:  "Major pentatonic and minor pentatonic",
		fr:  "Pentatonique majeure ou mineure",
	},

	{
		key: "Dur, lydisk og miksolydisk",
		nn:  "Dur, lydisk og miksolydisk",
		nb:  "Dur, lydisk og miksolydisk",
		en:  "Major, Lydian and Mixolydian",
		fr:  "Majeur, lydien et mixolydien",
	},

	{
		key: "Naturleg moll, dorisk og frygisk",
		nn:  "Naturleg moll, dorisk og frygisk",
		nb:  "Naturlig moll, dorisk og frygisk",
		en:  "Natural minor, Dorian and Phrygian",
		fr:  "Mineur naturel, dorien et phrygien",
	},

	{
		key: "Dei sju kyrkjetoneartane",
		nn:  "Dei sju kyrkjetoneartane",
		nb:  "De sju kirketoneartene",
		en:  "The seven church modes",
		fr:  "Les sept modes",
	},

	{
		key: "Alle skalaer oppover",
		nn:  "Alle skalaer oppover",
		nb:  "Alle skalaer oppover",
		en:  "All scales ascending",
		fr:  "Toutes les gammes ascendantes",
	},

	{
		key: "Alle skalaer nedover",
		nn:  "Alle skalaer nedover",
		nb:  "Alle skalaer nedover",
		en:  "All scales descending",
		fr:  "Toutes les gammes descendantes",
	},

	{
		key: "Forteikna til kvar toneart, og den parallelle mollen.",
		nn:  "Forteikna til kvar toneart, og den parallelle mollen.",
		nb:  "Fortegnene til hver toneart, og den parallelle mollen.",
		en:  "The key signature of every key, and its relative minor.",
		fr:  "L’armure de chaque tonalité, et sa relative mineure.",
	},

	{
		key: "Inga eller eitt forteikn",
		nn:  "Inga eller eitt forteikn",
		nb:  "Ingen eller ett fortegn",
		en:  "None or one sharp or flat",
		fr:  "Zéro ou une altération",
	},

	{
		key: "Opp til tre",
		nn:  "Opp til tre",
		nb:  "Opp til tre",
		en:  "Up to three",
		fr:  "Jusqu’à trois",
	},

	{
		key: "Opp til fem",
		nn:  "Opp til fem",
		nb:  "Opp til fem",
		en:  "Up to five",
		fr:  "Jusqu’à cinq",
	},

	{
		key: "Alle toneartane",
		nn:  "Alle toneartane",
		nb:  "Alle toneartene",
		en:  "All the keys",
		fr:  "Toutes les tonalités",
	},

	{
		key: "Høyr ein skala og svar om han går i dur eller moll.",
		nn:  "Høyr ein skala og svar om han går i dur eller moll.",
		nb:  "Hør en skala og svar om den går i dur eller moll.",
		en:  "Hear a scale and answer whether it is major or minor.",
		fr:  "Écoute une gamme et dis si elle est majeure ou mineure.",
	},

	{
		key: "Dur og harmonisk moll",
		nn:  "Dur og harmonisk moll",
		nb:  "Dur og harmonisk moll",
		en:  "Major and harmonic minor",
		fr:  "Majeur et mineur harmonique",
	},

	{
		key: "Dur og melodisk moll",
		nn:  "Dur og melodisk moll",
		nb:  "Dur og melodisk moll",
		en:  "Major and melodic minor",
		fr:  "Majeur et mineur mélodique",
	},

	{
		key: "Høyr ein treklang og svar dur eller moll, slik prøva spør.",
		nn:  "Høyr ein treklang og svar dur eller moll, slik prøva spør.",
		nb:  "Hør en treklang og svar dur eller moll, slik prøven spør.",
		en:  "Hear a triad and answer major or minor, as the exam asks.",
		fr: "Écoute un accord de trois sons et dis s’il est majeur ou " +
			"mineur, comme à l’examen.",
	},

	{
		key: "Dur og moll i samklang",
		nn:  "Dur og moll i samklang",
		nb:  "Dur og moll i samklang",
		en:  "Major and minor i harmonic",
		fr:  "Majeur et mineur, plaqués",
	},

	{
		key: "Dur og moll, brotne",
		nn:  "Dur og moll, brotne",
		nb:  "Dur og moll, brutte",
		en:  "Major and minor, broken",
		fr:  "Majeur et mineur, arpégés",
	},

	{
		key: "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
		nn:  "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
		nb: "En kadens setter tonearten, så kommer én tone: hvilket trinn " +
			"er den?",
		en: "A cadence sets the key, then one tone comes: which degree is " +
			"it?",
		fr: "Une cadence pose la tonalité, puis vient une seule note\u202f: " +
			"quel degré est-ce\u202f?",
	},

	{
		key: "C, E og G",
		nn:  "C, E og G",
		nb:  "C, E og G",
		en:  "C, E and G",
		fr:  "Do, mi et sol",
	},

	{
		key: "C, F og G",
		nn:  "C, F og G",
		nb:  "C, F og G",
		en:  "C, F and G",
		fr:  "Do, fa et sol",
	},

	{
		key: "C, D og E",
		nn:  "C, D og E",
		nb:  "C, D og E",
		en:  "C, D and E",
		fr:  "Do, ré et mi",
	},

	{
		key: "Frå C til G",
		nn:  "Frå C til G",
		nb:  "Fra C til G",
		en:  "From C to G",
		fr:  "De do à sol",
	},

	{
		key: "G, A, H og C",
		nn:  "G, A, H og C",
		nb:  "G, A, H og C",
		en:  "G, A, B and C",
		fr:  "Sol, la, si et do",
	},

	{
		key: "Alle sju i C-dur",
		nn:  "Alle sju i C-dur",
		nb:  "Alle sju i C-dur",
		en:  "All seven in C major",
		fr:  "Les sept degrés en do majeur",
	},

	{
		key: "Alle sju i fleire toneartar",
		nn:  "Alle sju i fleire toneartar",
		nb:  "Alle sju i flere tonearter",
		en:  "All seven in several keys",
		fr:  "Sept degrés, plusieurs tons",
	},

	{
		key: "Høyr ein tone i skalaen, og finn neste steg opp eller ned.",
		nn:  "Høyr ein tone i skalaen, og finn neste steg opp eller ned.",
		nb:  "Hør en tone i skalaen, og finn neste steg opp eller ned.",
		en:  "Hear a tone of the scale, and find the next step up or down.",
		fr: "Écoute une note de la gamme et trouve la suivante, en montant " +
			"ou en descendant.",
	},

	{
		key: "Harmonisk moll",
		nn:  "Harmonisk moll",
		nb:  "Harmonisk moll",
		en:  "Harmonic minor",
		fr:  "Mineur harmonique",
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
		fr: "Une cadence pose la tonalité, puis une autre arrive dans un " +
			"ton voisin\u202f: lequel\u202f?",
	},

	{
		key: "G og F: eitt steg kvar veg",
		nn:  "G og F: eitt steg kvar veg",
		nb:  "G og F: ett steg hver vei",
		en:  "G and F: one step each way",
		fr:  "Sol et fa, voisins de do",
	},

	{
		key: "Les: C, G og F",
		nn:  "Les: C, G og F",
		nb:  "Les: C, G og F",
		en:  "Read: C, G and F",
		fr:  "Lire\u202f: do, sol et fa",
	},

	{
		key: "C og parallellen a-moll",
		nn:  "C og parallellen a-moll",
		nb:  "C og parallellen a-moll",
		en:  "C and its relative, A minor",
		fr:  "Do et sa relative, la mineur",
	},

	{
		key: "G, F og a-moll",
		nn:  "G, F og a-moll",
		nb:  "G, F og a-moll",
		en:  "G, F and A minor",
		fr:  "Sol, fa et la mineur",
	},

	{
		key: "Les: dur og parallellar",
		nn:  "Les: dur og parallellar",
		nb:  "Les: dur og paralleller",
		en:  "Read: major and relatives",
		fr:  "Lire\u202f: majeurs et relatives",
	},

	{
		key: "Mollnaboane a, e og d",
		nn:  "Mollnaboane a, e og d",
		nb:  "Mollnaboene a, e og d",
		en:  "The minor neighbours A, E and D",
		fr:  "Voisins mineurs\u202f: la, mi et ré",
	},

	{
		key: "Alle naboane til C",
		nn:  "Alle naboane til C",
		nb:  "Alle naboene til C",
		en:  "All the neighbours of C",
		fr:  "Tous les tons voisins de do",
	},

	{
		key: "Les: fleire toneartar",
		nn:  "Les: fleire toneartar",
		nb:  "Les: flere tonearter",
		en:  "Read: several keys",
		fr:  "Lire\u202f: plusieurs tonalités",
	},

	{
		key: "Naboane i fleire toneartar",
		nn:  "Naboane i fleire toneartar",
		nb:  "Naboene i flere tonearter",
		en:  "The neighbours in more keys",
		fr:  "Voisins en plusieurs tons",
	},

	{
		key: "Alle intervalla utan ende. Vel sjølv retning og kva intervall " +
			"som er med.",
		nn: "Unedelege intervallar. Vel sjølv retning og kva intervall som " +
			"er med.",
		nb: "Uendelige intervaller. Velg selv retning og hvilke som er med.",
		en: "All the intervals, without end. Choose the direction and which " +
			"intervals are in.",
		fr: "Des intervalles à l’infini. À toi de choisir le sens et les " +
			"intervalles.",
	},

	{
		key: "Alle akkordane utan ende. Vel sjølv kva som er med.",
		nn:  "Uendelege akkordar. Vel sjølv kva som er med.",
		nb:  "Uendelige akkorder. Velg selv hva som er med.",
		en:  "All the chords, without end. Choose which are in.",
		fr:  "Des accords à l’infini. À toi de choisir lesquels.",
	},

	{
		key: "Alle skalaene utan ende. Vel sjølv kva som er med.",
		nn:  "Uendelege skalaer. Vel sjølv kva som er med.",
		nb:  "Uendelige skalaer. Velg selv hva som er med.",
		en:  "All the scales, without end. Choose which are in.",
		fr:  "Des gammes à l’infini. À toi de choisir lesquelles.",
	},

	{
		key: "Alle sju trinna utan ende, i fleire toneartar.",
		nn:  "Sju trinn utan ende, i fleire toneartar.",
		nb:  "Syv trinn uten ende, i flere tonearter.",
		en:  "All seven degrees, without end, in several keys.",
		fr:  "Les sept degrés à l’infini, dans plusieurs tonalités.",
	},

	{
		key: "Alle naboane utan ende, i fleire toneartar.",
		nn:  "Alle naboane utan ende, i fleire toneartar.",
		nb:  "Alle naboene uten ende, i flere tonearter.",
		en:  "All the neighbours, without end, in several keys.",
		fr:  "Les tons voisins à l’infini, dans plusieurs tonalités.",
	},

	// ---- quizhost.go ----

	{
		key: "Ikkje sant?",
		nn:  "Ikkje sant?",
		nb:  "Ikke sant?",
		en:  "Right?",
		fr:  "Pas vrai\u202f?",
	},

	// ---- rank.go ----

	{
		key: "Lærling",
		nn:  "Lærling",
		nb:  "Lærling",
		en:  "Apprentice",
		fr:  "Apprenti",
	},

	// ---- reminder.go ----

	{
		key: "Det er tid for gjentaking.",
		nn:  "Det er tid for gjentaking.",
		nb:  "Det er tid for gjentagelse.",
		en:  "It's time for review.",
		fr:  "C’est l’heure de réviser.",
	},

	{
		key: "Ein liten runde med øyret?",
		nn:  "Ein liten runde med øyret?",
		nb:  "En liten runde med øret?",
		en:  "A quick round for your ear?",
		fr:  "Un petit tour pour l’oreille\u202f?",
	},

	{
		key: "%d dagar på rad. Ein runde i dag òg?",
		nn:  "%d dagar på rad. Ein runde i dag òg?",
		nb:  "%d dager på rad. En runde i dag også?",
		en:  "%d days in a row. A round today too?",
		fr:  "%d jours d’affilée. On remet ça aujourd’hui\u202f?",
	},

	// ---- review.go ----

	{
		key: "kort att",
		nn:  "kort att",
		nb:  "kort igjen",
		en:  "cards left",
		fr:  "à revoir",
	},

	{
		key: "Vekeprøve",
		nn:  "Vekeprøve",
		nb:  "Ukeprøve",
		en:  "Weekly test",
		fr:  "Test de la semaine",
	},

	{
		key: "førre veke",
		nn:  "førre veke",
		nb:  "forrige uke",
		en:  "last week",
		fr:  "semaine dernière",
	},

	{
		key: "Sjå svara",
		nn:  "Sjå svara",
		nb:  "Se svarene",
		en:  "See answers",
		fr:  "Voir les réponses",
	},

	{
		key: "Vidare til korta",
		nn:  "Vidare til korta",
		nb:  "Videre til kortene",
		en:  "On to the cards",
		fr:  "Passer aux cartes",
	},

	// ---- reward.go ----

	{
		key: "rim ",
		nn:  "rim ",
		nb:  "rim ",
		en:  "rim ",
		fr:  "rim ",
	},

	{
		key: "No fekk du ein %d-ar!",
		nn:  "No fekk du ein %d-ar!",
		nb:  "Nå fikk du en %d-er!",
		en:  "Now you got a %d!",
		fr:  "Et %d sur 6 pour toi\u202f!",
	},

	{
		key: "Endeleg!",
		nn:  "Endeleg!",
		nb:  "Endelig!",
		en:  "At last!",
		fr:  "Enfin\u202f!",
	},

	{
		key: "Gull!",
		nn:  "Gull!",
		nb:  "Gull!",
		en:  "Gold!",
		fr:  "Or\u202f!",
	},

	{
		key: "Du er elektrisk!",
		nn:  "Du er elektrisk!",
		nb:  "Du er elektrisk!",
		en:  "You're electric!",
		fr:  "Électrique\u202f!",
	},

	{
		key: "Kombo broten",
		nn:  "Kombo broten",
		nb:  "Kombo brutt",
		en:  "Combo broken",
		fr:  "Combo cassé",
	},

	{
		key: "Stjerne!",
		nn:  "Stjerne!",
		nb:  "Stjerne!",
		en:  "Star!",
		fr:  "Étoile\u202f!",
	},

	// ---- rhythm.go ----

	{
		key: "Ta og ta-ka",
		nn:  "Ta og ta-ka",
		nb:  "Ta og ta-ka",
		en:  "Ta and ta-ka",
		fr:  "Ta et ta-ka",
	},

	{
		key: "Slaget og dei to halvdelane av det.",
		nn:  "Slaget og dei to halvdelane av det.",
		nb:  "Slaget og de to halvdelene av det.",
		en:  "The beat and its two halves.",
		fr:  "Le temps et ses deux moitiés.",
	},

	{
		key: "Tredelt takt",
		nn:  "Tredelt takt",
		nb:  "Tredelt takt",
		en:  "Triple meter",
		fr:  "Mesure ternaire",
	},

	{
		key: "Slaget delt i tre: ta-ka-da.",
		nn:  "Slaget delt i tre: ta-ka-da.",
		nb:  "Slaget delt i tre: ta-ka-da.",
		en:  "The beat in three: ta-ka-da.",
		fr:  "Le temps divisé en trois\u202f: ta-ka-da.",
	},

	{
		key: "Slaget delt i fire: ti-ki-ti-ki.",
		nn:  "Slaget delt på fire: ta-ka-ta-ka.",
		nb:  "Slaget delt på fire: ta-ka-ta-ka.",
		en:  "The beat in four: ta-ka-ta-ka.",
		fr:  "Le temps divisé en quatre\u202f: ti-ki-ti-ki.",
	},

	{
		key: "Lange notar",
		nn:  "Lange notar",
		nb:  "Lange noter",
		en:  "Long notes",
		fr:  "Valeurs longues",
	},

	{
		key: "Tonar som varer over fleire slag: ta-a.",
		nn:  "Tonar som varer i fleire slag: ta-a.",
		nb:  "Toner som varer i flere slag: ta-a.",
		en:  "Tones that last over several beats: ta-a.",
		fr:  "Des notes qui durent plusieurs temps\u202f: ta-a.",
	},

	{
		key: "Slag der det er stilt.",
		nn:  "Slag der det er stilt.",
		nb:  "Slag der det er stilt.",
		en:  "Beats of silence.",
		fr:  "Des temps où l’on se tait.",
	},

	{
		key: "To notar bundne saman til éin lang tone.",
		nn:  "To notar bundne saman til éin lang tone.",
		nb:  "To noter bundet sammen til én lang tone.",
		en:  "Two notes tied into one long tone.",
		fr:  "Deux notes liées en un seul long son.",
	},

	{
		key: "Båe hender slår same rytmen.",
		nn:  "Båe hender slår same rytmen.",
		nb:  "Begge hender slår samme rytme.",
		en:  "Both hands tap the same rhythm.",
		fr:  "Les deux mains frappent le même rythme.",
	},

	{
		key: "Éi hand på slaget, hi midt imillom.",
		nn:  "Éi hand på slaget, hi midt imillom.",
		nb:  "Én hånd på slaget, den andre midt imellom.",
		en:  "One hand on the beat, the other half way between.",
		fr:  "Une main sur le temps, l’autre entre deux.",
	},

	{
		key: "Puls og rytme",
		nn:  "Puls og rytme",
		nb:  "Puls og rytme",
		en:  "Pulse and rhythm",
		fr:  "Pulsation et rythme",
	},

	{
		key: "Éi hand held slaget, hi slår rytmen.",
		nn:  "Éi hand held slaget, hi slår rytmen.",
		nb:  "Én hånd holder slaget, den andre slår rytmen.",
		en:  "One hand keeps the beat, the other taps the rhythm.",
		fr:  "Une main tient la pulsation, l’autre frappe le rythme.",
	},

	{
		key: "To rytmar",
		nn:  "To rytmar",
		nb:  "To rytmer",
		en:  "Two rhythms",
		fr:  "Deux rythmes",
	},

	{
		key: "Kvar hand sin eigen rytme.",
		nn:  "Kvar hand sin eigen rytme.",
		nb:  "Hver hånd sin egen rytme.",
		en:  "Each hand its own rhythm.",
		fr:  "À chaque main son rythme.",
	},

	{
		key: "To mot tre",
		nn:  "To mot tre",
		nb:  "To mot tre",
		en:  "Two against three",
		fr:  "Trois contre deux",
	},

	{
		key: "Tri slag i éi hand mot to i hi.",
		nn:  "Tre slag i éi hand mot to i hi.",
		nb:  "Tre slag i én hånd mot to i den andre.",
		en:  "Three strokes in one hand against two in the other.",
		fr:  "Trois coups d’une main pendant que l’autre en frappe deux.",
	},

	{
		key: "Høyr og slå",
		nn:  "Høyr og slå",
		nb:  "Hør og slå",
		en:  "Hear and tap",
		fr:  "Écouter et frapper",
	},

	{
		key: "Med stavingar",
		nn:  "Med stavingar",
		nb:  "Med stavelser",
		en:  "With syllables",
		fr:  "Avec les syllabes",
	},

	{
		key: "Les med stavingar",
		nn:  "Les med stavingar",
		nb:  "Les med stavelser",
		en:  "Read with syllables",
		fr:  "Lire avec les syllabes",
	},

	{
		key: "Les og slå",
		nn:  "Les og slå",
		nb:  "Les og slå",
		en:  "Read and tap",
		fr:  "Lire et frapper",
	},

	{
		key: "Finn feilen",
		nn:  "Finn feilen",
		nb:  "Finn feilen",
		en:  "Find the mistake",
		fr:  "Trouver l’erreur",
	},

	{
		key: "Høyr ein rytme, slå han inn og lær å lesa han.",
		nn:  "Høyr ein rytme, slå han inn og lær å lesa han.",
		nb:  "Hør en rytme, slå den inn og lær å lese den.",
		en:  "Hear a rhythm, tap it back and learn to read it.",
		fr:  "Écoute un rythme, frappe-le et apprends à le lire.",
	},

	{
		key: "Slaget og delingane av det, lange notar, pausar og bogar.",
		nn:  "Slaget og delingane av det, lange notar, pausar og bogar.",
		nb:  "Slaget og delingene av det, lange noter, pauser og buer.",
		en:  "The beat and its divisions, long notes, rests and ties.",
		fr: "Le temps et ses divisions, valeurs longues, silences et " +
			"liaisons.",
	},

	{
		key: "Båe hender: saman, annankvar og kvar sin rytme.",
		nn:  "Båe hender: saman, annankvar og kvar sin rytme.",
		nb:  "Begge hender: sammen, annenhver og hver sin rytme.",
		en:  "Both hands: together, by turns and a rhythm each.",
		fr: "Les deux mains\u202f: ensemble, en alternance, puis chacune " +
			"son rythme.",
	},

	{
		key: "Éi hand",
		nn:  "Éi hand",
		nb:  "Én hånd",
		en:  "One hand",
		fr:  "Une main",
	},

	{
		key: "To hender",
		nn:  "To hender",
		nb:  "To hender",
		en:  "Two hands",
		fr:  "Deux mains",
	},

	{
		key: "Les og slå taktar utan ende, med alt i.",
		nn:  "Les og slå taktar utan ende, med alt i.",
		nb:  "Les og slå takter uten ende, med alt i.",
		en:  "Read and tap bars without end, with everything in.",
		fr:  "Des mesures à lire et à frapper à l’infini, avec tout dedans.",
	},

	// ---- round.go ----

	{
		key: "Slå",
		nn:  "Slå",
		nb:  "Slå",
		en:  "Tap",
		fr:  "Frapper",
	},

	{
		key: "Høyr att",
		nn:  "Høyr att",
		nb:  "Hør igjen",
		en:  "Hear again",
		fr:  "Réécouter",
	},

	// ---- rows.go ----

	{
		key: "Bokmål",
		nn:  "Bokmål",
		nb:  "Bokmål",
		en:  "Bokmål",
		fr:  "Bokmål",
	},

	{
		key: "På",
		nn:  "På",
		nb:  "På",
		en:  "On",
		fr:  "Oui",
	},

	// ---- scoreboard.go ----

	{
		key: "Leksjonen er greidd.",
		nn:  "Leksjonen er greidd.",
		nb:  "Leksjonen er bestått.",
		en:  "Lesson passed.",
		fr:  "Leçon réussie.",
	},

	{
		key: "Godt forsøk!",
		nn:  "Godt forsøk!",
		nb:  "Godt forsøk!",
		en:  "Good try!",
		fr:  "Bien essayé\u202f!",
	},

	{
		key: "Du treng %d %%.",
		nn:  "Du treng %d %%.",
		nb:  "Du trenger %d %%.",
		en:  "You need %d %%.",
		fr:  "Il te faut %d\u202f%%.",
	},

	{
		key: "Ferdig for no.",
		nn:  "Ferdig for no.",
		nb:  "Ferdig for nå.",
		en:  "Done for now.",
		fr:  "Fini pour l’instant.",
	},

	{
		key: "Vidare til korta?",
		nn:  "Vidare til korta?",
		nb:  "Videre til kortene?",
		en:  "On to the cards?",
		fr:  "On passe aux cartes\u202f?",
	},

	{
		key: "Ein gong til?",
		nn:  "Ein gong til?",
		nb:  "En gang til?",
		en:  "One more time?",
		fr:  "Encore une fois\u202f?",
	},

	{
		key: "berre %d unna",
		nn:  "berre %d unna",
		nb:  "bare %d unna",
		en:  "only %d away",
		fr:  "plus que %d",
	},

	// ---- screens.go ----

	{
		key: "Ingen kort enno",
		nn:  "Ingen kort enno",
		nb:  "Ingen kort ennå",
		en:  "No cards yet",
		fr:  "Pas encore de cartes",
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
		fr: "Chaque intervalle, accord ou gamme que tu croises dans une " +
			"leçon devient une carte ici.",
	},

	{
		key: "Ferdig for no",
		nn:  "Ferdig for no",
		nb:  "Ferdig for nå",
		en:  "Done for now",
		fr:  "Fini pour l’instant",
	},

	{
		key: "Neste kort er klart ",
		nn:  "Neste kort er klart ",
		nb:  "Neste kort er klart ",
		en:  "Next card is ready ",
		fr:  "La prochaine carte sera prête ",
	},

	// ---- settings.go ----

	{
		key: "Språk",
		nn:  "Språk",
		nb:  "Språk",
		en:  "Language",
		fr:  "Langue",
	},

	{
		key: "Påminning",
		nn:  "Påminning",
		nb:  "Påminnelse",
		en:  "Reminder",
		fr:  "Rappel",
	},

	{
		key: "Versjon ",
		nn:  "Versjon ",
		nb:  "Versjon ",
		en:  "Version ",
		fr:  "Version ",
	},

	// ---- statistics.go ----

	{
		key: "Ingen svar enno.",
		nn:  "Ingen svar enno.",
		nb:  "Ingen svar ennå.",
		en:  "No answers yet.",
		fr:  "Pas encore de réponses.",
	},

	{
		key: "Svar dei siste 14 dagane",
		nn:  "Svar dei siste 14 dagane",
		nb:  "Svar de siste 14 dagene",
		en:  "Answers, the last 14 days",
		fr:  "Réponses, 14 derniers jours",
	},

	{
		key: "i dag",
		nn:  "i dag",
		nb:  "i dag",
		en:  "today",
		fr:  "aujourd’hui",
	},

	{
		key: "Svar dei siste 6 månadene",
		nn:  "Svar dei siste 6 månadene",
		nb:  "Svar de siste 6 månedene",
		en:  "Answers, the last 6 months",
		fr:  "Réponses, 6 derniers mois",
	},

	{
		key: "dagar på rad",
		nn:  "dagar på rad",
		nb:  "dager på rad",
		en:  "days in a row",
		fr:  "jours d’affilée",
	},

	{
		key: "Rette per intervall",
		nn:  "Rette per intervall",
		nb:  "Riktige per intervall",
		en:  "Right per interval",
		fr:  "Réussite par intervalle",
	},

	// ---- voicefiles.go ----

	{
		key: " sharp",
		nn:  " sharp",
		nb:  " sharp",
		en:  " sharp",
		fr:  " sharp",
	},

	// ---- voicelines.go ----

	{
		key: "Sånnja,",
		nn:  "Slik, ja,",
		nb:  "Sånnja,",
		en:  "That's it,",
		fr:  "Voilà,",
	},

	{
		key: "Sånn, ja,",
		nn:  "Slik, ja,",
		nb:  "Sånn, ja,",
		en:  "That's it,",
		fr:  "Voilà,",
	},

	{
		key: "Sånnja!",
		nn:  "Sånnja!",
		nb:  "Sånnja!",
		en:  "That's it!",
		fr:  "Voilà\u202f!",
	},

	{
		key: "Ikkjesant?",
		nn:  "Ikkjesant?",
		nb:  "Ikkesant?",
		en:  "Right?",
		fr:  "Pas vrai\u202f?",
	},

	{
		key: "fall2 ",
		nn:  "fall2 ",
		nb:  "fall2 ",
		en:  "fall2 ",
		fr:  "fall2 ",
	},

	{
		key: "Høyr skilnaden.",
		nn:  "Høyr skilnaden.",
		nb:  "Hør forskjellen.",
		en:  "Hear the difference.",
		fr:  "Écoute la différence.",
	},

	{
		key: "Oj! Kombo broten!",
		nn:  "Oj! Kombo broten!",
		nb:  "Oj! Kombo brutt!",
		en:  "Oops! Combo broken!",
		fr:  "Aïe\u202f! Combo cassé\u202f!",
	},

	{
		key: "Oi! Der rauk komboen.",
		nn:  "Oi! Der rauk komboen.",
		nb:  "Oi! Der røk komboen.",
		en:  "Oh! There goes the combo.",
		fr:  "Oh\u202f! Adieu, combo.",
	},

	{
		key: "Komboen takkar for seg.",
		nn:  "Komboen takkar for seg.",
		nb:  "Komboen takker for seg.",
		en:  "The combo bows out.",
		fr:  "Le combo tire sa révérence.",
	},

	{
		key: "Det skjer dei beste.",
		nn:  "Det skjer dei beste.",
		nb:  "Det skjer de beste.",
		en:  "Happens to the best.",
		fr:  "Ça arrive aux meilleurs.",
	},

	{
		key: "Rist det av deg.",
		nn:  "Rist det av deg.",
		nb:  "Rist det av deg.",
		en:  "Shake it off.",
		fr:  "Ce n’est rien.",
	},

	{
		key: "Vi byggjer ein ny.",
		nn:  "Vi byggjer ein ny.",
		nb:  "Vi bygger en ny.",
		en:  "We'll build a new one.",
		fr:  "On en refait un.",
	},

	{
		key: "Fin kombo, så lenge han varte.",
		nn:  "Fin kombo, så lenge han varte.",
		nb:  "Fin kombo, så lenge den varte.",
		en:  "Nice combo, while it lasted.",
		fr:  "Beau combo, tant qu’il a duré.",
	},

	{
		key: "Ny rekord. Å, du er god. Klarar du meir?",
		nn:  "Ny rekord. Å, du er god. Klarar du meir?",
		nb:  "Ny rekord. Å, du er god. Klarer du mer?",
		en:  "New record. Oh, you're good. Can you do more?",
		fr: "Nouveau record. Oh, c’est du beau travail. Tu peux faire " +
			"mieux\u202f?",
	},

	{
		key: "Ny rekord! Kor høgt kan du gå?",
		nn:  "Ny rekord! Kor høgt kan du gå?",
		nb:  "Ny rekord! Hvor høyt kan du gå?",
		en:  "New record! How high can you go?",
		fr:  "Nouveau record\u202f! Jusqu’où iras-tu\u202f?",
	},

	{
		key: "Ny rekord. Sjå på deg.",
		nn:  "Ny rekord. Sjå på deg.",
		nb:  "Ny rekord. Se på deg.",
		en:  "New record. Look at you.",
		fr:  "Nouveau record. Voyez-vous ça.",
	},

	{
		key: "Der fall rekorden. Og du står.",
		nn:  "Der fall rekorden. Og du står.",
		nb:  "Der falt rekorden. Og du står.",
		en:  "Down goes the record. You're still standing.",
		fr:  "Le record est tombé. Toi, tu tiens debout.",
	},

	{
		key: "Rekorden er din. Pass godt på han.",
		nn:  "Rekorden er din. Pass godt på han.",
		nb:  "Rekorden er din. Pass godt på den.",
		en:  "The record is yours. Look after it.",
		fr:  "Le record est à toi. Prends-en soin.",
	},

	{
		key: "Ein gong til? Kom igjen. Eg veit du vil.",
		nn:  "Ein gong til? Kom igjen. Eg veit du vil.",
		nb:  "En gang til? Kom igjen. Jeg vet du vil.",
		en:  "One more time? Come on. I know you want to.",
		fr:  "Encore une fois\u202f? Allez. Je sais que tu en as envie.",
	},

	{
		key: "Ein runde til?",
		nn:  "Ein runde til?",
		nb:  "En runde til?",
		en:  "Another round?",
		fr:  "Une autre partie\u202f?",
	},

	{
		key: "Prøv igjen. Du er nær.",
		nn:  "Prøv igjen. Du er nær.",
		nb:  "Prøv igjen. Du er nær.",
		en:  "Try again. You're close.",
		fr:  "Réessaie. Tu y es presque.",
	},

	{
		key: "Ein til, medan øyra er varme?",
		nn:  "Ein til, medan øyra er varme?",
		nb:  "En til, mens ørene er varme?",
		en:  "One more, while your ears are warm?",
		fr:  "Une autre, tant que l’oreille est chaude\u202f?",
	},

	{
		key: "Eg har tid, om du har.",
		nn:  "Eg har tid, om du har.",
		nb:  "Jeg har tid, hvis du har.",
		en:  "I have time, if you do.",
		fr:  "J’ai le temps, si tu l’as.",
	},

	{
		key: "Berre éin til. Det seier alle.",
		nn:  "Berre éin til. Det seier alle.",
		nb:  "Bare én til. Det sier alle.",
		en:  "Just one more. That's what they all say.",
		fr:  "Juste une dernière. On dit tous ça.",
	},

	{
		key: "Frå toppen igjen?",
		nn:  "Frå toppen igjen?",
		nb:  "Fra toppen igjen?",
		en:  "From the top?",
		fr:  "On reprend du début\u202f?",
	},

	{
		key: "Omkamp?",
		nn:  "Omkamp?",
		nb:  "Omkamp?",
		en:  "Rematch?",
		fr:  "La revanche\u202f?",
	},

	{
		key: "Du veit kvar knappen er.",
		nn:  "Du veit kvar knappen er.",
		nb:  "Du vet hvor knappen er.",
		en:  "You know where the button is.",
		fr:  "Tu sais où est le bouton.",
	},

	{
		key: "Godt forsøk. Men du kan betre enn det.",
		nn:  "Godt forsøk. Men du kan betre enn det.",
		nb:  "Godt forsøk. Men du kan bedre enn det.",
		en:  "Good try. But you can do better than that.",
		fr:  "Bien essayé. Mais tu peux faire mieux que ça.",
	},

	{
		key: "Ærleg innsats.",
		nn:  "Ærleg innsats.",
		nb:  "Ærlig innsats.",
		en:  "Honest work.",
		fr:  "C’était du vrai travail.",
	},

	{
		key: "Godt forsøk. Neste blir betre.",
		nn:  "Godt forsøk. Neste blir betre.",
		nb:  "Godt forsøk. Neste blir bedre.",
		en:  "Good try. The next one will be better.",
		fr:  "Bien essayé. La prochaine sera la bonne.",
	},

	{
		key: "Sjølv virtuosar bommar.",
		nn:  "Sjølv virtuosar bommar.",
		nb:  "Selv virtuoser bommer.",
		en:  "Even virtuosos miss.",
		fr:  "Même les virtuoses se trompent.",
	},

	{
		key: "Feil er òg øving.",
		nn:  "Feil er òg øving.",
		nb:  "Feil er også øving.",
		en:  "Mistakes are practice too.",
		fr:  "Se tromper, c’est aussi s’exercer.",
	},

	{
		key: "Øyra arbeider vidare utan deg.",
		nn:  "Øyra arbeider vidare utan deg.",
		nb:  "Ørene jobber videre uten deg.",
		en:  "Your ears keep working without you.",
		fr:  "Tes oreilles continuent sans toi.",
	},

	{
		key: "Det sit snart.",
		nn:  "Det sit snart.",
		nb:  "Det sitter snart.",
		en:  "It'll stick soon.",
		fr:  "Ça va bientôt rentrer.",
	},

	{
		key: "Leksjonen er greidd. Godt jobba, du.",
		nn:  "Leksjonen er greidd. Godt jobba, du.",
		nb:  "Leksjonen er bestått. Godt jobbet, du.",
		en:  "Lesson passed. Well done, you.",
		fr:  "Leçon réussie. Beau travail, toi.",
	},

	{
		key: "Greidd! Vidare til neste.",
		nn:  "Greidd! Vidare til neste.",
		nb:  "Bestått! Videre til neste.",
		en:  "Passed! On to the next.",
		fr:  "Réussi\u202f! On passe à la suivante.",
	},

	{
		key: "Leksjonen er i hamn.",
		nn:  "Leksjonen er i hamn.",
		nb:  "Leksjonen er i havn.",
		en:  "That lesson is home and dry.",
		fr:  "Leçon bouclée.",
	},

	{
		key: "Greidd. Eg tvilte aldri.",
		nn:  "Greidd. Eg tvilte aldri.",
		nb:  "Bestått. Jeg tvilte aldri.",
		en:  "Passed. I never doubted it.",
		fr:  "Réussi. Je n’en ai jamais douté.",
	},

	{
		key: "Kryss av for den.",
		nn:  "Kryss av for den.",
		nb:  "Kryss av for den.",
		en:  "Tick that one off.",
		fr:  "Une de cochée.",
	},

	{
		key: "Den leksjonen sat.",
		nn:  "Den leksjonen sat.",
		nb:  "Den leksjonen satt.",
		en:  "That lesson stuck.",
		fr:  "Cette leçon est acquise.",
	},

	{
		key: "Medalje!",
		nn:  "Heidersteikn!",
		nb:  "Medalje!",
		en:  "Medal!",
		fr:  "Médaille\u202f!",
	},

	{
		key: "Rekorden er rett framfor deg.",
		nn:  "Rekorden er rett framfor deg.",
		nb:  "Rekorden er rett foran deg.",
		en:  "The record is right in front of you.",
		fr:  "Le record est juste devant toi.",
	},

	{
		key: "Rekorden er nær. Ikkje gje deg no.",
		nn:  "Rekorden er nær. Ikkje gje deg no.",
		nb:  "Rekorden er nær. Ikke gi deg nå.",
		en:  "The record is close. Don't give up now.",
		fr:  "Le record est proche. Ne lâche rien.",
	},

	{
		key: "Rekorden skjelv.",
		nn:  "Rekorden skjelv.",
		nb:  "Rekorden skjelver.",
		en:  "The record is trembling.",
		fr:  "Le record tremble.",
	},

	{
		key: "Det luktar rekord.",
		nn:  "Det luktar rekord.",
		nb:  "Det lukter rekord.",
		en:  "I smell a record.",
		fr:  "Ça sent le record.",
	},

	{
		key: "Du kan skimta rekorden.",
		nn:  "Du kan skimta rekorden.",
		nb:  "Du kan skimte rekorden.",
		en:  "The record is in sight.",
		fr:  "Le record est en vue.",
	},

	{
		key: "Ny dag på rad, ikkje bryt rekkja no.",
		nn:  "Ny dag på rad, ikkje bryt rekkja no.",
		nb:  "Ny dag på rad, ikke bryt rekken nå.",
		en:  "Another day in a row, don't break the streak now.",
		fr:  "Un jour de plus, ne casse pas la série maintenant.",
	},

	{
		key: "Ein dag til på rad, godt.",
		nn:  "Ein dag til på rad, godt.",
		nb:  "En dag til på rad, godt.",
		en:  "One more day in a row, good.",
		fr:  "Un jour de plus d’affilée, bien.",
	},

	{
		key: "Fint at du kom.",
		nn:  "Fint at du kom.",
		nb:  "Fint at du kom.",
		en:  "Glad you came.",
		fr:  "Content de te voir.",
	},

	{
		key: "Første rette i dag.",
		nn:  "Første rette i dag.",
		nb:  "Første riktige i dag.",
		en:  "First right one today.",
		fr:  "Première bonne réponse du jour.",
	},

	{
		key: "Der var du. Då er vi i gang.",
		nn:  "Der var du. Då er vi i gang.",
		nb:  "Der var du. Da er vi i gang.",
		en:  "There you are. Off we go.",
		fr:  "Te voilà. C’est parti.",
	},

	{
		key: "Dagens mål er nådd, men du stoppar vel ikkje no?",
		nn:  "Dagens mål er nådd, men du stoppar vel ikkje no?",
		nb:  "Dagens mål er nådd, men du stopper vel ikke nå?",
		en:  "Today's goal is reached, but you're not stopping now, are you?",
		fr: "Objectif du jour atteint, mais tu ne vas pas t’arrêter " +
			"là\u202f?",
	},

	{
		key: "Dagens mål er nådd, litt til?",
		nn:  "Dagens mål er nådd, litt til?",
		nb:  "Dagens mål er nådd, litt til?",
		en:  "Today's goal is reached, a little more?",
		fr:  "Objectif du jour atteint, encore un peu\u202f?",
	},

	{
		key: "Dagens mål er nådd. Resten er rein moro.",
		nn:  "Dagens mål er nådd. Resten er rein moro.",
		nb:  "Dagens mål er nådd. Resten er ren moro.",
		en:  "Today's goal is reached. The rest is pure fun.",
		fr:  "Objectif du jour atteint. Le reste, c’est pour le plaisir.",
	},

	{
		key: "Dagens mål er nådd. No er det lov å kvila.",
		nn:  "Dagens mål er nådd. No er det lov å kvila.",
		nb:  "Dagens mål er nådd. Nå er det lov å hvile.",
		en:  "Today's goal is reached. You're allowed to rest.",
		fr:  "Objectif du jour atteint. Tu as le droit de te reposer.",
	},

	{
		key: "Dagens mål er i boks. Godt gjort.",
		nn:  "Dagens mål er i boks. Godt gjort.",
		nb:  "Dagens mål er i boks. Godt gjort.",
		en:  "Today's goal is in the bag. Well done.",
		fr:  "Objectif du jour dans la poche. Bien joué.",
	},

	{
		key: "40 rette i dag bøter rekkja.",
		nn:  "40 rette i dag bøter rekkja.",
		nb:  "40 riktige i dag bøter rekken.",
		en:  "40 right today repairs your streak.",
		fr:  "40 bonnes réponses aujourd’hui réparent ta série.",
	},

	{
		key: "60 rette i dag bøter rekkja.",
		nn:  "60 rette i dag bøter rekkja.",
		nb:  "60 riktige i dag bøter rekken.",
		en:  "60 right today repairs your streak.",
		fr:  "60 bonnes réponses aujourd’hui réparent ta série.",
	},

	{
		key: "80 rette i dag bøter rekkja.",
		nn:  "80 rette i dag bøter rekkja.",
		nb:  "80 riktige i dag bøter rekken.",
		en:  "80 right today repairs your streak.",
		fr:  "80 bonnes réponses aujourd’hui réparent ta série.",
	},

	{
		key: "No blir det spanande.",
		nn:  "No blir det spanande.",
		nb:  "Nå blir det spennende.",
		en:  "Now it gets exciting.",
		fr:  "Ça devient intéressant.",
	},

	{
		key: "Du er på veg.",
		nn:  "Du er på veg.",
		nb:  "Du er på vei.",
		en:  "You're on your way.",
		fr:  "Tu es sur la bonne voie.",
	},

	{
		key: "Høyr godt etter no.",
		nn:  "Høyr godt etter no.",
		nb:  "Hør godt etter nå.",
		en:  "Listen closely now.",
		fr:  "Tends bien l’oreille.",
	},

	{
		key: "Dette klarar du.",
		nn:  "Dette klarar du.",
		nb:  "Dette klarer du.",
		en:  "You can do this.",
		fr:  "Tu vas y arriver.",
	},

	{
		key: "Eitt hakk til.",
		nn:  "Eitt hakk til.",
		nb:  "Ett hakk til.",
		en:  "Up another notch.",
		fr:  "Un cran de plus.",
	},

	{
		key: "Litt brattare no.",
		nn:  "Litt brattare no.",
		nb:  "Litt brattere nå.",
		en:  "A little steeper now.",
		fr:  "Ça grimpe un peu.",
	},

	{
		key: "Utsikta blir betre.",
		nn:  "Utsikta blir betre.",
		nb:  "Utsikten blir bedre.",
		en:  "The view is improving.",
		fr:  "La vue s’améliore.",
	},

	{
		key: "Senk skuldrene.",
		nn:  "Senk skuldrene.",
		nb:  "Senk skuldrene.",
		en:  "Shoulders down.",
		fr:  "Relâche les épaules.",
	},

	{
		key: "Eg hadde det på kjensla.",
		nn:  "Eg hadde det på kjensla.",
		nb:  "Jeg hadde det på følelsen.",
		en:  "I had a feeling.",
		fr:  "Je m’en doutais.",
	},

	{
		key: "No veit tonane kven du er.",
		nn:  "No veit tonane kven du er.",
		nb:  "Nå vet tonene hvem du er.",
		en:  "The notes know your name now.",
		fr:  "Les notes te connaissent, maintenant.",
	},

	{
		key: "Slett ikkje verst.",
		nn:  "Slett ikkje verst.",
		nb:  "Slett ikke verst.",
		en:  "Not bad at all.",
		fr:  "Pas mal du tout.",
	},

	{
		key: "Ingen veg attende.",
		nn:  "Ingen veg attende.",
		nb:  "Ingen vei tilbake.",
		en:  "Too late to turn back.",
		fr:  "Impossible de reculer.",
	},

	{
		key: "Same øyre, større oppgåve.",
		nn:  "Same øyre, større oppgåve.",
		nb:  "Samme øre, større oppgave.",
		en:  "Same ears, bigger job.",
		fr:  "Mêmes oreilles, plus gros chantier.",
	},

	{
		key: "Naboane byrjar å lytta.",
		nn:  "Naboane byrjar å lytta.",
		nb:  "Naboene begynner å lytte.",
		en:  "The neighbours are starting to listen.",
		fr:  "Les voisins tendent l’oreille.",
	},

	{
		key: "Kven hadde trudd det? Eg.",
		nn:  "Kven hadde trudd det? Eg.",
		nb:  "Hvem hadde trodd det? Jeg.",
		en:  "Who would have thought it? I would.",
		fr:  "Qui l’aurait cru\u202f? Moi.",
	},

	{
		key: "Pust ut. Og så vidare.",
		nn:  "Pust ut. Og så vidare.",
		nb:  "Pust ut. Og så videre.",
		en:  "Breathe out. And so on.",
		fr:  "Souffle. Et ainsi de suite.",
	},

	{
		key: "Her er lufta tynnare.",
		nn:  "Her er lufta tynnare.",
		nb:  "Her er luften tynnere.",
		en:  "The air is thinner up here.",
		fr:  "L’air se fait rare, ici.",
	},

	{
		key: "Då held vi fram.",
		nn:  "Då held vi fram.",
		nb:  "Da fortsetter vi.",
		en:  "On we go.",
		fr:  "On continue.",
	},

	{
		key: "Bra,",
		nn:  "Bra,",
		nb:  "Bra,",
		en:  "Good,",
		fr:  "Bien,",
	},

	{
		key: "Fint,",
		nn:  "Fint,",
		nb:  "Fint,",
		en:  "Nice,",
		fr:  "Joli,",
	},

	{
		key: "Flott,",
		nn:  "Flott,",
		nb:  "Flott,",
		en:  "Great,",
		fr:  "Super,",
	},

	{
		key: "Godt høyrt,",
		nn:  "Godt høyrt,",
		nb:  "Godt hørt,",
		en:  "Good ear,",
		fr:  "Bonne oreille,",
	},

	{
		key: "Nettopp,",
		nn:  "Nettopp,",
		nb:  "Nettopp,",
		en:  "Precisely,",
		fr:  "Précisément,",
	},

	{
		key: "Stemmer,",
		nn:  "Stemmer,",
		nb:  "Stemmer,",
		en:  "That's right,",
		fr:  "C’est ça,",
	},

	{
		key: "Heilt rett,",
		nn:  "Heilt rett,",
		nb:  "Helt riktig,",
		en:  "Quite right,",
		fr:  "C’est exact,",
	},

	{
		key: "Ja visst,",
		nn:  "Ja visst,",
		nb:  "Ja visst,",
		en:  "Sure enough,",
		fr:  "Mais oui,",
	},

	{
		key: "Den tok du,",
		nn:  "Den tok du,",
		nb:  "Den tok du,",
		en:  "You got that one,",
		fr:  "Bien attrapé,",
	},

	{
		key: "Der satt den,",
		nn:  "Der satt den,",
		nb:  "Der satt den,",
		en:  "Nailed it,",
		fr:  "En plein dans le mille,",
	},

	{
		key: "Akkurat,",
		nn:  "Akkurat,",
		nb:  "Akkurat,",
		en:  "Exactly,",
		fr:  "Exactement,",
	},

	{
		key: "Tre på rad,",
		nn:  "Tre på rad,",
		nb:  "Tre på rad,",
		en:  "Three in a row,",
		fr:  "Trois d’affilée,",
	},

	{
		key: "Klokkeklart,",
		nn:  "Klokkeklart,",
		nb:  "Klokkeklart,",
		en:  "Clear as a bell,",
		fr:  "Limpide,",
	},

	{
		key: "Presist,",
		nn:  "Presist,",
		nb:  "Presist,",
		en:  "Spot on,",
		fr:  "Pile poil,",
	},

	{
		key: "Du høyrer det,",
		nn:  "Du høyrer det,",
		nb:  "Du hører det,",
		en:  "You hear it,",
		fr:  "Tu l’entends bien,",
	},

	{
		key: "Strålande,",
		nn:  "Strålande,",
		nb:  "Strålende,",
		en:  "Brilliant,",
		fr:  "Brillant,",
	},

	{
		key: "Fem på rad,",
		nn:  "Fem på rad,",
		nb:  "Fem på rad,",
		en:  "Five in a row,",
		fr:  "Cinq d’affilée,",
	},

	{
		key: "Framifrå,",
		nn:  "Framifrå,",
		nb:  "Fremragende,",
		en:  "First-rate,",
		fr:  "Excellent,",
	},

	{
		key: "Skarpt høyrt,",
		nn:  "Skarpt høyrt,",
		nb:  "Skarpt hørt,",
		en:  "Sharp ears,",
		fr:  "Fine oreille,",
	},

	{
		key: "Dette sit,",
		nn:  "Dette sit,",
		nb:  "Dette sitter,",
		en:  "This is sinking in,",
		fr:  "C’est acquis,",
	},

	{
		key: "Glimrande,",
		nn:  "Glimrande,",
		nb:  "Glimrende,",
		en:  "Splendid,",
		fr:  "Magnifique,",
	},

	{
		key: "Fantastisk,",
		nn:  "Fantastisk,",
		nb:  "Fantastisk,",
		en:  "Fantastic,",
		fr:  "Fantastique,",
	},

	{
		key: "Sju på rad,",
		nn:  "Sju på rad,",
		nb:  "Sju på rad,",
		en:  "Seven in a row,",
		fr:  "Sept d’affilée,",
	},

	{
		key: "Storarta,",
		nn:  "Storarta,",
		nb:  "Storartet,",
		en:  "Magnificent,",
		fr:  "Grandiose,",
	},

	{
		key: "Du er i flyt,",
		nn:  "Du er i flyt,",
		nb:  "Du er i flyt,",
		en:  "You're in the flow,",
		fr:  "Tu es sur ta lancée,",
	},

	{
		key: "For eit øyre,",
		nn:  "For eit øyre,",
		nb:  "For et øre,",
		en:  "What an ear,",
		fr:  "Quelle oreille,",
	},

	{
		key: "Imponerande,",
		nn:  "Imponerande,",
		nb:  "Imponerende,",
		en:  "Impressive,",
		fr:  "Impressionnant,",
	},

	{
		key: "Utruleg,",
		nn:  "Utruleg,",
		nb:  "Utrolig,",
		en:  "Incredible,",
		fr:  "Incroyable,",
	},

	{
		key: "Uhøyrt,",
		nn:  "Uhøyrt,",
		nb:  "Uhørt,",
		en:  "Unheard of,",
		fr:  "Du jamais entendu,",
	},

	{
		key: "Makelaust,",
		nn:  "Makelaust,",
		nb:  "Makeløst,",
		en:  "Matchless,",
		fr:  "Hors pair,",
	},

	{
		key: "Ustoppeleg,",
		nn:  "Ustoppeleg,",
		nb:  "Ustoppelig,",
		en:  "Unstoppable,",
		fr:  "Rien ne t’arrête,",
	},

	{
		key: "Eg er mållaus,",
		nn:  "Eg er mållaus,",
		nb:  "Jeg er målløs,",
		en:  "I'm speechless,",
		fr:  "J’en perds la voix,",
	},

	{
		key: "Eg tek av meg hatten,",
		nn:  "Eg tek av meg hatten,",
		nb:  "Jeg tar av meg hatten,",
		en:  "Hats off,",
		fr:  "Chapeau,",
	},

	{
		key: "Ny rekord,",
		nn:  "Ny rekord,",
		nb:  "Ny rekord,",
		en:  "New record,",
		fr:  "Nouveau record,",
	},

	{
		key: "Der fall rekorden,",
		nn:  "Der fall rekorden,",
		nb:  "Der falt rekorden,",
		en:  "Down goes the record,",
		fr:  "Le record est tombé,",
	},

	{
		key: "Rekorden er din,",
		nn:  "Rekorden er din,",
		nb:  "Rekorden er din,",
		en:  "The record is yours,",
		fr:  "Le record est à toi,",
	},

	{
		key: "Rekorden er rett framfor deg,",
		nn:  "Rekorden er rett framfor deg,",
		nb:  "Rekorden er rett foran deg,",
		en:  "The record is right in front of you,",
		fr:  "Le record est juste devant toi,",
	},

	{
		key: "Rekorden er nær,",
		nn:  "Rekorden er nær,",
		nb:  "Rekorden er nær,",
		en:  "The record is close,",
		fr:  "Le record est proche,",
	},

	{
		key: "Rekorden skjelv,",
		nn:  "Rekorden skjelv,",
		nb:  "Rekorden skjelver,",
		en:  "The record is trembling,",
		fr:  "Le record tremble,",
	},

	{
		key: "Det luktar rekord,",
		nn:  "Det luktar rekord,",
		nb:  "Det lukter rekord,",
		en:  "I smell a record,",
		fr:  "Ça sent le record,",
	},

	{
		key: "Du kan skimta rekorden,",
		nn:  "Du kan skimta rekorden,",
		nb:  "Du kan skimte rekorden,",
		en:  "The record is in sight,",
		fr:  "Le record est en vue,",
	},

	{
		key: "Gull,",
		nn:  "Gull,",
		nb:  "Gull,",
		en:  "Gold,",
		fr:  "Or,",
	},

	{
		key: "Reint gull,",
		nn:  "Reint gull,",
		nb:  "Rent gull,",
		en:  "Pure gold,",
		fr:  "De l’or pur,",
	},

	{
		key: "Gull verdt,",
		nn:  "Gull verdt,",
		nb:  "Gull verdt,",
		en:  "Good as gold,",
		fr:  "Ça vaut de l’or,",
	},

	{
		key: "Endeleg,",
		nn:  "Endeleg,",
		nb:  "Endelig,",
		en:  "At last,",
		fr:  "Enfin,",
	},

	{
		key: "No sat den,",
		nn:  "No sat den,",
		nb:  "Nå satt den,",
		en:  "Now you've got it,",
		fr:  "Ça y est,",
	},

	{
		key: "Der losna det,",
		nn:  "Der losna det,",
		nb:  "Der losnet det,",
		en:  "That did it,",
		fr:  "Le déclic,",
	},

	{
		key: "Der kom det,",
		nn:  "Der kom det,",
		nb:  "Der kom det,",
		en:  "There it is,",
		fr:  "Nous y voilà,",
	},

	{
		key: "rein kvart",
		nn:  "rein kvart",
		nb:  "ren kvart",
		en:  "perfect fourth",
		fr:  "quarte juste",
	},

	{
		key: "Du er smart",
		nn:  "Du er smart",
		nb:  "Du er smart",
		en:  "You're smart",
		fr:  "Bien vu",
	},

	{
		key: "Fullt fokus",
		nn:  "Fullt fokus",
		nb:  "Fullt fokus",
		en:  "Full focus",
		fr:  "Bien vu",
	},

	{
		key: "vesle sekst",
		nn:  "vesle sekst",
		nb:  "liten sekst",
		en:  "minor sixth",
		fr:  "sixte mineure",
	},

	{
		key: "Dine evner veks",
		nn:  "Dine evner veks",
		nb:  "Evnene er i vekst",
		en:  "Your skills are growing!",
		fr:  "Tu progresses",
	},

	{
		key: "Øyra er i vekst",
		nn:  "Øyra er i vekst",
		nb:  "Ørene er i vekst",
		en:  "Your ears are growing",
		fr:  "Tu progresses",
	},

	{
		key: "stor sekst",
		nn:  "stor sekst",
		nb:  "stor sekst",
		en:  "major sixth",
		fr:  "sixte majeure",
	},

	{
		key: "rein kvint",
		nn:  "rein kvint",
		nb:  "ren kvint",
		en:  "perfect fifth",
		fr:  "quinte juste",
	},

	{
		key: "Kvass som flint",
		nn:  "Kvass som flint",
		nb:  "Skarp som flint",
		en:  "Sharp as flint",
		fr:  "Bien vu",
	},

	{
		key: "Reint og fint",
		nn:  "Reint og fint",
		nb:  "Rent og fint",
		en:  "Clean and fine",
		fr:  "Très juste",
	},

	{
		key: "stor septim",
		nn:  "stor septim",
		nb:  "stor septim",
		en:  "major seventh",
		fr:  "septième majeure",
	},

	{
		key: "Heilt legitim",
		nn:  "Heilt legitim",
		nb:  "Helt legitim",
		en:  "Quite legitimate",
		fr:  "Tout à fait juste",
	},

	{
		key: "komma No fekk du ein 2-ar!",
		nn:  "komma No fekk du ein 2-ar!",
		nb:  "komma Nå fikk du en 2-er!",
		en:  "komma Now you got a 2!",
		fr:  "komma Et 2 sur 6 pour toi\u202f!",
	},

	{
		key: "komma No fekk du ein 3-ar!",
		nn:  "komma No fekk du ein 3-ar!",
		nb:  "komma Nå fikk du en 3-er!",
		en:  "komma Now you got a 3!",
		fr:  "komma Et 3 sur 6 pour toi\u202f!",
	},

	{
		key: "komma No fekk du ein 4-ar!",
		nn:  "komma No fekk du ein 4-ar!",
		nb:  "komma Nå fikk du en 4-er!",
		en:  "komma Now you got a 4!",
		fr:  "komma Et 4 sur 6 pour toi\u202f!",
	},

	{
		key: "komma No fekk du ein 5-ar!",
		nn:  "komma No fekk du ein 5-ar!",
		nb:  "komma Nå fikk du en 5-er!",
		en:  "komma Now you got a 5!",
		fr:  "komma Et 5 sur 6 pour toi\u202f!",
	},

	{
		key: "komma No fekk du ein 6-ar!",
		nn:  "komma No fekk du ein 6-ar!",
		nb:  "komma Nå fikk du en 6-er!",
		en:  "komma Now you got a 6!",
		fr:  "komma Et 6 sur 6 pour toi\u202f!",
	},

	{
		key: "Nivå ",
		nn:  "Nivå ",
		nb:  "Nivå ",
		en:  "Level ",
		fr:  "Niveau ",
	},

	{
		key: "Det var ein | ",
		nn:  "Det var ein | ",
		nb:  "Det var en | ",
		en:  "It was a | ",
		fr:  "C’était\u202f: | ",
	},

	{
		key: "Nytt intervall. ",
		nn:  "Nytt intervall. ",
		nb:  "Nytt intervall. ",
		en:  "New interval. ",
		fr:  "Nouvel intervalle. ",
	},

	{
		key: ". Lytt godt.",
		nn:  ". Lytt godt.",
		nb:  ". Lytt godt.",
		en:  ". Listen well.",
		fr:  ". Écoute bien.",
	},

	{
		key: "Gratulerer. No er du ",
		nn:  "Gratulerer. No er du ",
		nb:  "Gratulerer. Nå er du ",
		en:  "Congratulations. You are now ",
		fr:  "Félicitations. Nouveau rang\u202f: ",
	},

	{
		key: ". Det kler deg.",
		nn:  ". Det kler deg.",
		nb:  ". Det kler deg.",
		en:  ". It suits you.",
		fr:  ". Ça te va bien.",
	},

	{
		key: "Du treng 80 %.",
		nn:  "Du treng 80 %.",
		nb:  "Du trenger 80 %.",
		en:  "You need 80 %.",
		fr:  "Il te faut 80\u202f%.",
	},

	{
		key: "komma Endeleg!",
		nn:  "komma Endeleg!",
		nb:  "komma Endelig!",
		en:  "komma At last!",
		fr:  "komma Enfin\u202f!",
	},

	{
		key: "komma Bra!",
		nn:  "komma Bra!",
		nb:  "komma Bra!",
		en:  "komma Good!",
		fr:  "komma Bien\u202f!",
	},

	{
		key: "komma Sånn, ja!",
		nn:  "komma Slik, ja!",
		nb:  "komma Sånn, ja!",
		en:  "komma That's it!",
		fr:  "komma Voilà\u202f!",
	},

	{
		key: "komma Strålande!",
		nn:  "komma Strålande!",
		nb:  "komma Strålende!",
		en:  "komma Brilliant!",
		fr:  "komma Brillant\u202f!",
	},

	{
		key: "komma Fantastisk!",
		nn:  "komma Fantastisk!",
		nb:  "komma Fantastisk!",
		en:  "komma Fantastic!",
		fr:  "komma Fantastique\u202f!",
	},

	{
		key: "komma Utruleg!",
		nn:  "komma Utruleg!",
		nb:  "komma Utrolig!",
		en:  "komma Incredible!",
		fr:  "komma Incroyable\u202f!",
	},

	{
		key: "komma Gull!",
		nn:  "komma Gull!",
		nb:  "komma Gull!",
		en:  "komma Gold!",
		fr:  "komma Or\u202f!",
	},

	{
		key: "komma Ny rekord!",
		nn:  "komma Ny rekord!",
		nb:  "komma Ny rekord!",
		en:  "komma New record!",
		fr:  "komma Nouveau record\u202f!",
	},

	{
		key: "komma Rekordjakt",
		nn:  "komma Rekordjakt",
		nb:  "komma Rekordjakt",
		en:  "komma Record hunt",
		fr:  "komma Record en vue",
	},

	{
		key: "komma Du er elektrisk!",
		nn:  "komma Du er elektrisk!",
		nb:  "komma Du er elektrisk!",
		en:  "komma You're electric!",
		fr:  "komma Électrique\u202f!",
	},

	{
		key: "komma Trippel!",
		nn:  "komma Trippel!",
		nb:  "komma Trippel!",
		en:  "komma Triple!",
		fr:  "komma Triple\u202f!",
	},

	{
		key: "komma Jackpot!",
		nn:  "komma Jackpot!",
		nb:  "komma Jackpot!",
		en:  "komma Jackpot!",
		fr:  "komma Jackpot\u202f!",
	},

	{
		key: "komma Flott!",
		nn:  "komma Flott!",
		nb:  "komma Flott!",
		en:  "komma Great!",
		fr:  "komma Super\u202f!",
	},

	{
		key: "komma Knallbra!",
		nn:  "komma Knallbra!",
		nb:  "komma Knallbra!",
		en:  "komma Awesome!",
		fr:  "komma Génial\u202f!",
	},

	{
		key: "komma Rått!",
		nn:  "komma Rått!",
		nb:  "komma Rått!",
		en:  "komma Wicked!",
		fr:  "komma Énorme\u202f!",
	},

	{
		key: "komma Nivå %d",
		nn:  "komma Nivå %d",
		nb:  "komma Nivå %d",
		en:  "komma Level %d",
		fr:  "komma Niveau %d",
	},

	{
		key: "Minor seven",
		nn:  "Minor seven",
		nb:  "Minor seven",
		en:  "Minor seven",
		fr:  "Minor seven",
	},

	{
		key: "Major seven",
		nn:  "Major seven",
		nb:  "Major seven",
		en:  "Major seven",
		fr:  "Major seven",
	},

	{
		key: " flat",
		nn:  " flat",
		nb:  " flat",
		en:  " flat",
		fr:  " flat",
	},

	{
		key: "ærs",
		nn:  "ærs",
		nb:  "ærs",
		en:  "ærs",
		fr:  "ærs",
	},
}
