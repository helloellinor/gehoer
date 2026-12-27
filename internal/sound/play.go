package sound

import rl "github.com/gen2brain/raylib-go/raylib"

// play starts a sound from its beginning. Every sound in the game starts
// here, so the audio debug build can time them all.
func play(s rl.Sound) {
	endFade(s)
	rl.PlaySound(s)
	soundPlayed()
}
