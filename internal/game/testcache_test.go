package game

import (
	"os"
	"testing"
)

// TestCacheKnowsCI checks nothing itself: it lets go test see that the
// result hangs on CI, so a run without CI is never answered with the
// kept result of a run with it.
//
// go test keeps a package's result and gives it again while nothing the
// tests looked at has changed, the variables they read included. But it
// notes only what is read once m.Run has begun. TestMain reads CI
// before that, to skip the checks that need a window, so go test did not
// know, and gave a run without those checks for one with them.
func TestCacheKnowsCI(t *testing.T) {
	t.Logf("CI is %q", os.Getenv("CI"))
}
