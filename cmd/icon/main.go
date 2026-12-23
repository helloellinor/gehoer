// icon paints the app's icon from the game's own clef and puffy material
// (dev.RenderIcon), as a 1024 px PNG, in a hidden window.
// Run from the project folder: go run ./cmd/icon build/icon-1024.png
//
// With -flat, it makes the web's home-screen icons from that PNG instead:
//
//	go run ./cmd/icon -flat build/icon-1024.png build/tinyweb-side
//
// A phone rounds the corners itself and fills see-through ones with
// black, so they are the square without the Mac's margin, on its own
// paper colour, as ikon-180.png, ikon-192.png and ikon-512.png.
package main

import (
	"log"
	"os"

	"gehoer/internal/dev"
	"gehoer/internal/game"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if len(os.Args) == 4 && os.Args[1] == "-flat" {
		if err := flat(os.Args[2], os.Args[3]); err != nil {
			os.Stderr.WriteString(
				"icon -flat: " + err.Error() + "\n")
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 2 {
		log.Fatal("usage: icon <file.png>, or " +
			"icon -flat <file.png> <folder>")
	}
	if look.DisplayAsleep() {
		log.Fatal(look.ErrDisplayAsleep)
	}
	home, _ := os.MkdirTemp("", "ikon") // never the player's progress
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(64, 64, "ikon")
	defer rl.CloseWindow()
	dev.RenderIcon(game.New(game.Platform{}), os.Args[1])
}
