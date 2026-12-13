//go:build !maal

package game

// measuring: the build times the parts of every frame and names the
// slow ones (maal_paa.go; package-tinyweb.sh with TINYWEB_MAAL=1).
const measuring = false

func part(name string) {}
func partsDone()       {}
