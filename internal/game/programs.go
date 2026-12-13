package game

import "gehoer/internal/localization"

// kind is the type of thing the ear has to recognise.
type kind int

const (
	kindInterval kind = iota
	kindChord
	kindScale
	kindDegree // a degree of a key, heard against a cadence (scaledegrees.go)
	kindRhythm // a bar heard and played in; a screen of its own (rhythm.go)
)

// style is the way the tones are played.
type style int

const (
	styleUp style = iota
	styleDown
	styleTogether
	styleCount
)

var styleNames = [...]string{"oppover", "nedover", "samklang"}

// shape is an interval, a chord or a scale: the tones above a root,
// given both in diatonic steps (for spelling) and in semitones (for sound).
type shape struct {
	name  string
	key   string // keyboard shortcut shown on the button, intervals only
	steps []int
	semis []int
}

// Indices into shapes[kindInterval].
const (
	v2 = iota
	s2
	v3
	s3
	r4
	tt
	r5
	v6
	s6
	v7
	s7
	r8
)

// Indices into shapes[kindInterval] after the twelve: the augmented and
// diminished intervals. Each sounds as one of the twelve and is told from
// it only as written, so they are asked in reading lessons alone, with
// the notes shown (Lesson.written), and never by ear: not in the game,
// free practice, gjentaking or the collection (heard).
const (
	fs2 = r8 + 1 + iota // forstørra sekund
	fm3
	fs3
	fm4
	fs4
	fm5
	fs5
	fm6
	fs6
	fm7
	fm8
	heard = fs2 // the intervals told apart by ear: those before
)

// Indices into shapes[kindChord].
const (
	major = iota
	minor
	dim
	aug
	sus4
	sus2
	dom7
	maj7
	minor7
	halfDim
	dim7
)

// Indices into shapes[kindScale].
const (
	skMajor = iota
	skMinor
	skHarmonic
	skMelodic
	skDorian
	skPhrygian
	skLydian
	skMixolydian
	skLocrian
	skMajorPenta
	skMinorPenta
)

var shapes [4][]shape

func buildShapes(loc *localization.Localization) {
	keys := []string{"V 2", "2", "V 3", "3", "4", "T", "5", "V 6", "6", "V 7", "7", "8"}
	steps := []int{1, 1, 2, 2, 3, 3, 4, 5, 5, 6, 6, 7}
	shapes[kindInterval] = nil
	for i, st := range steps {
		shapes[kindInterval] = append(shapes[kindInterval], shape{
			name:  loc.GetIntervalName(i + 1),
			key:   keys[i],
			steps: []int{st},
			semis: []int{i + 1},
		})
	}

	shapes[kindInterval] = append(shapes[kindInterval],
		shape{name: "forstørra sekund", steps: []int{1}, semis: []int{3}},
		shape{name: "forminska ters", steps: []int{2}, semis: []int{2}},
		shape{name: "forstørra ters", steps: []int{2}, semis: []int{5}},
		shape{name: "forminska kvart", steps: []int{3}, semis: []int{4}},
		shape{name: "forstørra kvart", steps: []int{3}, semis: []int{6}},
		shape{name: "forminska kvint", steps: []int{4}, semis: []int{6}},
		shape{name: "forstørra kvint", steps: []int{4}, semis: []int{8}},
		shape{name: "forminska sekst", steps: []int{5}, semis: []int{7}},
		shape{name: "forstørra sekst", steps: []int{5}, semis: []int{10}},
		shape{name: "forminska septim", steps: []int{6}, semis: []int{9}},
		shape{name: "forminska oktav", steps: []int{7}, semis: []int{11}},
	)

	thirds3 := []int{2, 4}
	thirds4 := []int{2, 4, 6}
	shapes[kindChord] = []shape{
		{name: "dur", steps: thirds3, semis: []int{4, 7}},
		{name: "moll", steps: thirds3, semis: []int{3, 7}},
		{name: "forminska", steps: thirds3, semis: []int{3, 6}},
		{name: "forstørra", steps: thirds3, semis: []int{4, 8}},
		{name: "sus4", steps: []int{3, 4}, semis: []int{5, 7}},
		{name: "sus2", steps: []int{1, 4}, semis: []int{2, 7}},
		{name: "dominantseptim", steps: thirds4, semis: []int{4, 7, 10}},
		{name: "maj7", steps: thirds4, semis: []int{4, 7, 11}},
		{name: "moll7", steps: thirds4, semis: []int{3, 7, 10}},
		{name: "halvforminska", steps: thirds4, semis: []int{3, 6, 10}},
		{name: "forminska septim", steps: thirds4, semis: []int{3, 6, 9}},
	}

	shapes[kindDegree] = degreeShapes()

	seven := []int{1, 2, 3, 4, 5, 6, 7}
	shapes[kindScale] = []shape{
		{name: "dur", steps: seven, semis: []int{2, 4, 5, 7, 9, 11, 12}},
		{name: "naturleg moll", steps: seven, semis: []int{2, 3, 5, 7, 8, 10, 12}},
		{name: "harmonisk moll", steps: seven, semis: []int{2, 3, 5, 7, 8, 11, 12}},
		{name: "melodisk moll", steps: seven, semis: []int{2, 3, 5, 7, 9, 11, 12}},
		{name: "dorisk", steps: seven, semis: []int{2, 3, 5, 7, 9, 10, 12}},
		{name: "frygisk", steps: seven, semis: []int{1, 3, 5, 7, 8, 10, 12}},
		{name: "lydisk", steps: seven, semis: []int{2, 4, 6, 7, 9, 11, 12}},
		{name: "miksolydisk", steps: seven, semis: []int{2, 4, 5, 7, 9, 10, 12}},
		{name: "lokrisk", steps: seven, semis: []int{1, 3, 5, 6, 8, 10, 12}},
		{name: "durpentaton", steps: []int{1, 2, 4, 5, 7}, semis: []int{2, 4, 7, 9, 12}},
		{name: "mollpentaton", steps: []int{2, 3, 4, 6, 7}, semis: []int{3, 5, 7, 10, 12}},
	}
}

// Lesson is one step in a program: a set of shapes to tell apart.
type Lesson struct {
	Title     string
	Choices   []int // indices into shapes[kind]
	Style     style
	Questions int  // 0 = endless (free practice)
	Inverted  bool // chords: played in an inversion, the root not lowest
	Keys      bool // degrees: the key moves from question to question
}

// written reports whether the lesson is read: it asks augmented or
// diminished intervals, which sound as others do, so its notes are shown
// before the answer.
func (l Lesson) written() bool {
	for _, c := range l.Choices {
		if c >= heard {
			return true
		}
	}
	return false
}

// silent reports whether the open program is read in silence: the notes
// are shown and nothing sounds until the answer (intervallbestemmelse).
func (g *Game) silent() bool {
	return g.program >= 0 && g.programs[g.program].Silent
}

// shown reports whether the notes may be written before the answer: the
// read (augmented/diminished) lessons, and the silent programs.
func (g *Game) shown() bool { return g.lesson.written() || g.silent() }

// heardOf are the shapes of a kind told apart by ear: all but the
// augmented and diminished intervals.
func heardOf(k kind) []shape {
	if k == kindDegree {
		return nil // no medals, no cards: a lesson of their own
	}
	if k == kindInterval {
		return shapes[k][:heard]
	}
	return shapes[k]
}

// Program is a sequence of lessons that grows harder step by step.
type Program struct {
	ID      string // key in the progress file, never change it
	Title   string
	About   string
	Kind    kind
	Lessons []Lesson
	Bass    bool // written in the bass clef, two octaves lower
	// Circle: a degree program whose second cadence is in a
	// neighbour key on the circle of fifths (circleoffifths.go)
	Circle bool
	Stage  int // rhythm: index into rhythmStages (rhythm.go)
	// Signs: the circle's lessons that are read, not heard, by number
	Signs map[int]bool
	// Silent: the notes are shown and read, nothing sounds until the
	// answer, when the shape plays as the fasit (intervallbestemmelse).
	Silent bool
	// Step: the tone ladder, a screen of its own (wholehalfsteps.go).
	Step bool
	// KeySigs: faste forteikn, a screen of its own (keysignatures.go).
	KeySigs bool
}

// Group is one home card and its page: one program, or several that
// belong together, each a section of the page under its heading.
type Group struct {
	Title    string
	About    string
	Programs []int    // indices into programs
	Headings []string // one per program: its card on the group's home
	Kind     kind     // what its free practice asks
	Circle   bool     // free practice asks neighbour keys
	// A group with many programs has pages of its own for them: Subs
	// are those groups, each a card on its home. They stand last in
	// the list, not on the home screen; Under is their group, plus 1.
	Subs  []int
	Under int
}

// buildGroups puts the programs on the home cards: the F clef with
// the intervals; every other program has a card of its own.
func buildGroups(programs []Program) []Group {
	at := func(id string) int {
		for i, p := range programs {
			if p.ID == id {
				return i
			}
		}
		panic("no program " + id)
	}
	one := func(id string, k kind) Group {
		p := programs[at(id)]
		return Group{Title: p.Title, About: p.About,
			Programs: []int{at(id)}, Kind: k,
			Headings: []string{"Leksjonar"}}
	}
	circle := one("kvintsirkel", kindDegree)
	circle.Circle = true
	// Tonekjønn is a section with two under-cards: the dur/moll
	// trainer and Tonetrinn. Nesting them saves a home card.
	major := one("tonekjonn", kindScale)
	major.Title = "Skala"
	triad := one("tonekjonn-treklang", kindChord)
	degree := one("tonetrinn", kindDegree)
	groups := rhythmPages(programs, []Group{
		{
			Title: "Intervall",
			About: "Frå kvint og oktav til alle tolv intervalla, " +
				"i G- og F-nøkkel.",
			Programs: []int{at("intervall"), at("bass"),
				at("tonestige"), at("intervall-stille")},
			Headings: []string{"G-nøkkel", "F-nøkkel",
				"Tonestige", "Les utan lyd"},
			Kind: kindInterval,
		},
		one("akkordar", kindChord),
		{
			Title: "Skalaer",
			About: programs[at("skalaer")].About,
			Programs: []int{at("skalaer"),
				at("forteikn")},
			Headings: []string{"Leksjonar", "Faste forteikn"},
			Kind:     kindScale,
		},
		{
			Title: "Tonekjønn",
			About: "Dur mot moll på gehør, " +
				"og dei sju tonetrinna.",
			Programs: []int{at("tonekjonn"), at("tonetrinn")},
			Kind:     kindScale,
		},
		circle,
		rhythmGroup(programs),
	})
	for i := range groups {
		if groups[i].Title == "Tonekjønn" && groups[i].Under == 0 {
			major.Under, triad.Under, degree.Under = i+1, i+1, i+1
			groups[i].Subs = []int{len(groups),
				len(groups) + 1, len(groups) + 2}
			groups = append(groups, major, triad, degree)
			break
		}
	}
	return groups
}

// PassPercent is the score that counts a lesson as done.
const PassPercent = 80

func all(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func buildPrograms() []Program {
	return append([]Program{
		{
			ID:    "intervall",
			Title: "Intervall",
			About: "Frå kvint og oktav til alle tolv intervalla, oppover, nedover og i samklang.",
			Kind:  kindInterval,
			Lessons: []Lesson{
				{"Rein kvint og rein oktav", []int{r5, r8}, styleUp, 10, false, false},
				{"Stor ters og rein kvint", []int{s3, r5}, styleUp, 10, false, false},
				{"Rein kvart og rein kvint", []int{r4, r5}, styleUp, 10, false, false},
				{"Kvart, kvint og oktav", []int{r4, r5, r8}, styleUp, 12, false, false},
				{"Ters, kvart, kvint og oktav", []int{s3, r4, r5, r8}, styleUp, 12, false, false},
				{"Vesle og store ters", []int{v3, s3}, styleUp, 10, false, false},
				{"Vesle og store sekund", []int{v2, s2}, styleUp, 10, false, false},
				{"Sekundar og tersar", []int{v2, s2, v3, s3}, styleUp, 12, false, false},
				{"Tritonus mellom kvart og kvint", []int{r4, tt, r5}, styleUp, 12, false, false},
				{"Vesle og store sekst", []int{v6, s6}, styleUp, 10, false, false},
				{"Vesle og store septim", []int{v7, s7}, styleUp, 10, false, false},
				{"Sekstar og septimar", []int{v6, s6, v7, s7}, styleUp, 12, false, false},
				{"Alle intervall oppover", all(12), styleUp, 20, false, false},
				{"Alle intervall nedover", all(12), styleDown, 20, false, false},
				{"Alle intervall i samklang", all(12), styleTogether, 20, false, false},
				// reading: the notes shown, the interval named as written
				{"Les: sekundar og tersar", []int{s2, v3, fs2, fm3}, styleUp, 12, false, false},
				{"Les: tersar og kvartar", []int{s3, r4, fs3, fm4}, styleUp, 12, false, false},
				{"Les: kvartar og kvintar", []int{r5, fs4, fm5, fm6}, styleUp, 12, false, false},
				{"Les: sekstar og septimar", []int{v6, s6, fs5, fm7}, styleUp, 12, false, false},
				{"Les: septimar og oktav", []int{v7, s7, fs6, fm8}, styleUp, 12, false, false},
				{"Les: alle forstørra og forminska", all(heard + 11)[heard:], styleUp, 20, false, false},
			},
		},
		{
			ID:    "bass",
			Title: "F-nøkkel",
			About: "Intervalla i F-nøkkel, to oktavar lågare: frå kvint og oktav til alle tolv.",
			Kind:  kindInterval,
			Bass:  true,
			Lessons: []Lesson{
				{"Rein kvint og rein oktav", []int{r5, r8}, styleUp, 10, false, false},
				{"Ters, kvart, kvint og oktav", []int{s3, r4, r5, r8}, styleUp, 12, false, false},
				{"Sekundar og tersar", []int{v2, s2, v3, s3}, styleUp, 12, false, false},
				{"Tritonus mellom kvart og kvint", []int{r4, tt, r5}, styleUp, 12, false, false},
				{"Sekstar og septimar", []int{v6, s6, v7, s7}, styleUp, 12, false, false},
				{"Alle intervall oppover", all(12), styleUp, 20, false, false},
				{"Alle intervall nedover", all(12), styleDown, 20, false, false},
				{"Alle intervall i samklang", all(12), styleTogether, 20, false, false},
			},
		},
		{
			ID:    "tonestige",
			Title: "Tonestige",
			About: "Halvt steg mot heilt steg på ein stige, " +
				"før notelinja.",
			Kind: kindInterval,
			Step: true,
			Lessons: []Lesson{
				{"G-nøkkel", nil, styleUp, 0,
					false, false},
				{"F-nøkkel", nil, styleUp, 0,
					false, false},
				{"Begge nøklane", nil, styleUp, 0,
					false, false},
			},
		},
		{
			ID:    "intervall-stille",
			Title: "Les utan lyd",
			About: "Sjå notane og bestem intervallet, " +
				"så lyder det som fasit.",
			Kind:   kindInterval,
			Silent: true,
			Lessons: []Lesson{
				{"Sekundar og tersar", []int{v2, s2, v3, s3},
					styleUp, 12, false, false},
				{"Kvartar og kvintar", []int{r4, tt, r5},
					styleUp, 12, false, false},
				{"Sekstar og septimar", []int{v6, s6, v7, s7},
					styleUp, 12, false, false},
				{"Alle intervall", all(12),
					styleUp, 20, false, false},
			},
		},
		{
			ID:    "akkordar",
			Title: "Akkordar",
			About: "Treklangar først, så sus-akkordar og firklangar. Brotne akkordar før samklang.",
			Kind:  kindChord,
			Lessons: []Lesson{
				{"Dur og moll, broten akkord", []int{major, minor}, styleUp, 10, false, false},
				{"Dur og moll, samklang", []int{major, minor}, styleTogether, 10, false, false},
				{"Dur, moll og forminska", []int{major, minor, dim}, styleTogether, 12, false, false},
				{"Dur, moll og forstørra", []int{major, minor, aug}, styleTogether, 12, false, false},
				{"Dei fire treklangane", []int{major, minor, dim, aug}, styleTogether, 12, false, false},
				{"Sus4 og sus2 mot dur", []int{major, sus4, sus2}, styleTogether, 12, false, false},
				{"Treklangar og sus-akkordar", []int{major, minor, dim, aug, sus4, sus2}, styleTogether, 15, false, false},
				{"Dur og dominantseptim", []int{major, dom7}, styleTogether, 10, false, false},
				{"Dominantseptim og maj7", []int{dom7, maj7}, styleTogether, 10, false, false},
				{"Moll7, dominantseptim og maj7", []int{minor7, dom7, maj7}, styleTogether, 12, false, false},
				{"Halvforminska og forminska septim", []int{halfDim, dim7}, styleTogether, 10, false, false},
				{"Dei fem firklangane", []int{dom7, maj7, minor7, halfDim, dim7}, styleTogether, 15, false, false},
				{"Alle akkordar", all(11), styleTogether, 20, false, false},
				// inversions: the lowest tone is no longer the root, which is
				// then the bonus to name
				{"Dur og moll i omvending", []int{major, minor}, styleTogether, 12, true, false},
				{"Dei fire treklangane i omvending", []int{major, minor, dim, aug}, styleTogether, 15, true, false},
				{"Firklangar i omvending", []int{dom7, maj7, minor7, halfDim, dim7}, styleTogether, 15, true, false},
			},
		},
		{
			ID:    "skalaer",
			Title: "Skalaer",
			About: "Dur og dei tre mollskalaene, pentatone skalaer og kyrkjetoneartane.",
			Kind:  kindScale,
			Lessons: []Lesson{
				{"Dur og naturleg moll", []int{skMajor, skMinor}, styleUp, 10, false, false},
				{"Naturleg og harmonisk moll", []int{skMinor, skHarmonic}, styleUp, 10, false, false},
				{"Dei tre mollskalaene", []int{skMinor, skHarmonic, skMelodic}, styleUp, 12, false, false},
				{"Dur og dei tre mollskalaene", []int{skMajor, skMinor, skHarmonic, skMelodic}, styleUp, 12, false, false},
				{"Durpentaton og mollpentaton", []int{skMajorPenta, skMinorPenta}, styleUp, 10, false, false},
				{"Dur, lydisk og miksolydisk", []int{skMajor, skLydian, skMixolydian}, styleUp, 12, false, false},
				{"Naturleg moll, dorisk og frygisk", []int{skMinor, skDorian, skPhrygian}, styleUp, 12, false, false},
				{"Dei sju kyrkjetoneartane", []int{skMajor, skDorian, skPhrygian, skLydian, skMixolydian, skMinor, skLocrian}, styleUp, 15, false, false},
				{"Alle skalaer oppover", all(11), styleUp, 20, false, false},
				{"Alle skalaer nedover", all(11), styleDown, 20, false, false},
			},
		},
		{
			ID:    "forteikn",
			Title: "Faste forteikn",
			About: "Forteikna til kvar toneart, " +
				"og den parallelle mollen.",
			Kind:    kindScale,
			KeySigs: true,
			// the most signs a lesson's keys have (keySigMax)
			Lessons: []Lesson{
				{"Inga eller eitt forteikn", nil, styleUp, 0,
					false, false},
				{"Opp til tre", nil, styleUp, 0, false, false},
				{"Opp til fem", nil, styleUp, 0, false, false},
				{"Alle toneartane", nil, styleUp, 0,
					false, false},
			},
		},
		{
			ID:    "tonekjonn",
			Title: "Tonekjønn",
			About: "Høyr ein skala og svar om " +
				"han går i dur eller moll.",
			Kind: kindScale,
			Lessons: []Lesson{
				{"Dur og naturleg moll", []int{skMajor, skMinor},
					styleUp, 10, false, false},
				{"Dur og harmonisk moll",
					[]int{skMajor, skHarmonic},
					styleUp, 10, false, false},
				{"Dur og melodisk moll",
					[]int{skMajor, skMelodic},
					styleUp, 10, false, false},
				{"Dur og dei tre mollskalaene", []int{skMajor,
					skMinor, skHarmonic, skMelodic},
					styleUp, 12, false, false},
			},
		},
		{
			ID:    "tonekjonn-treklang",
			Title: "Treklang",
			About: "Høyr ein treklang og svar " +
				"dur eller moll, slik prøva spør.",
			Kind: kindChord,
			Lessons: []Lesson{
				{"Dur og moll i samklang", []int{major, minor},
					styleTogether, 10, false, false},
				{"Dur og moll, brotne", []int{major, minor},
					styleUp, 10, false, false},
			},
		},
		{
			ID:    "tonetrinn",
			Title: "Tonetrinn",
			About: "Ein kadens set tonearten, så kjem éin tone: kva trinn er han?",
			Kind:  kindDegree,
			Lessons: []Lesson{
				{"C, E og G", []int{0, 2, 4}, styleUp, 12, false, false},
				{"C, F og G", []int{0, 3, 4}, styleUp, 12, false, false},
				{"C, D og E", []int{0, 1, 2}, styleUp, 12, false, false},
				{"Frå C til G", []int{0, 1, 2, 3, 4}, styleUp, 15, false, false},
				{"G, A, H og C", []int{4, 5, 6, 0}, styleUp, 15, false, false},
				{"Alle sju i C-dur", all(7), styleUp, 20, false, false},
				{"Alle sju i fleire toneartar", all(7), styleUp, 20, false, true},
			},
		},
		circleProgram(),
	}, rhythmPrograms()...)
}

// circleProgram: the shapes are the degrees, each the new key's
// tonic, major on 1, 4 and 5, minor on 2, 3 and 6 (circleMinor).
func circleProgram() Program {
	l := func(title string, choices []int, n int, keys bool) Lesson {
		return Lesson{Title: title, Choices: choices, Style: styleUp,
			Questions: n, Keys: keys}
	}
	all6 := []int{0, 1, 2, 3, 4, 5}
	p := Program{
		ID:    "kvintsirkel",
		Title: "Kvintsirkel",
		About: "Ein kadens set tonearten, så kjem ein kadens i " +
			"ein nabotoneart: kva for ein?",
		Kind:   kindDegree,
		Circle: true,
		Lessons: []Lesson{
			// heard and read by turns (Sak 147): the same keys by
			// ear, then by their signatures, a step on each time
			l("G og F: eitt steg kvar veg", []int{4, 3}, 10, false),
			l("Les: C, G og F", []int{0, 4, 3}, 10, false),
			l("C og parallellen a-moll", []int{0, 5}, 10, false),
			l("G, F og a-moll", []int{4, 3, 5}, 12, false),
			l("Les: dur og parallellar", all6, 12, false),
			l("Mollnaboane a, e og d", []int{5, 2, 1}, 12, false),
			l("Alle naboane til C", all6, 15, false),
			l("Les: fleire toneartar", all6, 15, true),
			l("Naboane i fleire toneartar", all6, 20, true),
		},
		// the lessons that are read: the key's signature is shown,
		// and nothing sounds before the answer
		Signs: map[int]bool{1: true, 4: true, 7: true},
	}
	return p
}

// freeAbout is what free practice of each kind is, on its card.
var freeAbout = map[kind]string{
	kindInterval: "Alle intervalla utan ende. Vel sjølv retning og " +
		"kva intervall som er med.",
	kindChord:  "Alle akkordane utan ende. Vel sjølv kva som er med.",
	kindScale:  "Alle skalaene utan ende. Vel sjølv kva som er med.",
	kindDegree: "Alle sju trinna utan ende, i fleire toneartar.",
	kindRhythm: rhythmFreeAbout,
}

// circleFreeAbout is what free practice on the circle is.
const circleFreeAbout = "Alle naboane utan ende, i fleire toneartar."

// freePractice is the endless exercise with every shape of kind k
// told apart by ear (every degree, the key moving); circle: every
// neighbour key, the home key moving.
func freePractice(k kind, circle bool) Lesson {
	if circle {
		return Lesson{Title: "Fri øving", Choices: all(6),
			Style: styleUp, Keys: true}
	}
	if k == kindDegree {
		return Lesson{Title: "Fri øving", Choices: all(7),
			Style: styleUp, Keys: true}
	}
	return Lesson{Title: "Fri øving", Choices: all(len(heardOf(k))),
		Style: styleUp}
}
