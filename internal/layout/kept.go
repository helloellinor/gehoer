package layout

// Kept is something worked out from in, and kept for as long as in is the
// same. In must be comparable: a struct of numbers and small arrays, with no
// slices, so == looks at every part of it. A layout is asked for many times
// a frame and seldom changes, so it is worked out seldom.
type Kept[In comparable, Out any] struct {
	in  In
	out Out
}

// From is what work makes of in. It is lent: look, and change nothing in
// it. The first in must differ from the zero In, as one with a canvas does.
func (k *Kept[In, Out]) From(in In, work func(In) Out) *Out {
	if in != k.in {
		k.in, k.out = in, work(in)
	}
	return &k.out
}
