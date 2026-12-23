package effects

import (
	"strings"
	"testing"

	"gehoer/internal/kit"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The letters of a text, put together, are the text, and each knows where
// it ends: also where a letter is more than one byte.
func TestLettersOf(t *testing.T) {
	texts := []string{"", "+50", "Rått!", "Høyr skilnaden"}
	for _, text := range texts {
		var whole strings.Builder
		for _, l := range lettersOf(rl.Font{}, text) {
			whole.WriteString(l.text)
			if text[:l.end] != whole.String() {
				t.Errorf("%q: %q ends at %d, want %d",
					text, l.text, l.end, whole.Len())
			}
		}
		if whole.String() != text {
			t.Errorf("%q came out as %q", text, whole.String())
		}
	}
}

// A new flash takes the flash spot, and leaves the points that rise and
// the flashes that stand elsewhere.
func TestFlashTakesTheSpot(t *testing.T) {
	var s Stage
	k := new(kit.Kit)
	s.Rise("+50", rl.Vector2{}, 1, 0, k)
	s.Flash(Popup{Text: "one", At: 1, Slot: true}, rl.Vector2{}, k)
	s.Flash(Popup{Text: "elsewhere", At: 1}, rl.Vector2{}, k)
	centre := rl.NewVector2(3, 4)
	s.Flash(Popup{Text: "two", At: 2, Slot: true}, centre, k)
	var got []string
	for _, p := range s.Popups {
		got = append(got, p.Text)
	}
	if want := "+50 elsewhere two"; strings.Join(got, " ") != want {
		t.Errorf("shown %q, want %q", got, want)
	}
	if s.FlashCentre != centre {
		t.Errorf("the centre is %v, want %v", s.FlashCentre, centre)
	}
}

// A frame with nothing new in it allocates nothing.
func TestTickAllocatesNothing(t *testing.T) {
	var s Stage
	k := new(kit.Kit)
	s.Burst(rl.Vector2{}, 40, rainbow[:], 1, nil)
	s.Fly(rl.Vector2{}, rl.Vector2{}, 1)
	s.Rise("+50", rl.Vector2{}, 1, 4, k)
	s.Flash(Popup{Text: "Rått!", At: 1, Level: 4}, rl.Vector2{}, k)
	n := testing.AllocsPerRun(100, func() {
		s.Tick(1.1)
		s.Offset(1.1)
		s.Written()
		for i := range s.Popups {
			MoodInk(4, 1.1, i)
			MoodBeat(4)
		}
	})
	if n != 0 {
		t.Errorf("%v allocations a frame, want none", n)
	}
	if len(s.Sparks) != 40 || len(s.Popups) != 2 || len(s.Stars) != 1 {
		t.Errorf("%d sparks, %d texts, %d stars left; want 40, 2, 1",
			len(s.Sparks), len(s.Popups), len(s.Stars))
	}
}
