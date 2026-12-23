package notation

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// RaylibRenderer implements the Renderer interface using Raylib
type RaylibRenderer struct{}

func NewRaylibRenderer() *RaylibRenderer {
	return &RaylibRenderer{}
}

func (r *RaylibRenderer) DrawLine(start, end rl.Vector2, thickness float32,
	color rl.Color) {
	rl.DrawLineEx(start, end, thickness, color)
}

func (r *RaylibRenderer) DrawGlyph(font rl.Font, glyph rune,
	position rl.Vector2, fontSize float32, color rl.Color) {
	rl.DrawTextEx(font, string(glyph), position, fontSize, 0, color)
}
