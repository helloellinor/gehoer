//go:build android

// Package gehoer holds the files built into the program where it has no
// folder of its own to read them from: on Android everything the game
// needs. The program itself is cmd/gehoer; it lies here, at the top,
// because Go builds in only what lies beside or below the file that
// asks for it.
package gehoer

import "embed"

// Files are the game's files, by their paths in the repository. Of
// SMuFL's metadata the game reads only the glyphs' names.
//
//go:embed assets external/smufl/metadata/glyphnames.json
var Files embed.FS
