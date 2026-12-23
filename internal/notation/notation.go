// Package notation draws written music: a staff, its clef, its notes and
// their signs.
//
// A staff is measured in staff spaces, the distance between two of its
// lines, and so is everything on it: how thick a line is, how wide a
// head is, where a stem is fixed. The music font (Leland) says all this
// itself, in staff spaces, and the package turns it into pixels
// (StaffSpacesToPixels).
//
// Two measures say where a thing stands. y is always the pixel position
// of the bottom staff line. A staff position counts steps of the scale
// up from that line, half a staff space each: 0 is the bottom line, 1
// the first space, 8 the top line. PosY goes from the one to the other.
//
// The Engraver does not draw at once. It puts lines and glyphs in a
// CommandBuffer, which a Renderer then draws in the order they came:
// ledger lines first, heads on top of them. A test gives a Renderer that
// only takes notes, and so sees the music without a window.
//
// It does not know which tone a note is, whether an answer is right, or
// where on the screen a staff stands. Its caller brings positions,
// accidentals and colours, and an open window: LoadMusicFont puts the
// font's signs on the graphics card.
package notation
