// Command measureaudio measures every recording the browser plays: its length,
// its onset and its peak, as JSON by path. The browser decodes a recording
// only when it is first played, and the game needs these before
// (internal/sound/clip_js.go). bake-assets.sh runs it from the top of the project.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetTraceLogLevel(rl.LogNone)
	out := map[string][3]float64{}
	// the piano from the folder given (the browser's, a recording for
	// every semitone: bake-assets.sh), named as the game asks for it
	piano := "assets/piano"
	if len(os.Args) > 1 {
		piano = os.Args[1]
	}
	for _, dir := range []string{piano, "assets/stemme"} {
		files, _ := filepath.Glob(dir + "/*.mp3")
		for _, f := range files {
			length, onset, peak := sound.Measure(f)
			name := f
			if dir == piano {
				name = "assets/piano/" + filepath.Base(f)
			}
			out[name] = [3]float64{length, onset, float64(peak)}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		os.Exit(1)
	}
}
