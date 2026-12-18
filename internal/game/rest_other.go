//go:build !darwin && !js && !tinyweb

package game

// canRest: only the Mac's window rests (rest_darwin.go); a phone draws
// at the screen's own pace.
const canRest = false

func wake() {}
