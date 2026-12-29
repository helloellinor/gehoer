package drill

import (
	"fmt"
	"hash/fnv"
	"maps"
)

// Earned tells which device has earned how much of the points and the
// stars. The progress has only the sums, and from two sums nobody can
// tell what two devices have in common:
//
//	phone    1300 points    both began at 1000, or each at nothing?
//	Mac      1260 points    1560 together, or 2560
//
// So each device counts what is earned on it under a name of its own. A
// part only grows, and of two states of one part the larger is the newer:
// merging the same twice changes nothing (cmd/server/mergeearned.go).
//
//	phone    {account: 1000, phone: 300}
//	Mac      {account: 1000, mac: 260}
//	merged   {account: 1000, phone: 300, mac: 260}    1560
//
// It is a file beside the progress, earned.json, and no field in it: a
// game from before this leaves out the fields it does not know when it
// saves, but never touches a file it does not know. What it earns is then
// what the sum has beyond the parts (Settle).
type Earned struct {
	// Here is the part that what is earned here goes to. A device that
	// has its files from another's backup finds the other's name here
	Here string `json:"here,omitempty"`
	// Parts are what is earned, by the name of the device
	Parts map[string]EarnedPart `json:"parts"`
}

// EarnedPart is what one device has earned.
type EarnedPart struct {
	XP    int `json:"xp"`
	Stars int `json:"stars"`
}

// PastName is the part of what was won before anyone had a name. It is
// called after the first answer ever, so that it is called the same on
// every device with the same past; without an answer it has one name.
func PastName(firstAnswer string) string {
	if firstAnswer == "" {
		return "before"
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(firstAnswer)) // it never fails
	return fmt.Sprintf("before-%08x", h.Sum32())
}

// OldProgram is the part of what was won while a server ran that knows
// nothing of parts: it keeps what a page sends, and the page did not say
// whose the newest points were.
const OldProgram = "old-program"

// NamePast gives what was won before there were any parts its name. A
// device does it once, before anything more is won on it: with what it
// has when it is given a game that keeps parts, and with what it takes
// from an account that has none. It is not the device's own, for others
// may have the same past.
func (e Earned) NamePast(p *Progress, firstAnswer string) Earned {
	if e.Here != "" || len(e.Parts) > 0 || p.XP <= 0 && p.Stars <= 0 {
		return e
	}
	e.Parts = map[string]EarnedPart{PastName(firstAnswer): {
		XP: max(0, p.XP), Stars: max(0, p.Stars)}}
	return e
}

// Taken is what device takes from an account with the progress p. All of
// it has a name by then, and none of it is the device's own because it has
// none: what the device wins next would else be counted with it.
func (e Earned) Taken(p *Progress, firstAnswer, device string) Earned {
	e.Here = ""
	e = e.NamePast(p, firstAnswer).Settle(p, OldProgram)
	e.Here = device
	return e
}

// HasAll tells whether each part of b is as large in e.
func (e Earned) HasAll(b Earned) bool {
	for name, part := range b.Parts {
		if e.Parts[name].XP < part.XP || e.Parts[name].Stars < part.Stars {
			return false
		}
	}
	return true
}

// EarnedFile is the file's name, beside framgang.json.
const EarnedFile = "earned.json"

// Sum is all that is earned.
func (e Earned) Sum() EarnedPart {
	var sum EarnedPart
	for _, part := range e.Parts {
		sum.XP += part.XP
		sum.Stars += part.Stars
	}
	return sum
}

// Settle gives Here what the progress has beyond the parts, and goes over
// to the name device. Call it before the two are sent or read.
//
// The order matters for a phone that was set up from another's backup.
// What it brought was earned under the other's name, and the other tells
// of it too: under a new name it would count twice.
func (e Earned) Settle(p *Progress, device string) Earned {
	parts := maps.Clone(e.Parts)
	if parts == nil {
		parts = map[string]EarnedPart{}
	}
	here := e.Here
	if here == "" {
		here = device
	}
	sum, part := e.Sum(), parts[here]
	more := EarnedPart{max(0, p.XP-sum.XP), max(0, p.Stars-sum.Stars)}
	if more != (EarnedPart{}) {
		part.XP += more.XP
		part.Stars += more.Stars
		parts[here] = part
	}
	return Earned{Here: device, Parts: parts}
}
