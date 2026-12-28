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
// A head with a stem, its flag and its beams are set by the font's anchors
// and kept on the screen's whole pixels (stem.go), on the staff and in
// rhythm alike.
//
// To write a staff with notes on it, begin with Engraver.BeginStaff,
// which empties the buffer, turns the camera on a phone, draws the empty
// staff and gives back where it stands. Then say where each Note
// stands: SetColumn stacks them as a chord, SetBeside stands two side by
// side to be compared. Engraver.Notes draws them, and End is called when
// all is done. A Band is the field of colour behind notes that are asked
// for.
//
// It does not know which tone is asked for, whether an answer is right,
// or when a note is to be shown. Its caller brings the room the staff
// has, positions, accidentals and colours, and an open window:
// LoadMusicFont puts the font's signs on the graphics card.
package notation
