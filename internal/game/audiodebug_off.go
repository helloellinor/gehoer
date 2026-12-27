//go:build !audiodebug

package game

// watchAudio is for the audio debug build alone (audiodebug.go).
func (g *Game) watchAudio() {}
