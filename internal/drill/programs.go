package drill

import "gehoer/internal/localization"

// Kind is the type of thing the ear has to recognise.
type Kind int

const (
	KindInterval Kind = iota
	KindChord
	KindScale
	KindDegree // a degree of a key, heard against a cadence (scaledegrees.go)
	KindRhythm // a bar heard and played in; a screen of its own (rhythm.go)
)

// Style is the way the tones are played.
type Style int

const (
	StyleUp Style = iota
	StyleDown
	StyleTogether
	StyleCount
)

var StyleNames = [...]string{"oppover", "nedover", "samklang"}

// Shape is an interval, a chord or a scale: the tones above a root,
// given both in diatonic steps (for spelling) and in semitones (for sound).
type Shape struct {
	Name  string
	Key   string // keyboard shortcut shown on the button, intervals only
	Steps []int
	Semis []int
}

// Indices into Shapes[KindInterval]: minor, major and perfect. The
// numbers are saved in the cards and the logs, so the order stays.
const (
	Min2 = iota
	Maj2
	Min3
	Maj3
	Perf4
	Tritone
	Perf5
	Min6
	Maj6
	Min7
	Maj7
	Octave
)

// Indices into Shapes[KindInterval] after the twelve: the augmented and
// diminished intervals. Each sounds as one of the twelve and is told from
// it only as written, so they are asked in reading lessons alone, with
// the notes shown (Lesson.Written), and never by ear: not in the game,
// free practice, gjentaking or the collection (Heard).
const (
	aug2 = Octave + 1 + iota // forstørra sekund
	dim3
	aug3
	dim4
	aug4
	dim5
	aug5
	dim6
	aug6
	dim7
	dim8
	Heard = aug2 // the intervals told apart by ear: those before
)

// Indices into Shapes[KindChord]. The chord's name stands first, since
// dim7 alone is an interval too. Saved as the intervals' are.
const (
	chordMajor = iota
	chordMinor
	chordDim
	chordAug
	chordSus4
	chordSus2
	chordDom7
	chordMaj7
	chordMin7
	chordHalfDim
	chordDim7
)

// Indices into Shapes[KindScale], saved as the intervals' are.
const (
	scaleMajor = iota
	scaleMinor
	scaleHarmonic
	scaleMelodic
	scaleDorian
	scalePhrygian
	scaleLydian
	scaleMixolydian
	scaleLocrian
	scaleMajorPenta
	scaleMinorPenta
)

var Shapes [4][]Shape

// BuildShapes fills Shapes with every interval, chord and scale the
// drills ask for. The game calls it once, as it starts.
func BuildShapes() {
	keys := []string{"V 2", "2", "V 3", "3", "4", "T",
		"5", "V 6", "6", "V 7", "7", "8"}
	steps := []int{1, 1, 2, 2, 3, 3, 4, 5, 5, 6, 6, 7}
	Shapes[KindInterval] = nil
	for i, st := range steps {
		Shapes[KindInterval] = append(Shapes[KindInterval], Shape{
			Name:  localization.IntervalName(i + 1),
			Key:   keys[i],
			Steps: []int{st},
			Semis: []int{i + 1},
		})
	}

	Shapes[KindInterval] = append(Shapes[KindInterval],
		Shape{Name: "forstørra sekund", Steps: []int{1}, Semis: []int{3}},
		Shape{Name: "forminska ters", Steps: []int{2}, Semis: []int{2}},
		Shape{Name: "forstørra ters", Steps: []int{2}, Semis: []int{5}},
		Shape{Name: "forminska kvart", Steps: []int{3}, Semis: []int{4}},
		Shape{Name: "forstørra kvart", Steps: []int{3}, Semis: []int{6}},
		Shape{Name: "forminska kvint", Steps: []int{4}, Semis: []int{6}},
		Shape{Name: "forstørra kvint", Steps: []int{4}, Semis: []int{8}},
		Shape{Name: "forminska sekst", Steps: []int{5}, Semis: []int{7}},
		Shape{Name: "forstørra sekst", Steps: []int{5}, Semis: []int{10}},
		Shape{Name: "forminska septim", Steps: []int{6}, Semis: []int{9}},
		Shape{Name: "forminska oktav", Steps: []int{7}, Semis: []int{11}},
	)

	thirds3 := []int{2, 4}
	thirds4 := []int{2, 4, 6}
	Shapes[KindChord] = []Shape{
		{Name: "dur", Steps: thirds3, Semis: []int{4, 7}},
		{Name: "moll", Steps: thirds3, Semis: []int{3, 7}},
		{Name: "forminska", Steps: thirds3, Semis: []int{3, 6}},
		{Name: "forstørra", Steps: thirds3, Semis: []int{4, 8}},
		{Name: "sus4", Steps: []int{3, 4}, Semis: []int{5, 7}},
		{Name: "sus2", Steps: []int{1, 4}, Semis: []int{2, 7}},
		{Name: "dominantseptim", Steps: thirds4, Semis: []int{4, 7, 10}},
		{Name: "maj7", Steps: thirds4, Semis: []int{4, 7, 11}},
		{Name: "moll7", Steps: thirds4, Semis: []int{3, 7, 10}},
		{Name: "halvforminska", Steps: thirds4, Semis: []int{3, 6, 10}},
		{Name: "forminska septim", Steps: thirds4, Semis: []int{3, 6, 9}},
	}

	Shapes[KindDegree] = degreeShapes()

	seven := []int{1, 2, 3, 4, 5, 6, 7}
	Shapes[KindScale] = []Shape{
		{Name: "dur", Steps: seven,
			Semis: []int{2, 4, 5, 7, 9, 11, 12}},
		{Name: "naturleg moll", Steps: seven,
			Semis: []int{2, 3, 5, 7, 8, 10, 12}},
		{Name: "harmonisk moll", Steps: seven,
			Semis: []int{2, 3, 5, 7, 8, 11, 12}},
		{Name: "melodisk moll", Steps: seven,
			Semis: []int{2, 3, 5, 7, 9, 11, 12}},
		{Name: "dorisk", Steps: seven,
			Semis: []int{2, 3, 5, 7, 9, 10, 12}},
		{Name: "frygisk", Steps: seven,
			Semis: []int{1, 3, 5, 7, 8, 10, 12}},
		{Name: "lydisk", Steps: seven,
			Semis: []int{2, 4, 6, 7, 9, 11, 12}},
		{Name: "miksolydisk", Steps: seven,
			Semis: []int{2, 4, 5, 7, 9, 10, 12}},
		{Name: "lokrisk", Steps: seven,
			Semis: []int{1, 3, 5, 6, 8, 10, 12}},
		{Name: "durpentaton", Steps: []int{1, 2, 4, 5, 7},
			Semis: []int{2, 4, 7, 9, 12}},
		{Name: "mollpentaton", Steps: []int{2, 3, 4, 6, 7},
			Semis: []int{3, 5, 7, 10, 12}},
	}
}

// MajorSemis are the semitones of the major scale's degrees over the
// tonic, and the tonic an octave up.
var MajorSemis = [...]int{0, 2, 4, 5, 7, 9, 11, 12}

// degreeShapes are the seven degrees, named as they are in c major; in
// another key the buttons name the real notes (choiceLabel).
func degreeShapes() []Shape {
	var out []Shape
	for d := 0; d < 7; d++ {
		out = append(out, Shape{
			Name:  localization.LetterNames[d],
			Steps: []int{d},
			Semis: []int{MajorSemis[d]},
		})
	}
	return out
}

// Lesson is one step in a program: a set of shapes to tell apart.
type Lesson struct {
	Title     string
	Choices   []int // indices into Shapes[kind]
	Style     Style
	Questions int  // 0 = endless (free practice)
	Inverted  bool // chords: played in an inversion, the root not lowest
	Keys      bool // degrees: the key moves from question to question
	Scale     int  // neste steg: its scale, in Shapes[KindScale]
}

// Scored reports whether the lesson has an end, and so a score to pass it
// with. The pages that go on for as long as the player likes have none.
func (l Lesson) Scored() bool { return l.Questions > 0 }

// Written reports whether the lesson is read: it asks augmented or
// diminished intervals, which sound as others do, so its notes are shown
// before the answer.
func (l Lesson) Written() bool {
	for _, c := range l.Choices {
		if c >= Heard {
			return true
		}
	}
	return false
}

// HeardOf are the shapes of a kind told apart by ear: all but the
// augmented and diminished intervals.
func HeardOf(k Kind) []Shape {
	if k == KindDegree {
		return nil // no medals, no cards: a lesson of their own
	}
	if k == KindInterval {
		return Shapes[k][:Heard]
	}
	return Shapes[k]
}

// Program is a sequence of lessons that grows harder step by step.
type Program struct {
	ID      string // key in the progress file, never change it
	Title   string
	About   string
	Kind    Kind
	Lessons []Lesson
	Bass    bool // written in the bass clef, two octaves lower
	// Circle: a degree program whose second cadence is in a
	// neighbour key on the circle of fifths (circleoffifths.go)
	Circle bool
	Stage  int // rhythm: index into RhythmStages (rhythm.go)
	// Signs: the circle's lessons that are read, not heard, by number
	Signs map[int]bool
	// Silent: the notes are shown and read, nothing sounds until the
	// answer, when the shape plays as the fasit (intervallbestemmelse).
	Silent bool
	// Step: the tone ladder, a page of its own (internal/ladder).
	Step bool
	// KeySigs: faste forteikn, a page of its own (internal/signature).
	KeySigs bool
	// ScaleSteps: neste steg, a page of its own (internal/nextstep). Its
	// lessons are a scale each, and all of them are open.
	ScaleSteps bool
}

// Listens reports whether the program has «Lytt». Pages that only ask do not.
func (p Program) Listens() bool { return !p.Step && !p.KeySigs }

// Group is one home card and its page: one program, or several that
// belong together, each a section of the page under its heading.
type Group struct {
	Title    string
	About    string
	Programs []int    // indices into programs
	Headings []string // one per program: its card on the group's home
	Kind     Kind     // what its free practice asks
	Circle   bool     // free practice asks neighbour keys
	// A group with many programs has pages of its own for them: Subs
	// are those groups, each a card on its home. They stand last in
	// the list, not on the home screen; Under is their group, plus 1.
	Subs  []int
	Under int
}

// BuildGroups puts the programs on the home cards: the F clef with
// the intervals; every other program has a card of its own.
func BuildGroups(programs []Program) []Group {
	at := func(id string) int {
		for i, p := range programs {
			if p.ID == id {
				return i
			}
		}
		panic("no program " + id)
	}
	one := func(id string, k Kind) Group {
		p := programs[at(id)]
		return Group{Title: p.Title, About: p.About,
			Programs: []int{at(id)}, Kind: k,
			Headings: []string{"Leksjonar"}}
	}
	circle := one("kvintsirkel", KindDegree)
	circle.Circle = true
	// Tonekjønn is a section with two under-cards: the dur/moll
	// trainer and Tonetrinn. Nesting them saves a home card.
	major := one("tonekjonn", KindScale)
	major.Title = "Skala"
	triad := one("tonekjonn-treklang", KindChord)
	degree := one("tonetrinn", KindDegree)
	groups := rhythmPages(programs, []Group{
		{
			Title: "Intervall",
			About: "Frå kvint og oktav til alle tolv intervalla, " +
				"i G- og F-nøkkel.",
			Programs: []int{at("intervall"), at("bass"),
				at("tonestige"), at("intervall-stille")},
			Headings: []string{"G-nøkkel", "F-nøkkel",
				"Tonestige", "Les utan lyd"},
			Kind: KindInterval,
		},
		one("akkordar", KindChord),
		{
			Title: "Skalaer",
			About: programs[at("skalaer")].About,
			Programs: []int{at("skalaer"), at("neste-steg"),
				at("forteikn")},
			Headings: []string{"Leksjonar", "Neste steg",
				"Faste forteikn"},
			Kind: KindScale,
		},
		{
			Title: "Tonekjønn",
			About: "Dur mot moll på gehør, " +
				"og dei sju tonetrinna.",
			Programs: []int{at("tonekjonn"), at("tonetrinn")},
			Kind:     KindScale,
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

func BuildPrograms() []Program {
	return append([]Program{
		{
			ID:    "intervall",
			Title: "Intervall",
			About: "Frå kvint og oktav til alle tolv intervalla, " +
				"oppover, nedover og i samklang.",
			Kind: KindInterval,
			Lessons: []Lesson{
				{Title: "Rein kvint og rein oktav",
					Choices: []int{Perf5, Octave},
					Style:   StyleUp, Questions: 10},
				{Title: "Stor ters og rein kvint",
					Choices: []int{Maj3, Perf5},
					Style:   StyleUp, Questions: 10},
				{Title: "Rein kvart og rein kvint",
					Choices: []int{Perf4, Perf5},
					Style:   StyleUp, Questions: 10},
				{Title: "Kvart, kvint og oktav",
					Choices: []int{Perf4, Perf5, Octave},
					Style:   StyleUp, Questions: 12},
				{Title: "Ters, kvart, kvint og oktav",
					Choices: []int{Maj3, Perf4, Perf5,
						Octave},
					Style: StyleUp, Questions: 12},
				{Title: "Vesle og store ters",
					Choices: []int{Min3, Maj3},
					Style:   StyleUp, Questions: 10},
				{Title: "Vesle og store sekund",
					Choices: []int{Min2, Maj2},
					Style:   StyleUp, Questions: 10},
				{Title: "Sekundar og tersar",
					Choices: []int{Min2, Maj2, Min3, Maj3},
					Style:   StyleUp, Questions: 12},
				{Title: "Tritonus mellom kvart og kvint",
					Choices: []int{Perf4, Tritone, Perf5},
					Style:   StyleUp, Questions: 12},
				{Title: "Vesle og store sekst",
					Choices: []int{Min6, Maj6},
					Style:   StyleUp, Questions: 10},
				{Title: "Vesle og store septim",
					Choices: []int{Min7, Maj7},
					Style:   StyleUp, Questions: 10},
				{Title: "Sekstar og septimar",
					Choices: []int{Min6, Maj6, Min7, Maj7},
					Style:   StyleUp, Questions: 12},
				{Title: "Alle intervall oppover",
					Choices: all(12),
					Style:   StyleUp, Questions: 20},
				{Title: "Alle intervall nedover",
					Choices: all(12),
					Style:   StyleDown, Questions: 20},
				{Title: "Alle intervall i samklang",
					Choices: all(12),
					Style:   StyleTogether, Questions: 20},
				// reading: the notes shown, the interval named
				// as written
				{Title: "Les: sekundar og tersar",
					Choices: []int{Maj2, Min3, aug2, dim3},
					Style:   StyleUp, Questions: 12},
				{Title: "Les: tersar og kvartar",
					Choices: []int{Maj3, Perf4, aug3, dim4},
					Style:   StyleUp, Questions: 12},
				{Title: "Les: kvartar og kvintar",
					Choices: []int{Perf5, aug4, dim5, dim6},
					Style:   StyleUp, Questions: 12},
				{Title: "Les: sekstar og septimar",
					Choices: []int{Min6, Maj6, aug5, dim7},
					Style:   StyleUp, Questions: 12},
				{Title: "Les: septimar og oktav",
					Choices: []int{Min7, Maj7, aug6, dim8},
					Style:   StyleUp, Questions: 12},
				{Title: "Les: alle forstørra og forminska",
					Choices: all(Heard + 11)[Heard:],
					Style:   StyleUp, Questions: 20},
			},
		},
		{
			ID:    "bass",
			Title: "F-nøkkel",
			About: "Intervalla i F-nøkkel, to oktavar lågare: " +
				"frå kvint og oktav til alle tolv.",
			Kind: KindInterval,
			Bass: true,
			Lessons: []Lesson{
				{Title: "Rein kvint og rein oktav",
					Choices: []int{Perf5, Octave},
					Style:   StyleUp, Questions: 10},
				{Title: "Ters, kvart, kvint og oktav",
					Choices: []int{Maj3, Perf4, Perf5,
						Octave},
					Style: StyleUp, Questions: 12},
				{Title: "Sekundar og tersar",
					Choices: []int{Min2, Maj2, Min3, Maj3},
					Style:   StyleUp, Questions: 12},
				{Title: "Tritonus mellom kvart og kvint",
					Choices: []int{Perf4, Tritone, Perf5},
					Style:   StyleUp, Questions: 12},
				{Title: "Sekstar og septimar",
					Choices: []int{Min6, Maj6, Min7, Maj7},
					Style:   StyleUp, Questions: 12},
				{Title: "Alle intervall oppover",
					Choices: all(12),
					Style:   StyleUp, Questions: 20},
				{Title: "Alle intervall nedover",
					Choices: all(12),
					Style:   StyleDown, Questions: 20},
				{Title: "Alle intervall i samklang",
					Choices: all(12),
					Style:   StyleTogether, Questions: 20},
			},
		},
		{
			ID:    "tonestige",
			Title: "Tonestige",
			About: "Halvt steg mot heilt steg på ein stige, " +
				"før notelinja.",
			Kind: KindInterval,
			Step: true,
			Lessons: []Lesson{
				{Title: "G-nøkkel"},
				{Title: "F-nøkkel"},
				{Title: "Begge nøklane"},
			},
		},
		{
			ID:    "intervall-stille",
			Title: "Les utan lyd",
			About: "Sjå notane og bestem intervallet, " +
				"så lyder det som fasit.",
			Kind:   KindInterval,
			Silent: true,
			Lessons: []Lesson{
				{Title: "Sekundar og tersar",
					Choices: []int{Min2, Maj2, Min3, Maj3},
					Style:   StyleUp, Questions: 12},
				{Title: "Kvartar og kvintar",
					Choices: []int{Perf4, Tritone, Perf5},
					Style:   StyleUp, Questions: 12},
				{Title: "Sekstar og septimar",
					Choices: []int{Min6, Maj6, Min7, Maj7},
					Style:   StyleUp, Questions: 12},
				{Title: "Alle intervall",
					Choices: all(12),
					Style:   StyleUp, Questions: 20},
			},
		},
		{
			ID:    "akkordar",
			Title: "Akkordar",
			About: "Treklangar først, så sus-akkordar og firklangar. " +
				"Brotne akkordar før samklang.",
			Kind: KindChord,
			Lessons: []Lesson{
				{Title: "Dur og moll, broten akkord",
					Choices: []int{chordMajor, chordMinor},
					Style:   StyleUp, Questions: 10},
				{Title: "Dur og moll, samklang",
					Choices: []int{chordMajor, chordMinor},
					Style:   StyleTogether, Questions: 10},
				{Title: "Dur, moll og forminska",
					Choices: []int{chordMajor, chordMinor,
						chordDim},
					Style: StyleTogether, Questions: 12},
				{Title: "Dur, moll og forstørra",
					Choices: []int{chordMajor, chordMinor,
						chordAug},
					Style: StyleTogether, Questions: 12},
				{Title: "Dei fire treklangane",
					Choices: []int{chordMajor, chordMinor,
						chordDim, chordAug},
					Style: StyleTogether, Questions: 12},
				{Title: "Sus4 og sus2 mot dur",
					Choices: []int{chordMajor, chordSus4,
						chordSus2},
					Style: StyleTogether, Questions: 12},
				{Title: "Treklangar og sus-akkordar",
					Choices: []int{chordMajor, chordMinor,
						chordDim, chordAug,
						chordSus4, chordSus2},
					Style: StyleTogether, Questions: 15},
				{Title: "Dur og dominantseptim",
					Choices: []int{chordMajor, chordDom7},
					Style:   StyleTogether, Questions: 10},
				{Title: "Dominantseptim og maj7",
					Choices: []int{chordDom7, chordMaj7},
					Style:   StyleTogether, Questions: 10},
				{Title: "Moll7, dominantseptim og maj7",
					Choices: []int{chordMin7, chordDom7,
						chordMaj7},
					Style: StyleTogether, Questions: 12},
				{Title: "Halvforminska og forminska septim",
					Choices: []int{chordHalfDim, chordDim7},
					Style:   StyleTogether, Questions: 10},
				{Title: "Dei fem firklangane",
					Choices: []int{chordDom7, chordMaj7,
						chordMin7, chordHalfDim,
						chordDim7},
					Style: StyleTogether, Questions: 15},
				{Title: "Alle akkordar",
					Choices: all(11),
					Style:   StyleTogether, Questions: 20},
				// inversions: the lowest tone is no longer the
				// root, which is then the bonus to name
				{Title: "Dur og moll i omvending",
					Choices: []int{chordMajor, chordMinor},
					Style:   StyleTogether, Questions: 12,
					Inverted: true},
				{Title: "Dei fire treklangane i omvending",
					Choices: []int{chordMajor, chordMinor,
						chordDim, chordAug},
					Style: StyleTogether, Questions: 15,
					Inverted: true},
				{Title: "Firklangar i omvending",
					Choices: []int{chordDom7, chordMaj7,
						chordMin7, chordHalfDim,
						chordDim7},
					Style: StyleTogether, Questions: 15,
					Inverted: true},
			},
		},
		{
			ID:    "skalaer",
			Title: "Skalaer",
			About: "Dur og dei tre mollskalaene, " +
				"pentatone skalaer og kyrkjetoneartane.",
			Kind: KindScale,
			Lessons: []Lesson{
				{Title: "Dur og naturleg moll",
					Choices: []int{scaleMajor, scaleMinor},
					Style:   StyleUp, Questions: 10},
				{Title: "Naturleg og harmonisk moll",
					Choices: []int{scaleMinor,
						scaleHarmonic},
					Style: StyleUp, Questions: 10},
				{Title: "Dei tre mollskalaene",
					Choices: []int{scaleMinor,
						scaleHarmonic, scaleMelodic},
					Style: StyleUp, Questions: 12},
				{Title: "Dur og dei tre mollskalaene",
					Choices: []int{scaleMajor, scaleMinor,
						scaleHarmonic, scaleMelodic},
					Style: StyleUp, Questions: 12},
				{Title: "Durpentaton og mollpentaton",
					Choices: []int{scaleMajorPenta,
						scaleMinorPenta},
					Style: StyleUp, Questions: 10},
				{Title: "Dur, lydisk og miksolydisk",
					Choices: []int{scaleMajor, scaleLydian,
						scaleMixolydian},
					Style: StyleUp, Questions: 12},
				{Title: "Naturleg moll, dorisk og frygisk",
					Choices: []int{scaleMinor, scaleDorian,
						scalePhrygian},
					Style: StyleUp, Questions: 12},
				{Title: "Dei sju kyrkjetoneartane",
					Choices: []int{scaleMajor, scaleDorian,
						scalePhrygian, scaleLydian,
						scaleMixolydian, scaleMinor,
						scaleLocrian},
					Style: StyleUp, Questions: 15},
				{Title: "Alle skalaer oppover",
					Choices: all(11),
					Style:   StyleUp, Questions: 20},
				{Title: "Alle skalaer nedover",
					Choices: all(11),
					Style:   StyleDown, Questions: 20},
			},
		},
		{
			ID:    "forteikn",
			Title: "Faste forteikn",
			About: "Forteikna til kvar toneart, " +
				"og den parallelle mollen.",
			Kind:    KindScale,
			KeySigs: true,
			// the most signs a lesson's keys have: maxSigns in
			// internal/signature
			Lessons: []Lesson{
				{Title: "Inga eller eitt forteikn"},
				{Title: "Opp til tre"},
				{Title: "Opp til fem"},
				{Title: "Alle toneartane"},
			},
		},
		{
			ID:    "tonekjonn",
			Title: "Tonekjønn",
			About: "Høyr ein skala og svar om " +
				"han går i dur eller moll.",
			Kind: KindScale,
			Lessons: []Lesson{
				{Title: "Dur og naturleg moll",
					Choices: []int{scaleMajor, scaleMinor},
					Style:   StyleUp, Questions: 10},
				{Title: "Dur og harmonisk moll",
					Choices: []int{scaleMajor,
						scaleHarmonic},
					Style: StyleUp, Questions: 10},
				{Title: "Dur og melodisk moll",
					Choices: []int{scaleMajor,
						scaleMelodic},
					Style: StyleUp, Questions: 10},
				{Title: "Dur og dei tre mollskalaene",
					Choices: []int{scaleMajor, scaleMinor,
						scaleHarmonic, scaleMelodic},
					Style: StyleUp, Questions: 12},
			},
		},
		{
			ID:    "tonekjonn-treklang",
			Title: "Treklang",
			About: "Høyr ein treklang og svar " +
				"dur eller moll, slik prøva spør.",
			Kind: KindChord,
			Lessons: []Lesson{
				{Title: "Dur og moll i samklang",
					Choices: []int{chordMajor, chordMinor},
					Style:   StyleTogether, Questions: 10},
				{Title: "Dur og moll, brotne",
					Choices: []int{chordMajor, chordMinor},
					Style:   StyleUp, Questions: 10},
			},
		},
		{
			ID:    "tonetrinn",
			Title: "Tonetrinn",
			About: "Ein kadens set tonearten, så kjem éin tone: " +
				"kva trinn er han?",
			Kind: KindDegree,
			Lessons: []Lesson{
				{Title: "C, E og G",
					Choices: []int{0, 2, 4},
					Style:   StyleUp, Questions: 12},
				{Title: "C, F og G",
					Choices: []int{0, 3, 4},
					Style:   StyleUp, Questions: 12},
				{Title: "C, D og E",
					Choices: []int{0, 1, 2},
					Style:   StyleUp, Questions: 12},
				{Title: "Frå C til G",
					Choices: []int{0, 1, 2, 3, 4},
					Style:   StyleUp, Questions: 15},
				{Title: "G, A, H og C",
					Choices: []int{4, 5, 6, 0},
					Style:   StyleUp, Questions: 15},
				{Title: "Alle sju i C-dur",
					Choices: all(7),
					Style:   StyleUp, Questions: 20},
				{Title: "Alle sju i fleire toneartar",
					Choices: all(7),
					Style:   StyleUp, Questions: 20,
					Keys: true},
			},
		},
		circleProgram(),
		{
			ID:    "neste-steg",
			Title: "Neste steg",
			About: "Høyr ein tone i skalaen, " +
				"og finn neste steg opp eller ned.",
			Kind:       KindScale,
			ScaleSteps: true,
			Lessons: []Lesson{
				{Title: "Dur", Scale: scaleMajor},
				{Title: "Harmonisk moll", Scale: scaleHarmonic},
			},
		},
	}, rhythmPrograms()...)
}

// circleProgram: the shapes are the degrees, each the new key's
// tonic, major on 1, 4 and 5, minor on 2, 3 and 6 (gamut.MinorDegree).
func circleProgram() Program {
	l := func(title string, choices []int, n int, keys bool) Lesson {
		return Lesson{Title: title, Choices: choices, Style: StyleUp,
			Questions: n, Keys: keys}
	}
	all6 := []int{0, 1, 2, 3, 4, 5}
	p := Program{
		ID:    "kvintsirkel",
		Title: "Kvintsirkel",
		About: "Ein kadens set tonearten, så kjem ein kadens i " +
			"ein nabotoneart: kva for ein?",
		Kind:   KindDegree,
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

// FreeAbout is what free practice of each kind is, on its card.
var FreeAbout = map[Kind]string{
	KindInterval: "Alle intervalla utan ende. Vel sjølv retning og " +
		"kva intervall som er med.",
	KindChord:  "Alle akkordane utan ende. Vel sjølv kva som er med.",
	KindScale:  "Alle skalaene utan ende. Vel sjølv kva som er med.",
	KindDegree: "Alle sju trinna utan ende, i fleire toneartar.",
	KindRhythm: rhythmFreeAbout,
}

// CircleFreeAbout is what free practice on the circle is.
const CircleFreeAbout = "Alle naboane utan ende, i fleire toneartar."

// FreePractice is the endless exercise with every shape of kind k
// told apart by ear (every degree, the key moving); circle: every
// neighbour key, the home key moving.
func FreePractice(k Kind, circle bool) Lesson {
	if circle {
		return Lesson{Title: "Fri øving", Choices: all(6),
			Style: StyleUp, Keys: true}
	}
	if k == KindDegree {
		return Lesson{Title: "Fri øving", Choices: all(7),
			Style: StyleUp, Keys: true}
	}
	return Lesson{Title: "Fri øving", Choices: all(len(HeardOf(k))),
		Style: StyleUp}
}
