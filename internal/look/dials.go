package look

import "sort"

// Rattar (dials): the measures of the layout that are being worked on,
// named, with a default and a range. The game reads them as it lays out;
// in the layout tool (Flytt) they become sliders, and proposals set them.
// When a value is settled it goes back into the code as the default.

// Dial is one measure being worked on.
type Dial struct {
	Name           string
	Value, Default float32
	Min, Max       float32
}

// Dials are the dials known so far, by name.
var Dials = map[string]*Dial{}

// ReadDial gives the value of a dial, making it known the first time.
func ReadDial(name string, def, lo, hi float32) float32 {
	r := Dials[name]
	if r == nil {
		r = &Dial{Name: name, Value: def, Default: def}
		r.Min, r.Max = lo, hi
		Dials[name] = r
	}
	return r.Value
}

// DialNames are the dials known so far, in order.
func DialNames() []string {
	names := make([]string, 0, len(Dials))
	for n := range Dials {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// DialValues are the dials' values now, by name.
func DialValues() map[string]float32 {
	out := map[string]float32{}
	for n, r := range Dials {
		out[n] = r.Value
	}
	return out
}
