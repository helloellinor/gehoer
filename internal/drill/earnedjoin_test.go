package drill

import (
	"maps"
	"math/rand/v2"
	"testing"
)

type parts = map[string]EarnedPart

// The same points by two names, as they came about when browsers with an
// old page and with a new one met an old server and a new one.
func TestJoinCountsOnce(t *testing.T) {
	for _, c := range []struct {
		what string
		a, b parts
		want int
	}{
		{"a page took what the old server let through for its past",
			parts{"before-1": {149, 0}, OldProgram: {151, 0}},
			parts{"before-1": {300, 0}}, 300},
		{"an old page sent it once more",
			parts{"before-1": {95, 0}, OldProgram: {127, 0},
				"web-1": {11, 0}},
			parts{"before-1": {95, 0}, "page-1": {170, 2}}, 276},
		{"a page took what the server named after it for its past",
			parts{"before-1": {45, 0}, "page-1": {92, 1},
				"web-1": {101, 0}},
			parts{"before-1": {137, 1}, "web-1": {101, 0}}, 238},
		{"and it had no past until then",
			parts{"page-1": {107, 0}, "web-1": {63, 1}},
			parts{"before-1": {107, 0}, "web-1": {63, 1}}, 170},
		{"two pasts are two, and what is said is as it is said",
			parts{"before-1": {64, 1}, "page-1": {35, 0}, "mac": {9, 0}},
			parts{"before-2": {103, 0}, "phone": {14, 0}}, 225},
		{"a phone whose first points have no answer",
			parts{"before": {16, 0}},
			parts{"before-1": {159, 1}, "page-1": {58, 0}}, 233},
	} {
		a, b := Earned{Parts: c.a}, Earned{Parts: c.b}
		if got := a.Join(b); got.Sum().XP != c.want {
			t.Errorf("%s: %d points, want %d: %v", c.what, got.Sum().XP,
				c.want, got.Parts)
		}
	}
}

// Whatever two states tell of, together they are the same in either
// order, no less than one of them, no more than both, and have all of
// each. Else a merge would be thrown away, and the one laid beside.
func TestJoinHasBoth(t *testing.T) {
	names := []string{"before-1", "before-2", "before", "page-1", "page-2",
		OldProgram, "web-1", "web-2"}
	r := rand.New(rand.NewPCG(1, 2))
	some := func() Earned {
		e := Earned{Parts: parts{}}
		for _, name := range names {
			if r.IntN(2) == 0 {
				e.Parts[name] = EarnedPart{XP: 1 + r.IntN(5),
					Stars: r.IntN(3)}
			}
		}
		return e
	}
	for range 50_000 {
		a, b := some(), some()
		both, x, y := a.Join(b), a.Sum(), b.Sum()
		sum := both.Sum()
		switch {
		case !maps.Equal(both.Parts, b.Join(a).Parts):
			t.Fatalf("%v and %v: %v, or %v", a.Parts, b.Parts,
				both.Parts, b.Join(a).Parts)
		case !both.HasAll(a) || !both.HasAll(b) || !a.HasAll(a):
			t.Fatalf("%v and %v: %v lacks some", a.Parts, b.Parts,
				both.Parts)
		case sum.XP < max(x.XP, y.XP) || sum.XP > x.XP+y.XP ||
			sum.Stars < max(x.Stars, y.Stars) ||
			sum.Stars > x.Stars+y.Stars:
			t.Fatalf("%v and %v: %v", a.Parts, b.Parts, sum)
		}
	}
}
