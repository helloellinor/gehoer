// Package stopwatch times the parts of a frame, to find what a slow one
// was spent on, on the phone itself.
//
// A frame should be done in 16 milliseconds, for the screen shows sixty
// in a second. When one takes longer, its length alone does not tell
// why. So the frame is timed as a runner's laps are: one press of the
// button ends a lap and begins the next.
//
//	stopwatch.Part("update") // ends the part before it, if any
//	g.Update()
//	stopwatch.Part("draw") // ends update
//	g.Draw()
//	stopwatch.PartsDone() // ends draw, and the frame
//
// A frame over 20 ms is then written out, each part by its name and its
// milliseconds, and after it the recordings unpacked meanwhile:
//
//	parts: update 3 draw 21 ms
//
// # Only in a measuring build
//
// The clock runs only in a program built with the tag measure
// (TINYWEB_MEASURE=1 scripts/build-wasm.sh; measure_on.go). In every
// other Part and PartsDone are empty (measure_off.go), so they may stand
// in the drawing for good.
//
// # What the caller must see to
//
// Parts lie one after another, never one within another: a Part called
// in the middle of a part cuts it off there. PartsDone must end every
// frame, or the next one is counted with it. All is called from the
// drawing's own thread.
package stopwatch
