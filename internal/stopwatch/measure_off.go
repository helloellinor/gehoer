//go:build !measure

package stopwatch

// Only a measuring build times the parts of every frame and names the
// slow ones (measure_on.go; build-wasm.sh with TINYWEB_MEASURE=1).
// Here the two calls do nothing.
func Part(name string) {}
func PartsDone()       {}
