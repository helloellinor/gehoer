//go:build !measure

package game

// measuring: the build times the parts of every frame and names the
// slow ones (measure_on.go; build-wasm.sh with TINYWEB_MEASURE=1).
const measuring = false

func part(name string) {}
func partsDone()       {}
