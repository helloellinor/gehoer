package renderer

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Vector2 represents a 2D point to avoid dependency on Raylib in interfaces
type Vector2 struct {
	X, Y float32
}

// Color represents a color to avoid dependency on Raylib in interfaces
type Color struct {
	R, G, B, A uint8
}

// DrawCommand represents a drawing operation
type DrawCommand interface {
	Execute(renderer Renderer)
}

// Renderer defines the interface for rendering operations
type Renderer interface {
	DrawLine(start, end Vector2, thickness float32, color Color)
	DrawGlyph(font rl.Font, glyph rune, position Vector2, fontSize float32, color Color)
}

// LineCommand represents a line drawing operation
type LineCommand struct {
	Start     Vector2
	End       Vector2
	Thickness float32
	Color     Color
}

func (cmd LineCommand) Execute(renderer Renderer) {
	renderer.DrawLine(cmd.Start, cmd.End, cmd.Thickness, cmd.Color)
}

// GlyphCommand represents a glyph drawing operation
type GlyphCommand struct {
	Font     rl.Font
	Glyph    rune
	Position Vector2
	FontSize float32
	Color    Color
}

func (cmd GlyphCommand) Execute(renderer Renderer) {
	renderer.DrawGlyph(cmd.Font, cmd.Glyph, cmd.Position, cmd.FontSize, cmd.Color)
}

// CommandBuffer accumulates drawing commands
type CommandBuffer struct {
	commands []DrawCommand
}

func NewCommandBuffer() *CommandBuffer {
	return &CommandBuffer{
		commands: make([]DrawCommand, 0),
	}
}

func (cb *CommandBuffer) AddCommand(cmd DrawCommand) {
	cb.commands = append(cb.commands, cmd)
}

func (cb *CommandBuffer) Clear() {
	cb.commands = cb.commands[:0]
}

func (cb *CommandBuffer) Execute(renderer Renderer) {
	for _, cmd := range cb.commands {
		cmd.Execute(renderer)
	}
}

// Helper functions to create commands
func NewLineCommand(start, end Vector2, thickness float32, color Color) LineCommand {
	return LineCommand{Start: start, End: end, Thickness: thickness, Color: color}
}

func NewGlyphCommand(font rl.Font, glyph rune, position Vector2, fontSize float32, color Color) GlyphCommand {
	return GlyphCommand{Font: font, Glyph: glyph, Position: position, FontSize: fontSize, Color: color}
}
