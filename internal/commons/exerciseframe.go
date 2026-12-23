package commons

import rl "github.com/gen2brain/raylib-go/raylib"

// ExerciseFrame is what an exercise with a page and a package of its own
// needs from the game around it: internal/ladder and internal/signature
// ask the same. An interface keeps the dependency one way: game knows the
// pages, and the pages know only this.
type ExerciseFrame interface {
	// BackPressed reports whether the way back is asked: esc, or the
	// back button.
	BackPressed() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
	// Counted makes an answer count towards the day, as every answer in
	// the app does.
	Counted(right bool)
	// StaffRoom is the room a staff stands in: area on a phone, and on
	// the Mac the staff's own room, the same on every screen.
	StaffRoom(area rl.Rectangle) rl.Rectangle
}
