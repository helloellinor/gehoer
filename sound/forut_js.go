//go:build js

package sound

// UnpackAhead does nothing here: the page unpacks the recordings itself
// (clip_js.go).
func UnpackAhead(paths []string, withSound bool) {}
