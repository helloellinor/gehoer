package sound

import (
	"fmt"
	"hash/crc32"
	"math"
	"math/rand"
	"runtime"
	"testing"
)

// Every sound made in code, pinned sample by sample, so that the code can
// be written another way and still make the same sound.
//
// The noise in them is new every time in the game. Here it is a fixed row
// of numbers instead (random), so a sound with noise in it can be pinned
// as closely as one without.

// pinned is what a sound is known by.
type pinned struct {
	samples int // how many it has
	peak    int // its loudest, of 32 767
	// loud is how loud each eighth of it is, one after the other: the
	// root of the mean of the squares
	loud [8]int
	// sum is a checksum of every sample (CRC-32), as CI's processor
	// (amd64) makes them. A Mac's (arm64) rounds the last digit of some
	// sums differently, so there a sample may be one off, and only the
	// numbers above are compared.
	sum uint32
}

func pinnedOf(pcm []byte) pinned {
	s := samplesOf(pcm)
	p := pinned{samples: len(s), sum: crc32.ChecksumIEEE(pcm)}
	for i := range p.loud {
		part := s[len(s)*i/8 : len(s)*(i+1)/8]
		sum := 0.0
		for _, v := range part {
			p.peak = max(p.peak, abs(v))
			sum += float64(v) * float64(v)
		}
		p.loud[i] = int(math.Sqrt(sum/float64(len(part))) + 0.5)
	}
	return p
}

// is reports whether p is the sound that want tells of.
func (p pinned) is(want pinned) bool {
	near := func(a, b int) bool { return abs(a-b) <= 1 }
	for i := range p.loud {
		if !near(p.loud[i], want.loud[i]) {
			return false
		}
	}
	return p.samples == want.samples && near(p.peak, want.peak) &&
		(runtime.GOARCH != "amd64" || p.sum == want.sum)
}

// clip makes a sound with a fixed row of numbers for its noise, and gives
// the samples it is made of.
func clip(t *testing.T, sound func() *Clip) (pcm []byte) {
	defer func() { random, madeOf = rand.Float64, nil }()
	random = rand.New(rand.NewSource(1)).Float64
	madeOf = func(b []byte) { pcm = b }
	if sound(); pcm == nil {
		t.Fatal("no clip was made")
	}
	return pcm
}

// When one fails, a sound is another than it was. If you did not mean it,
// find out what did it. If you did, listen to it first, then put the row
// the test prints in place of the old one.
func TestSoundsArePinned(t *testing.T) {
	for _, c := range []struct {
		name string
		pcm  []byte
		want pinned
	}{
		{"click", clip(t, MakeClick), pinned{7056, 28300,
			[8]int{9705, 4960, 3144, 1908, 1342, 861, 509, 340},
			0x12f34be0}},
		{"pop", clip(t, MakePop), pinned{6174, 32111,
			[8]int{17883, 11014, 6284, 3626, 2045, 1187, 671, 387},
			0x9b35348b}},
		{"twinkle", clip(t, MakeTwinkle), pinned{22050, 14854,
			[8]int{4543, 4115, 2911, 1688, 691, 288, 119, 50},
			0x1a7f5b96}},
		{"clap", clip(t, makeClap), pinned{11025, 9830,
			[8]int{2518, 719, 288, 82, 34, 12, 4, 1},
			0x254d29e2}},
		{"clave", clip(t, makeClave), pinned{5292, 4915,
			[8]int{2169, 1183, 657, 355, 198, 106, 59, 32},
			0xa9cd21ca}},
		{"first beat", clip(t, MakeDownbeat), pinned{4013, 17038,
			[8]int{6101, 2507, 1045, 436, 181, 75, 31, 13},
			0xd1d73e9b}},
		{"beat", clip(t, MakeBeat), pinned{2469, 13106,
			[8]int{4654, 1840, 772, 319, 133, 55, 23, 9},
			0x56c87a22}},
		{"thwock", clip(t, MakeThwock), pinned{1764, 9830,
			[8]int{1656, 502}, 0xb865b891}},
		{"lowest tone", tone(36), pinned{88200, 21454,
			[8]int{9922, 5168, 2742, 1443, 759, 407, 217, 108},
			0xfd01c751}},
		{"middle tone", tone(69), pinned{88200, 21776,
			[8]int{9953, 5214, 2725, 1438, 763, 406, 216, 108},
			0xff2d2185}},
		{"highest tone", tone(96), pinned{88200, 21833,
			[8]int{9955, 5213, 2725, 1438, 763, 406, 216, 108},
			0x7f4c8656}},
	} {
		if got := pinnedOf(c.pcm); !got.is(c.want) {
			t.Errorf("%s has changed. It is now:\n%s", c.name,
				got.row())
		}
	}
}

// row is p as it stands in the test.
func (p pinned) row() string {
	loud := ""
	for i, v := range p.loud {
		if i > 0 {
			loud += ", "
		}
		loud += fmt.Sprint(v)
	}
	return fmt.Sprintf("pinned{%d, %d, [8]int{%s},\n\t%#08x}",
		p.samples, p.peak, loud, p.sum)
}
