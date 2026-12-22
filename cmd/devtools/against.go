package main

// -iphone8 -against: is this build slower than that one, on any screen.
//
//	go run ./cmd/devtools -iphone8 -against <base's folder> <folder>
//
// The two are opened in turn, base, this, this, base …, so a Mac that
// grows busy or warm meanwhile slows both. Three loads of each settle it
// when nothing is slower and they agree. If not, three more of each are
// timed, and what is slower must be so over all six (timing.go, slower).
//
// Exit 0: nothing is slower by more than the noise. Exit 1: something
// is, and it is named; or this build's page threw an error. Exit 2: the
// comparison was not made, or the noise was too large to tell. Nothing
// is written to docs/speed.jsonl.

import (
	"fmt"
	"os"
	"time"
)

// mostNoise is how much loads of the same build may differ in the mean,
// on a usual screen, for the comparison to say anything.
const mostNoise = 0.20

// against compares the build in folder now with the one in folder was,
// and gives the exit code.
func against(was, now string, player madeUp) int {
	failCode = 2
	targets := [2]string{serve(was, player), serve(now, player)}
	names := [2]string{"base", "this"}
	fmt.Printf("base: %s\nthis: %s\n", was, now)
	began, busy := time.Now(), loadAverage()

	var loads [2][]loaded
	round := func() {
		for range loadsEach {
			order := [2]int{0, 1}
			if len(loads[0])%2 == 1 {
				order = [2]int{1, 0}
			}
			for _, i := range order {
				fmt.Fprintf(os.Stderr, "%s, load %d …\n",
					names[i], len(loads[i])+1)
				loads[i] = append(loads[i],
					load(targets[i], player, false))
			}
		}
	}
	// how much loads of the same build differ in the mean, on a usual
	// screen: a slowdown smaller than that can hide in it
	hidden := func() float64 {
		return middle(noise(measures[0], loads[0], loads[1]))
	}
	round()
	if len(differences(loads[0], loads[1])) > 0 {
		fmt.Fprintln(os.Stderr, "something seems slower: once more")
		round()
	} else if hidden() > mostNoise {
		fmt.Fprintln(os.Stderr, "the loads differ much: once more")
		round()
	}

	fmt.Printf("\n%d loads of each in turn, %.0f s; the machine's load "+
		"%.1f before, %.1f after (%s)\n", len(loads[0]),
		time.Since(began).Seconds(), busy, loadAverage(), machine())
	fmt.Printf("first frame: %.0f → %.0f ms\n\n",
		middle(firstFrames(loads[0])), middle(firstFrames(loads[1])))
	fmt.Printf("%-21s", "ms, base → this")
	for _, m := range measures {
		fmt.Printf("%16s", m.name)
	}
	fmt.Println()
	for _, s := range spots() {
		was, now := middleOf(loads[0], s), middleOf(loads[1], s)
		fmt.Printf("%-21s", s)
		for _, m := range measures {
			fmt.Printf("%16s", fmt.Sprintf("%.2f → %.2f",
				m.of(was), m.of(now)))
		}
		fmt.Println()
	}
	fmt.Printf("\n%s\n\n", collections(loads[0], loads[1]))
	printNoise(loads[0], loads[1])
	fmt.Println()
	if len(loads[0]) > loadsEach {
		// over three loads it would be told by chance too often
		for _, d := range differences(loads[1], loads[0]) {
			d.was, d.now = d.now, d.was
			fmt.Println("faster:", d)
		}
	}
	slower := differences(loads[0], loads[1])
	for _, d := range slower {
		fmt.Println("SLOWER:", d)
	}
	if n := errorsIn(loads[1]); n > 0 {
		fmt.Printf("this build's page threw %d errors: see above\n", n)
		return 1
	}
	if len(slower) > 0 {
		return 1
	}
	if hidden() > mostNoise {
		fmt.Println("The machine was too unsteady to tell: try again " +
			"when it has less to do.")
		return failCode
	}
	fmt.Printf("Nothing is slower by more than the noise. (A slowdown "+
		"of the mean by less than %.0f %%, or %.2f ms, may not "+
		"show.)\n", max(hidden(), measures[0].share)*100,
		measures[0].least)
	return 0
}

func (d difference) String() string {
	return fmt.Sprintf("%s, %s: %.2f → %.2f ms (%+.0f %%)", d.spot,
		d.measure.name, d.was, d.now, (d.now-d.was)/d.was*100)
}

// printNoise says how much the loads of one and the same build differ.
func printNoise(builds ...[]loaded) {
	fmt.Println("loads of the same build differ, the slowest third " +
		"left out, by (a usual screen, the worst screen):")
	for _, m := range measures {
		v := noise(m, builds...)
		fmt.Printf("  %-12s %3.0f %% %4.0f %%\n", m.name,
			middle(v)*100, percentile(v, 100)*100)
	}
}
