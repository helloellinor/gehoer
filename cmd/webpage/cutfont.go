package main

// A TrueType font cut to some letters. Every glyph keeps its number and
// its outline to the byte, so each letter is drawn as before; the glyphs
// of other letters are emptied, and what raylib never reads is left out:
// hinting, kerning, names.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
)

var be = binary.BigEndian

// ttf is a font's tables, by name.
type ttf map[string][]byte

// kept are the tables stb_truetype reads for raylib.
var kept = []string{"cmap", "glyf", "head", "hhea", "hmtx", "loca", "maxp"}

// readTTF finds the tables of a font; one with other outlines is refused.
func readTTF(b []byte) (ttf, error) {
	if len(b) < 12 || be.Uint32(b) != 0x00010000 {
		return nil, fmt.Errorf("not a TrueType font")
	}
	f := ttf{}
	for i := range int(be.Uint16(b[4:])) {
		e := b[12+16*i:]
		from, size := be.Uint32(e[8:]), be.Uint32(e[12:])
		f[string(e[:4])] = b[from : from+size]
	}
	for _, name := range kept {
		if f[name] == nil {
			return nil, fmt.Errorf("the font has no table %s", name)
		}
	}
	return f, nil
}

// glyphs is how many glyphs the font has.
func (f ttf) glyphs() int { return int(be.Uint16(f["maxp"][4:])) }

// glyph is the outline of one glyph, empty for one with none.
func (f ttf) glyph(i int) []byte {
	loca := f["loca"]
	if be.Uint16(f["head"][50:]) == 0 {
		return f["glyf"][2*int(be.Uint16(loca[2*i:])):][:2*int(
			be.Uint16(loca[2*i+2:])-be.Uint16(loca[2*i:]))]
	}
	return f["glyf"][be.Uint32(loca[4*i:]):be.Uint32(loca[4*i+4:])]
}

// number is the glyph of a letter, 0 when the font has none. It reads
// the kinds of table our fonts have: segments (4) and groups (12).
func (f ttf) number(r rune) int {
	cmap := f["cmap"]
	for i := range int(be.Uint16(cmap[2:])) {
		e := cmap[4+8*i:]
		platform, encoding := be.Uint16(e), be.Uint16(e[2:])
		if platform != 3 || encoding != 1 && encoding != 10 {
			continue
		}
		t := cmap[be.Uint32(e[4:]):]
		n := 0
		switch be.Uint16(t) {
		case 4:
			n = inSegments(t, r)
		case 12:
			n = inGroups(t, r)
		}
		if n != 0 {
			return n
		}
	}
	return 0
}

func inSegments(t []byte, r rune) int {
	twice := int(be.Uint16(t[6:])) // two bytes for each segment
	ends, starts := t[14:], t[16+twice:]
	deltas, ranges := starts[twice:], starts[2*twice:]
	for i := 0; i < twice && r <= 0xFFFF; i += 2 {
		if rune(be.Uint16(ends[i:])) < r {
			continue
		}
		start := rune(be.Uint16(starts[i:]))
		if r < start {
			return 0
		}
		at := int(be.Uint16(ranges[i:]))
		if at == 0 {
			return int(uint16(r) + be.Uint16(deltas[i:]))
		}
		n := be.Uint16(ranges[i+at+2*int(r-start):])
		if n == 0 {
			return 0
		}
		return int(n + be.Uint16(deltas[i:]))
	}
	return 0
}

func inGroups(t []byte, r rune) int {
	for i := range int(be.Uint32(t[12:])) {
		g := t[16+12*i:]
		first, last := rune(be.Uint32(g)), rune(be.Uint32(g[4:]))
		if r >= first && r <= last {
			return int(be.Uint32(g[8:])) + int(r-first)
		}
	}
	return 0
}

// parts are the glyphs a glyph is put together from: ø may be o and a
// stroke, each a glyph of its own.
func parts(glyph []byte) []int {
	if len(glyph) < 10 || int16(be.Uint16(glyph)) >= 0 {
		return nil
	}
	const (
		wideArgs, scale, more = 1, 8, 0x20
		twoScales, matrix     = 0x40, 0x80
	)
	var all []int
	for p := glyph[10:]; ; {
		flags := be.Uint16(p)
		all = append(all, int(be.Uint16(p[2:])))
		size := 6
		if flags&wideArgs != 0 {
			size += 2
		}
		switch {
		case flags&scale != 0:
			size += 2
		case flags&twoScales != 0:
			size += 4
		case flags&matrix != 0:
			size += 8
		}
		if flags&more == 0 {
			return all
		}
		p = p[size:]
	}
}

// drawn is every glyph that letters are drawn with, .notdef too.
func (f ttf) drawn(letters []rune) map[int]bool {
	all := map[int]bool{}
	var add func(i int)
	add = func(i int) {
		if !all[i] {
			all[i] = true
			for _, part := range parts(f.glyph(i)) {
				add(part)
			}
		}
	}
	add(0)
	for _, r := range letters {
		add(f.number(r))
	}
	return all
}

// cutFont gives the font with these letters alone.
func cutFont(b []byte, letters []rune) ([]byte, error) {
	f, err := readTTF(b)
	if err != nil {
		return nil, err
	}
	cut := ttf{"hhea": f["hhea"], "hmtx": f["hmtx"], "maxp": f["maxp"]}
	drawn := f.drawn(letters)
	var glyf, loca []byte
	for i := range f.glyphs() {
		loca = be.AppendUint32(loca, uint32(len(glyf)))
		if drawn[i] {
			glyf = append(glyf, f.glyph(i)...)
		}
	}
	cut["glyf"] = glyf
	cut["loca"] = be.AppendUint32(loca, uint32(len(glyf)))
	cut["head"] = bytes.Clone(f["head"])
	be.PutUint16(cut["head"][50:], 1) // loca in four bytes
	cut["cmap"] = f.cutCmap(letters)
	out := cut.bytes()
	return out, sameLetters(f, out, letters)
}

// cutCmap is a table of groups, one for each letter.
func (f ttf) cutCmap(letters []rune) []byte {
	numbers := map[rune]int{}
	for _, r := range letters {
		if n := f.number(r); n != 0 {
			numbers[r] = n
		}
	}
	var t []byte
	for _, v := range []uint16{0, 1, 3, 10, 0, 12, 12, 0} {
		t = be.AppendUint16(t, v)
	}
	t = be.AppendUint32(t, uint32(16+12*len(numbers)))
	t = be.AppendUint32(t, 0)
	t = be.AppendUint32(t, uint32(len(numbers)))
	for _, r := range slices.Sorted(maps.Keys(numbers)) {
		t = be.AppendUint32(t, uint32(r))
		t = be.AppendUint32(t, uint32(r))
		t = be.AppendUint32(t, uint32(numbers[r]))
	}
	return t
}

// bytes puts the tables together as a font file. The sums are left at 0:
// raylib reads none.
func (f ttf) bytes() []byte {
	names := slices.Sorted(maps.Keys(f))
	out := be.AppendUint32(nil, 0x00010000)
	out = be.AppendUint16(out, uint16(len(names)))
	out = append(out, make([]byte, 6)...)
	at := len(out) + 16*len(names)
	var body []byte
	for _, name := range names {
		out = append(out, name...)
		out = be.AppendUint32(out, 0)
		out = be.AppendUint32(out, uint32(at+len(body)))
		out = be.AppendUint32(out, uint32(len(f[name])))
		body = append(body, f[name]...)
		for len(body)%4 != 0 {
			body = append(body, 0)
		}
	}
	return append(out, body...)
}

// sameLetters reads the cut font anew, and fails when a letter is not
// there just as it was in the whole one.
func sameLetters(whole ttf, cut []byte, letters []rune) error {
	c, err := readTTF(cut)
	if err != nil {
		return err
	}
	for _, r := range letters {
		if c.number(r) != whole.number(r) {
			return fmt.Errorf("the letter %q is missing", r)
		}
	}
	for i := range whole.drawn(letters) {
		if !bytes.Equal(c.glyph(i), whole.glyph(i)) {
			return fmt.Errorf("glyph %d is not as it was", i)
		}
	}
	return nil
}
