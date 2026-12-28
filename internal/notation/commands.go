package notation

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// DrawCommand represents a drawing operation
type DrawCommand interface {
	Execute(renderer Renderer)
}

// Renderer defines the interface for rendering operations
type Renderer interface {
	DrawLine(start, end rl.Vector2, thickness float32, color rl.Color)
	DrawGlyph(font rl.Font, glyph rune, position rl.Vector2,
		fontSize float32, color rl.Color)
}

// LineCommand represents a line drawing operation
type LineCommand struct {
	Start     rl.Vector2
	End       rl.Vector2
	Thickness float32
	Color     rl.Color
}

func (cmd LineCommand) Execute(renderer Renderer) {
	renderer.DrawLine(cmd.Start, cmd.End, cmd.Thickness, cmd.Color)
}

// GlyphCommand represents a glyph drawing operation
type GlyphCommand struct {
	Font     rl.Font
	Glyph    rune
	Position rl.Vector2
	FontSize float32
	Color    rl.Color
}

func (cmd GlyphCommand) Execute(renderer Renderer) {
	renderer.DrawGlyph(cmd.Font, cmd.Glyph, cmd.Position,
		cmd.FontSize, cmd.Color)
}

// CommandBuffer accumulates drawing commands
type CommandBuffer struct {
	commands []DrawCommand
	// pixels lie under the staff drawn (BeginStaff)
	pixels Pixels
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
func NewLineCommand(start, end rl.Vector2, thickness float32,
	color rl.Color) LineCommand {
	return LineCommand{Start: start, End: end, Thickness: thickness,
		Color: color}
}

func NewGlyphCommand(font rl.Font, glyph rune, position rl.Vector2,
	fontSize float32, color rl.Color) GlyphCommand {
	return GlyphCommand{Font: font, Glyph: glyph, Position: position,
		FontSize: fontSize, Color: color}
}
