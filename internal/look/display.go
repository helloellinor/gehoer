package look

import "errors"

// ErrDisplayAsleep is what a tool says before it stops, when
// DisplayAsleep tells that its window cannot be opened.
var ErrDisplayAsleep = errors.New(
	"the display is asleep: wake it and run this again")
