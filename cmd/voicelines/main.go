// voicelines prints every line the voice of Gehør can say, one per line:
// the file name, a tab, and the text. packaging/stemme.py reads it.
// A spelling chosen in the pronunciation tool (cmd/pronounce), kept in
// packaging/uttale.json, takes the place of the line's own.
// Run from the project folder: go run ./cmd/voicelines
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/game"
	"gehoer/internal/localization"
)

func main() {
	drill.BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	chosen := map[string]string{}
	if data, err := os.ReadFile("packaging/uttale.json"); err == nil {
		if err := json.Unmarshal(data, &chosen); err != nil {
			fmt.Fprintln(os.Stderr, "packaging/uttale.json:", err)
			os.Exit(1)
		}
	}
	for _, l := range game.VoiceLines() {
		slug, _, _ := strings.Cut(l, "\t")
		if t, ok := chosen[slug]; ok {
			l = slug + "\t" + t
		}
		fmt.Println(l)
	}
}
