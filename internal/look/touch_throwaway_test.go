//go:build touch

package look

import "testing"

// Wrong on purpose, to see CI's touch step fail; never merged.
func TestTouchThrowaway(t *testing.T) {
	if Touch {
		t.Fatal("broken on purpose: Touch is true in this layout")
	}
}
