// chipicons paints the glyphs of the game's chips (star, flame, note,
// balls, cards) as PNGs, from the game's own sugar (dev.RenderSugarIcons),
// in a hidden window. Gehørsanalyse shows them.
// Run from the project folder: go run ./cmd/chipicons <folder> [px]
package main

import (
	"log"
	"os"
	"strconv"

	"gehoer/internal/dev"
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: chipicons <folder> [px]")
	}
	if look.DisplayAsleep() {
		log.Fatal(look.ErrDisplayAsleep)
	}
	px := 96
	if len(os.Args) > 2 {
		px, _ = strconv.Atoi(os.Args[2])
	}
	home, _ := os.MkdirTemp("", "sukker") // never the player's progress
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		log.Fatal(err)
	}
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(64, 64, "sukker")
	defer rl.CloseWindow()
	g := game.New(game.Platform{})
	err := dev.RenderSugarIcons(g, os.Args[1], int32(px))
	if err != nil {
		log.Fatal(err)
	}
	// the ways of drawing a metal button, side by side, to choose from
	dev.RenderFaceSheet(g, os.Args[1]+"/metall.png")
	// the candy painted and by the shader, side by side (Sak 205)
	material.RenderSugarCompare(os.Args[1] + "/sukker-skuggar.png")
}
