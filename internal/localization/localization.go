// Package localization is the game's four languages: nynorsk, which the
// code is written in, bokmål, English and French. Tr turns a text into one
// of them (lang.go): whole, as localization.txt has it (catalog.go), or
// else word by word; French whole or not at all (french.go). The names of
// intervals, notes and keys are here too, since they are put together by
// rules and each language has its own.
package localization

import (
	"strconv"
	"strings"
	"unicode"
)

// intervalNames are the intervals within an octave, by how many
// semitones they span: 0 is the prim, 12 the octave.
var intervalNames = [...]string{
	"prim", "vesle sekund", "stor sekund", "vesle ters", "stor ters",
	"rein kvart", "tritonus", "rein kvint", "vesle sekst", "stor sekst",
	"vesle septim", "stor septim", "rein oktav",
}

// IntervalName gives the Norwegian name of an interval, by how many
// semitones it spans. One wider than an octave is named by what is left
// when the octaves are taken away, and how many they were: 16 is "stor
// ters + oktav", 28 "stor ters + 2 oktav".
func IntervalName(semitones int) string {
	if semitones < 0 {
		return "ukjent intervall"
	}
	if semitones < len(intervalNames) {
		return intervalNames[semitones]
	}
	name := intervalNames[semitones%12] + " + "
	if octaves := semitones / 12; octaves > 1 {
		name += strconv.Itoa(octaves) + " "
	}
	return name + "oktav"
}

// ---- the names of notes, keys and intervals, in each language ----

// LetterNames are the Norwegian letters of the white keys, from c.
var LetterNames = [...]string{"c", "d", "e", "f", "g", "a", "h"}

// NoteNames gives the Norwegian names of a tone, by its step from c
// (diatonic) and its accidental, as gamut.Tone has it: ciss, ess, b and
// so on. In English: c#, eb, bb, and b for the Norwegian h. The usual
// name comes first.
//
// A double sign is said twice: cississ, essess, hessess. So has NAOB, the
// Norwegian Academy's dictionary (naob.no), an entry for each flat one,
// and SNL (snl.no/dobbeltkryss) the ending -ississ. For hessess both
// have bess too, as b is h with one flat. In English the sign is doubled.
// In French the note is do, ré, mi (frenchNoteNames).
func (l *Language) NoteNames(diatonic int, accidental string) []string {
	if l == French {
		return frenchNoteNames(diatonic, accidental)
	}
	if l == English {
		letter := "cdefgab"[diatonic%7 : diatonic%7+1]
		switch accidental {
		case "sharp":
			return []string{letter + "#"}
		case "flat":
			return []string{letter + "b"}
		case "doublesharp":
			return []string{letter + "##"}
		case "doubleflat":
			return []string{letter + "bb"}
		}
		return []string{letter}
	}
	letter := LetterNames[diatonic%7]
	switch accidental {
	case "sharp":
		return []string{letter + "iss"}
	case "doublesharp":
		return []string{letter + "ississ"}
	case "doubleflat":
		switch letter {
		case "h":
			return []string{"hessess", "bess"}
		case "e", "a":
			return []string{letter + "ssess"}
		}
		return []string{letter + "essess"}
	case "flat":
		switch letter {
		case "h":
			return []string{"b"}
		case "e":
			return []string{"ess", "es"}
		case "a":
			return []string{"ass", "as"}
		}
		return []string{letter + "ess"}
	}
	return []string{letter}
}

// AllNoteNames holds every spelling of every tone the bonus can ask
// for, mapped to the usual spelling of that tone, in the language l. It
// never asks for one with a double sign, and those have no recording.
func (l *Language) AllNoteNames() map[string]string {
	switch l {
	case English:
		return englishNoteNames
	case French:
		return frenchNamesMade
	}
	return norwegianNoteNames
}

var norwegianNoteNames, englishNoteNames, frenchNamesMade = Nynorsk.
	noteNamesMade(), English.noteNamesMade(), French.noteNamesMade()

func (l *Language) noteNamesMade() map[string]string {
	m := map[string]string{}
	for d := 0; d < 7; d++ {
		for _, acc := range []string{"", "sharp", "flat"} {
			names := l.NoteNames(d, acc)
			for _, n := range names {
				m[n] = names[0]
			}
		}
	}
	return m
}

// IsNamePrefix reports whether typed is the start of some note name.
func (l *Language) IsNamePrefix(typed string) bool {
	for n := range l.AllNoteNames() {
		if strings.HasPrefix(n, typed) {
			return true
		}
	}
	return false
}

// pitchNames is the usual name of each pitch class; PitchName picks
// the one of the language.
var pitchNames = [12]string{"c", "ciss", "d", "ess", "e", "f", "fiss",
	"g", "ass", "a", "b", "h"}
var englishPitchNames = [12]string{"c", "c#", "d", "eb", "e", "f", "f#",
	"g", "ab", "a", "bb", "b"}
var frenchPitchNames = [12]string{"do", "do#", "ré", "mib", "mi", "fa",
	"fa#", "sol", "lab", "la", "sib", "si"}

// PitchName is the usual name of pitch class pc (0 is c).
func (l *Language) PitchName(pc int) string {
	switch l {
	case English:
		return englishPitchNames[pc]
	case French:
		return frenchPitchNames[pc]
	}
	return pitchNames[pc]
}

// MinorName is the short name of the minor key on a tone of that name, as
// on the circle: small in Norwegian and English, «c», and «Do m» in French,
// where a small letter says nothing.
func (l *Language) MinorName(tone string) string {
	if l == French {
		return Capital(tone) + frenchMinor
	}
	return tone
}

// KeyName is the whole name of the key at a place on the circle of fifths:
// «Ess-dur», «c-moll», in English «Eb major», «C minor».
func (l *Language) KeyName(place int, minor bool) string {
	name, small := l.CircleNames()
	short, mode := name[place], "-dur"
	if minor {
		short, mode = small[place], "-moll"
	}
	if l == French {
		return frenchKeyName(short, minor)
	}
	if l == English {
		return Capital(short) + map[bool]string{false: " major",
			true: " minor"}[minor]
	}
	return short + mode
}

// Capital is s with its first letter a capital: a name as a label, and the
// start of a sentence.
func Capital(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// CircleNames are the keys round the circle of fifths from C: major,
// minor.
func (l *Language) CircleNames() (major, minor [12]string) {
	if l == French {
		minor = [12]string{"la", "mi", "si", "fa#", "do#", "sol#",
			"mib", "sib", "fa", "do", "sol", "ré"}
		for i, tone := range minor {
			minor[i] = l.MinorName(tone)
		}
		return [12]string{"Do", "Sol", "Ré", "La", "Mi", "Si", "Fa#",
			"Réb", "Lab", "Mib", "Sib", "Fa"}, minor
	}
	if l == English {
		return [12]string{"C", "G", "D", "A", "E", "B", "F#", "Db",
				"Ab", "Eb", "Bb", "F"},
			[12]string{"a", "e", "b", "f#", "c#", "g#", "eb", "bb",
				"f", "c", "g", "d"}
	}
	return [12]string{"C", "G", "D", "A", "E", "H", "Fiss", "Dess",
			"Ass", "Ess", "B", "F"},
		[12]string{"a", "e", "h", "fiss", "ciss", "giss", "ess", "b",
			"f", "c", "g", "d"}
}

// IntervalShort is the short name of interval i, for the edges of the
// statistics map: «v2», «r5». It counts as the map's rows do, with no
// prim: 0 is the minor second and 11 the octave. So IntervalShort(i) is
// the short of IntervalName(i+1).
func (l *Language) IntervalShort(i int) string {
	nn := [...]string{"v2", "s2", "v3", "s3", "r4", "tt",
		"r5", "v6", "s6", "v7", "s7", "r8"}
	bm := [...]string{"l2", "s2", "l3", "s3", "r4", "tt",
		"r5", "l6", "s6", "l7", "s7", "r8"}
	en := [...]string{"m2", "M2", "m3", "M3", "P4", "TT",
		"P5", "m6", "M6", "m7", "M7", "P8"}
	// mineure, Majeure, Juste, and the triton
	fr := [...]string{"2m", "2M", "3m", "3M", "4J", "TT",
		"5J", "6m", "6M", "7m", "7M", "8J"}
	switch l {
	case French:
		return fr[i]
	case English:
		return en[i]
	case Bokmal:
		return bm[i]
	}
	return nn[i]
}
