//go:build js

// The older browser build (Go's own WebAssembly, cmd/gehoer/main_web.go).
// The browser has no disk to read from, so the files the game needs are
// built into the program. The voice is not: the page fetches it once the
// game is running (web/index.js), as it is most of the download. Nor is
// the piano: the page fetches and decodes it itself (web/ljod.js).
package gehoer

import "embed"

// Files are the game's files, by their paths in the repository.
//
//go:embed assets/fonts/hus
//go:embed assets/baked
//go:embed assets/fonts/Leland/Leland.otf assets/fonts/Leland/leland_metadata.json
//go:embed external/smufl/metadata/glyphnames.json external/smufl/metadata/ranges.json external/smufl/metadata/classes.json
var Files embed.FS
