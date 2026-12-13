package game

import "sort"

// Rattar (dials): the measures of the layout that are being worked on,
// named, with a default and a range. The game reads them as it lays out;
// in the layout tool (Flytt) they become sliders, and proposals set them.
// When a value is settled it goes back into the code as the default.

type Dial struct {
	Name           string
	Value, Default float32
	Min, Max       float32
}

var dials = map[string]*Dial{}

// ratt gives the value of a dial, making it known the first time.
func dial(name string, def, lo, hi float32) float32 {
	r := dials[name]
	if r == nil {
		r = &Dial{Name: name, Value: def, Default: def, Min: lo, Max: hi}
		dials[name] = r
	}
	return r.Value
}

// dialNames are the dials known so far, in order.
func dialNames() []string {
	names := make([]string, 0, len(dials))
	for n := range dials {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func dialValues() map[string]float32 {
	out := map[string]float32{}
	for n, r := range dials {
		out[n] = r.Value
	}
	return out
}
