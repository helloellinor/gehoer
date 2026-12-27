//go:build audiodebug

package sound

import "testing"

// The numbers come from C as a row; each must land in its own field.
func TestReadoutOf(t *testing.T) {
	defer func(was func(int) int) { OutputType = was }(OutputType)
	OutputType = func(id int) int {
		if id != 77 {
			t.Errorf("asked for output %d, want 77", id)
		}
		return 8
	}
	got := readoutOf([readoutFields]int{
		2, 1, 290, 512, 513, 960, 961, 96, 12, 48000, 4, 77, 1234})
	want := Readout{Opens: 2, Opened: "reroute", Underruns: 290,
		Buffer: 512, Capacity: 513, Callback: 960, Largest: 961,
		Burst: 96, Mode: "low_latency", Rate: 48000, State: 4,
		Output: "bluetooth", Beats: 1234}
	if got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
