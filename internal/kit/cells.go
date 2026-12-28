package kit

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A number that counts stands in cells: each digit in the middle of one as
// wide as the widest digit. In the dot font a 1 is far narrower than a 0,
// and a number set as text shifts with every step.

// cells are how wide a cell is in each font, at the font's own size, by
// the font's texture.
var cells = map[uint32]float32{}

// CellWidth is how wide one digit's cell is in font f, on a line high units
// high on the canvas.
func CellWidth(f rl.Font, high float32) float32 {
	own, ok := cells[f.Texture.ID]
	if !ok {
		const digits = "0123456789"
		for i := range digits {
			own = max(own, Measure(f, digits[i:i+1],
				float32(f.BaseSize)))
		}
		cells[f.Texture.ID] = own
	}
	return own * high / float32(max(1, f.BaseSize))
}

// WriteCells writes the number s in cells that end at right, its line high
// units high. A digit more comes in front, and moves none of the others.
func WriteCells(f rl.Font, s string, right, y, high float32, c rl.Color) {
	cell := CellWidth(f, high)
	x := right - float32(len(s))*cell
	for i := range s { // digits: a byte each
		digit := s[i : i+1]
		Write(f, digit, x+(cell-Measure(f, digit, high))/2, y, high, c)
		x += cell
	}
}

// Cells is how many digits n has.
func Cells(n int) int { return len(strconv.Itoa(max(0, n))) }
