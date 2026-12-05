package game

import "gehoer/localization"

// kind is the type of thing the ear has to recognise.
type kind int

const (
	kindInterval kind = iota
	kindChord
	kindScale
)

var kindQuestions = [...]string{
	"Kva intervall høyrer du?",
	"Kva akkord høyrer du?",
	"Kva skala høyrer du?",
}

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

// Indices into shapes[kindChord].
const (
	dur = iota
	moll
	dim
	aug
	sus4
	sus2
	dom7
	maj7
	moll7
	halvdim
	dim7
)

// Indices into shapes[kindScale].
const (
	skDur = iota
	skMoll
	skHarmonisk
	skMelodisk
	skDorisk
	skFrygisk
	skLydisk
	skMiksolydisk
	skLokrisk
	skDurPenta
	skMollPenta
)

var shapes [3][]shape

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
	Questions int // 0 = endless (free practice)
}

// Program is a sequence of lessons that grows harder step by step.
type Program struct {
	ID      string // key in the progress file, never change it
	Title   string
	About   string
	Kind    kind
	Lessons []Lesson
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
	return []Program{
		{
			ID:    "intervall",
			Title: "Intervall",
			About: "Frå kvint og oktav til alle tolv intervalla, oppover, nedover og i samklang.",
			Kind:  kindInterval,
			Lessons: []Lesson{
				{"Rein kvint og rein oktav", []int{r5, r8}, styleUp, 10},
				{"Store ters og rein kvint", []int{s3, r5}, styleUp, 10},
				{"Rein kvart og rein kvint", []int{r4, r5}, styleUp, 10},
				{"Kvart, kvint og oktav", []int{r4, r5, r8}, styleUp, 12},
				{"Ters, kvart, kvint og oktav", []int{s3, r4, r5, r8}, styleUp, 12},
				{"Vesle og store ters", []int{v3, s3}, styleUp, 10},
				{"Vesle og store sekund", []int{v2, s2}, styleUp, 10},
				{"Sekundar og tersar", []int{v2, s2, v3, s3}, styleUp, 12},
				{"Tritonus mellom kvart og kvint", []int{r4, tt, r5}, styleUp, 12},
				{"Vesle og store sekst", []int{v6, s6}, styleUp, 10},
				{"Vesle og store septim", []int{v7, s7}, styleUp, 10},
				{"Sekstar og septimar", []int{v6, s6, v7, s7}, styleUp, 12},
				{"Alle intervall oppover", all(12), styleUp, 20},
				{"Alle intervall nedover", all(12), styleDown, 20},
				{"Alle intervall i samklang", all(12), styleTogether, 20},
			},
		},
		{
			ID:    "akkordar",
			Title: "Akkordar",
			About: "Treklangar først, så sus-akkordar og firklangar. Brotne akkordar før samklang.",
			Kind:  kindChord,
			Lessons: []Lesson{
				{"Dur og moll, broten akkord", []int{dur, moll}, styleUp, 10},
				{"Dur og moll, samklang", []int{dur, moll}, styleTogether, 10},
				{"Dur, moll og forminska", []int{dur, moll, dim}, styleTogether, 12},
				{"Dur, moll og forstørra", []int{dur, moll, aug}, styleTogether, 12},
				{"Dei fire treklangane", []int{dur, moll, dim, aug}, styleTogether, 12},
				{"Sus4 og sus2 mot dur", []int{dur, sus4, sus2}, styleTogether, 12},
				{"Treklangar og sus-akkordar", []int{dur, moll, dim, aug, sus4, sus2}, styleTogether, 15},
				{"Dur og dominantseptim", []int{dur, dom7}, styleTogether, 10},
				{"Dominantseptim og maj7", []int{dom7, maj7}, styleTogether, 10},
				{"Moll7, dominantseptim og maj7", []int{moll7, dom7, maj7}, styleTogether, 12},
				{"Halvforminska og forminska septim", []int{halvdim, dim7}, styleTogether, 10},
				{"Dei fem firklangane", []int{dom7, maj7, moll7, halvdim, dim7}, styleTogether, 15},
				{"Alle akkordar", all(11), styleTogether, 20},
			},
		},
		{
			ID:    "skalaer",
			Title: "Skalaer",
			About: "Dur og dei tre mollskalaene, pentatone skalaer og kyrkjetoneartane.",
			Kind:  kindScale,
			Lessons: []Lesson{
				{"Dur og naturleg moll", []int{skDur, skMoll}, styleUp, 10},
				{"Naturleg og harmonisk moll", []int{skMoll, skHarmonisk}, styleUp, 10},
				{"Dei tre mollskalaene", []int{skMoll, skHarmonisk, skMelodisk}, styleUp, 12},
				{"Dur og dei tre mollskalaene", []int{skDur, skMoll, skHarmonisk, skMelodisk}, styleUp, 12},
				{"Durpentaton og mollpentaton", []int{skDurPenta, skMollPenta}, styleUp, 10},
				{"Dur, lydisk og miksolydisk", []int{skDur, skLydisk, skMiksolydisk}, styleUp, 12},
				{"Naturleg moll, dorisk og frygisk", []int{skMoll, skDorisk, skFrygisk}, styleUp, 12},
				{"Dei sju kyrkjetoneartane", []int{skDur, skDorisk, skFrygisk, skLydisk, skMiksolydisk, skMoll, skLokrisk}, styleUp, 15},
				{"Alle skalaer oppover", all(11), styleUp, 20},
				{"Alle skalaer nedover", all(11), styleDown, 20},
			},
		},
	}
}

// freePractice is the endless exercise with every interval.
func freePractice() Lesson {
	return Lesson{"Fri øving", all(12), styleUp, 0}
}
