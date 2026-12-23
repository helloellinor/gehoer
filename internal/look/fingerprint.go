package look

import rl "github.com/gen2brain/raylib-go/raylib"

// Fingerprint is a fingerprint (FNV-1a) of what a picture shows, built
// without making garbage. Begin with NewFingerprint, and add to it what the
// picture hangs on.
type Fingerprint uint64

// NewFingerprint is the fingerprint of nothing yet, where FNV-1a begins.
func NewFingerprint() Fingerprint { return 14695981039346656037 }

// Byte adds one byte.
func (a *Fingerprint) Byte(b byte) {
	*a = (*a ^ Fingerprint(b)) * 1099511628211
}

// Nums adds numbers.
func (a *Fingerprint) Nums(ns ...int64) {
	for _, n := range ns {
		for i := 0; i < 64; i += 8 {
			a.Byte(byte(n >> i))
		}
	}
}

// Text adds a text.
func (a *Fingerprint) Text(s string) {
	a.Nums(int64(len(s))) // so "ab"+"c" and "a"+"bc" differ
	for i := 0; i < len(s); i++ {
		a.Byte(s[i])
	}
}

// Col adds a colour.
func (a *Fingerprint) Col(c rl.Color) {
	a.Byte(c.R)
	a.Byte(c.G)
	a.Byte(c.B)
	a.Byte(c.A)
}
