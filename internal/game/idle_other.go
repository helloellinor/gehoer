//go:build !darwin && !tinyweb

package game

// canIdle: only the Mac's window rests (idle_darwin.go); a phone draws
// at the screen's own pace.
const canIdle = false

func wake() {}
