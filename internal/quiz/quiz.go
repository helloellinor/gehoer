// Package quiz holds the kinds of question the game asks on its question
// screen: an interval, a chord, a scale, a degree of a key, and a key on
// the circle of fifths. It draws nothing, and what is to sound it asks the
// game for (Host).
//
// The game used to ask «is this a degree?» wherever degrees differ. Here
// each kind says for itself what is so for it: what never changes in its
// Traits, and what hangs on the question in its methods. The game finds
// the kind once, as a question's lesson, card or run begins (Set.For).
//
// Whole and half steps, key signatures and rhythm have screens of their
// own and are not kinds here.
package quiz

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Kind is one kind of question on the shared question screen.
//
// An interface is a list of what a thing can do. Whatever has these
// methods is a Kind, and the game need not know which one it holds.
type Kind interface {
	// Traits is what is fixed for the kind.
	Traits() Traits
	// Spell makes the question of a choice: its root, counted in letters,
	// or one drawn when root is -1, and its tones.
	Spell(h Host, r Round, choice, root int) Question
	// Tones are the tones of a choice, had it been the one asked: on the
	// question's root and in its inversion. Of the question itself, only
	// the root need be there.
	Tones(r Round, q *Question, choice int) []gamut.Tone
	// Label is what answer button i says, and the key it is pressed
	// with, "" for none. Before the first question q is empty.
	Label(h Host, r Round, q *Question, i int) (text, key string)
	// Answer is the choice a key stands for, or -1 for one the lesson
	// has not. known tells whether the key means anything to the kind.
	Answer(r Round, q *Question, in Input) (choice int, known bool)
	// Ask sounds the question, from at or as soon after as it can.
	Ask(h Host, r Round, q *Question, at float64)
	// Length is the seconds from the first tone of a question to the
	// last, when it has so many tones.
	Length(r Round, tones int) float64
	// Compare sounds the difference after a wrong answer, from at, and
	// has it named. end is when the whole has rung out.
	Compare(h Host, r Round, q *Question, chosen int,
		at float64) (parts []Part, end float64)
	// Right sounds what was heard after a right answer, from at, and has
	// it named: a shape only when named, the others always.
	Right(h Host, r Round, q *Question, named bool, at float64)
	// Again sounds an answered question once more, and has it named.
	Again(h Host, r Round, q *Question)
	// Hidden is the tone to be named in the bonus round, and asked
	// whether a right answer to the question leads to one.
	Hidden(r Round, q *Question) (t gamut.Tone, asked bool)
}

// Host is what a kind may ask of the game round it.
type Host interface {
	// Name is a tone's name in the language shown: fiss, or f#.
	Name(t gamut.Tone) string
	// MinorName is the name on the circle of the minor key whose tonic
	// has that name: fiss, or Fa# m.
	MinorName(tonic string) string
	// Roots are the roots a shape may be drawn on now, n white keys from
	// first, for a kind that has span of them when nothing hinders.
	Roots(sh drill.Shape, span int) (first, n int)
	// HighKey is the highest tone on the piano as it is shown.
	HighKey() int

	// Now is the clock the tones are timed by, in seconds.
	Now() float64
	// Load makes a tone ready to sound at once.
	Load(midi int)
	// Sound lets a tone sound at its time.
	Sound(s Strike)

	// SayName says a shape's name as it sounds, and flashes it.
	SayName(n Naming)
	// SayNext says the name of a right answer once what is being said
	// has been, and flashes it.
	SayNext(name string)
	// SayLength is how long a shape's name takes to say whole, or 0 when
	// it is said a word to a tone, or not at all.
	SayLength(name string) float64
	// SayTone says a tone's name at its time, and flashes it.
	SayTone(t gamut.Tone, at float64, right bool)
	// Agree asks the player, at the end of a comparison, whether the
	// difference was heard.
	Agree(at float64)
}

// Traits is what is fixed for a kind of question: the same for every
// question of it, whatever is asked.
type Traits struct {
	// ToneGap is the seconds from one tone to the next, when they are
	// played one by one.
	ToneGap float64
	// NoteGap is how far apart the notes stand on the staff, from the
	// left edge of one to that of the next.
	NoteGap float32

	// WordTone: the name is said a word to a tone, «stor» on the first
	// and «ters» on the second, when the tones come one by one.
	WordTone bool
	// NoteNames: the answers are named by notes, and a name keeps the
	// letter it has: «d» is D minor, and «D» D major.
	NoteNames bool
	// Sizes: a number names two answers, a small and a large, and V
	// before it asks for the small.
	Sizes bool
	// PianoAnswers: a key of the piano is an answer, and shows whether it
	// was right.
	PianoAnswers bool
	// TonesFirst: when no bonus round follows a right answer, the tones
	// sound to their end before the next question.
	TonesFirst bool
	// KeyNames: the piano's keys show their names while the bonus round
	// asks for one.
	KeyNames bool
	// LowBass: a piano with room for it has an octave under middle c,
	// for the bass of the cadence.
	LowBass bool
	// WayHome: after the answer the tone goes step by step to the
	// tonic, and the staff shows the way.
	WayHome bool

	// Silent: the notes are read. They stand on the staff at once, and
	// nothing sounds before the answer.
	Silent bool
	// Signature: the key's signature stands on the staff.
	Signature bool
	// SignatureRead: the signature is itself the question. It is read,
	// and nothing sounds before the answer.
	SignatureRead bool

	// Board is how the answers lie.
	Board Board
}

// Asked is what a lesson, a card or a run asks for, and Set.For finds the
// kind for. The fields have names, so a call says which it sets, and what
// it leaves out is false.
type Asked struct {
	Kind drill.Kind
	// Circle: a degree is asked on the circle of fifths.
	Circle bool
	// SignatureRead: on the circle, a key's signature is read in place of
	// its cadence heard.
	SignatureRead bool
	// Silent: an interval, a chord or a scale is read from its notes.
	Silent bool
}

// Board is how the answers lie on the screen.
type Board int

const (
	Rows   Board = iota // buttons in rows
	Circle              // discs on the circle of fifths
)

// PairGap is the NoteGap where two notes stand on the staff: an interval,
// and the tone ladder's pair, which is drawn like one.
const PairGap = 130

// shapes are the traits of the kinds that are a shape on a root, by
// drill.Kind.
var shapes = [...]Traits{
	drill.KindInterval: {ToneGap: 0.55, NoteGap: PairGap,
		WordTone: true, Sizes: true, TonesFirst: true,
		KeyNames: true},
	drill.KindChord: {ToneGap: 0.36, NoteGap: 92,
		KeyNames: true},
	drill.KindScale: {ToneGap: 0.3, NoteGap: 64,
		KeyNames: true},
}

// shape is an interval, a chord or a scale: tones on a root.
type shape struct {
	kind   drill.Kind
	silent bool // read, not heard
}

func (s *shape) Traits() Traits {
	t := shapes[s.kind]
	t.Silent = s.silent
	return t
}

// degree is tonetrinn: a cadence sets the key, then one tone of it
// sounds alone.
type degree struct{}

func (*degree) Traits() Traits {
	return Traits{ToneGap: 0.55, NoteGap: PairGap,
		NoteNames: true, PianoAnswers: true, LowBass: true,
		WayHome: true}
}

// circle is kvintsirkelen: a cadence sets the home key, then one in a
// neighbour key sounds; or that key's signature is read. The keys are
// those on the home key's degrees, so it has all that degree has, but for
// what it says otherwise itself.
type circle struct {
	degree
	signatureRead bool
}

func (c *circle) Traits() Traits {
	return Traits{ToneGap: 0.55, NoteGap: PairGap,
		NoteNames: true, PianoAnswers: true, LowBass: true,
		Signature: true, SignatureRead: c.signatureRead, Board: Circle}
}

// Set has room for one kind of each sort. The game owns one, and For
// hands out a kind that lies in it, so choosing a kind makes nothing new
// for the garbage collector. The zero Set is ready to use.
type Set struct {
	shape  shape
	degree degree
	circle circle
}

// For is the kind for what is asked. What does not go with a.Kind, as
// Silent with a degree, is passed over.
//
// The kind is good until For is called again. a.Kind must be one of the
// four asked on the question screen. Rhythm is not: asking for it is a
// fault in the code that calls, and stops the program with a word on why.
func (s *Set) For(a Asked) Kind {
	switch {
	case a.Kind == drill.KindRhythm:
		panic("quiz: rhythm is no kind here, it has its own screen")
	case a.Kind == drill.KindDegree && a.Circle:
		s.circle.signatureRead = a.SignatureRead
		return &s.circle
	case a.Kind == drill.KindDegree:
		return &s.degree
	}
	s.shape = shape{kind: a.Kind, silent: a.Silent}
	return &s.shape
}
