//go:build !android

package main

import "gehoer/game"

func prepare() (width, height int32) {
	useBundleResources()
	return int32(game.ScreenWidth), int32(game.ScreenHeight)
}
