//go:build measure

package game

import (
	"time"

	"gehoer/internal/sound"
)

// measuring: the build times the parts of every frame and names the
// slow ones (build-wasm.sh with TINYWEB_MEASURE=1): for finding what
// a slow frame was spent on, on the phone itself.
const measuring = true

var (
	partAt    time.Time
	partName  string
	partNames []string
	partMs    []int64
)

// part ends the part of the frame now going and begins the one named.
func part(name string) {
	now := time.Now()
	if partName != "" {
		partNames = append(partNames, partName)
		partMs = append(partMs, now.Sub(partAt).Microseconds())
	}
	partAt, partName = now, name
}

// partsDone ends the frame: one over 20 ms is written out, each part
// with its time, and the recordings unpacked in it.
func partsDone() {
	part("")
	total := int64(0)
	for _, us := range partMs {
		total += us
	}
	if total > 20000 {
		print("parts:")
		for i, n := range partNames {
			print(" ", n, " ", partMs[i]/1000)
		}
		println(" ms")
		for _, c := range sound.Unpacked() {
			println("unpacked:", c)
		}
	} else {
		sound.Unpacked()
	}
	partNames, partMs = partNames[:0], partMs[:0]
}
