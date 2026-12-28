package main

import (
	"fmt"
	"path/filepath"

	"gehoer/internal/game"
	"gehoer/internal/kit"
)

// logoLooks are the looks of the name to choose between, by what
// PREVIEW_LOGO calls them. Each sets what it changes; the game itself
// draws the first.
var logoLooks = map[string]func(){
	"now": func() {},
	// the staff's lines run on behind the letters
	"borderless": func() { kit.NameBorder = 0 },
	// the same, but for the line through the eye of the «ø»
	"cleareye": func() { kit.NameBorder, kit.ClearEye = 0, true },
}

// shootLogo takes home alone, with the name in one of the looks.
func (c *camera) shootLogo(g *game.Game, l layout, out, name string) error {
	set, ok := logoLooks[name]
	if !ok {
		return fmt.Errorf("no look of the name called %q", name)
	}
	set()
	game.PreviewRecord(g)
	return c.shoot(g, filepath.Join(out, l.prefix+name+".png"))
}
