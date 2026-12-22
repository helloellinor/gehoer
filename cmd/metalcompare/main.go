// metalcompare lays the metal worked out point by point beside the
// metal lit by the graphics card (material.RenderMetalCompare), and tells
// how far apart they are. Run: go run ./cmd/metalcompare <file.png>
package main

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"log"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: metalcompare <file.png>")
	}
	if look.DisplayAsleep() {
		log.Fatal(look.ErrDisplayAsleep)
	}
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(64, 64, "metallprov")
	defer rl.CloseWindow()
	worst, err := material.RenderMetalCompare(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("largest difference in one byte:", worst)
}
