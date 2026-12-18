package look

import rl "github.com/gen2brain/raylib-go/raylib"

// Seconds is the time since the window opened, the clock every animation
// reads. cmd/preview stops it, so the same screen gives the same picture.
var Seconds = func() float64 { return rl.GetTime() }

// FrameSeconds is how long the last frame took.
var FrameSeconds = func() float32 { return rl.GetFrameTime() }
