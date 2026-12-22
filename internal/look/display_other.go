//go:build !darwin

package look

// DisplayAsleep is only known on the Mac (display_darwin.go).
func DisplayAsleep() bool { return false }
