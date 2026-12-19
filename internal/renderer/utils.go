package renderer

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Utility functions to convert between Raylib types and renderer types

// FromRaylibColor converts a Raylib color to renderer color
func FromRaylibColor(rlColor rl.Color) Color {
	return Color{R: rlColor.R, G: rlColor.G, B: rlColor.B, A: rlColor.A}
}

// Common Raylib colors converted to renderer colors
var (
	RayWhite = FromRaylibColor(rl.RayWhite)
	Gray     = FromRaylibColor(rl.Gray)
)
