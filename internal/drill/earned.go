package drill

import (
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strings"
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

// PagePart begins the name that the server gives to what a browser won,
// when its page did not say whose it was.
const PagePart = "page-"

func isPage(name string) bool { return strings.HasPrefix(name, PagePart) }
func isOld(name string) bool  { return name == OldProgram }
func isPast(name string) bool {
	return strings.HasPrefix(name, PastName("")+"-")
}

// FromLogs begins the names of the parts that a server raises the sum
// with, where the logs tell of more than the parts do
// (cmd/server/mergeearned.go). No device counts on from them. And they are
// the only parts that may be less later: whoever won those points may give
// them a name of their own.
//
// So there is one for each who did, called after the past they had
// (PastName) and the browser they came from, when the server knows it:
//
//	joined/before-1a2b3c4d/page-5e6f708192a3b4c5
const FromLogs = "joined"

// FromLogsOf is the name of the part for the points of one device.
func FromLogsOf(past, sentBy string) string {
	return FromLogs + "/" + past + "/" + sentBy
}

// WhoseFromLogs is what FromLogsOf made the name of: empty for a part that
// tells of nobody.
func WhoseFromLogs(name string) (past, sentBy string) {
	_, whose, _ := strings.Cut(name, "/")
	past, sentBy, _ = strings.Cut(whose, "/")
	return past, sentBy
}

// IsFromLogs tells whether the part with this name is a FromLogs.
func IsFromLogs(name string) bool {
	return name == FromLogs || strings.HasPrefix(name, FromLogs+"/")
}

// RaisedTo is e with a sum of least or more, the rest being in the part
// name, one of FromLogs.
func (e Earned) RaisedTo(least EarnedPart, name string) Earned {
	more, part := least.beyond(e.Sum()), e.Parts[name]
	if more == (EarnedPart{}) {
		return e
	}
	e.Parts = maps.Clone(e.Parts)
	if e.Parts == nil {
		e.Parts = map[string]EarnedPart{}
	}
	e.Parts[name] = EarnedPart{part.XP + more.XP, part.Stars + more.Stars}
	return e
}

// AllFromLogs is the parts of e that are FromLogs.
func (e Earned) AllFromLogs() map[string]EarnedPart {
	all := map[string]EarnedPart{}
	for name, part := range e.Parts {
		if IsFromLogs(name) {
			all[name] = part
		}
	}
	return all
}

// WithFromLogs is e with those FromLogs, and no others.
func (e Earned) WithFromLogs(all map[string]EarnedPart) Earned {
	parts := map[string]EarnedPart{}
	for name, part := range e.Parts {
		if !IsFromLogs(name) {
			parts[name] = part
		}
	}
	for name, part := range all {
		if part != (EarnedPart{}) {
			parts[name] = part
		}
	}
	e.Parts = parts
	return e
}

// NamedBeyond is how much more e has than b in the parts with a name.
func (e Earned) NamedBeyond(b Earned) EarnedPart {
	return e.beyond(b, func(name string) bool { return !IsFromLogs(name) })
}

// PastBeyond is how much more e has than b of what was won before there
// were any parts.
func (e Earned) PastBeyond(b Earned) EarnedPart {
	return e.beyond(b, isPast)
}

// Less is p without as much as there is in q.
func (p EarnedPart) Less(q EarnedPart) EarnedPart { return p.beyond(q) }

// Least is what there is in both p and q.
func (p EarnedPart) Least(q EarnedPart) EarnedPart { return p.smaller(q) }

// Join is e and b together: of each part the larger. But the same points
// by two names are counted once:
//
//	one      {past: 149, old-program: 151}    300
//	other    {past: 300}                      300, and the same ones
//	joined   {past: 300}                      and not 451
//
// Where they are not the same after all, the sum is some too low. The
// logs then raise it to what they know of: it never counts a point twice.
func (e Earned) Join(b Earned) Earned {
	parts := map[string]EarnedPart{}
	for _, one := range []Earned{e, b} {
		for name, part := range one.Parts {
			parts[name] = parts[name].larger(part)
		}
	}
	for _, two := range [][2]Earned{{e, b}, {b, e}} {
		one, other := two[0], two[1]
		// a page takes what has no name for its past, which then is more.
		// One that has no past has it by the guessed name
		none := one.beyond(Earned{}, isPast) == (EarnedPart{})
		past := other.beyond(one, func(name string) bool {
			_, both := one.Parts[name]
			return isPast(name) && (both || none)
		})
		past = one.countedIn(past, other, parts, isPage)
		one.countedIn(past, other, parts, isOld)
	}
	for _, two := range [][2]Earned{{e, b}, {b, e}} {
		// an old page sends all it has once more, and the server names it
		one, other := two[0], two[1]
		more := Earned{Parts: parts}.beyond(one, isPage)
		one.countedIn(more, other, parts, isOld)
	}
	return Earned{Parts: parts}
}

// countedIn takes from parts what e has more of than other by the guessed
// names, as far as there is as much in more. It gives what is left of more.
func (e Earned) countedIn(more EarnedPart, other Earned,
	parts map[string]EarnedPart, guessed func(string) bool) EarnedPart {
	for _, name := range slices.Sorted(maps.Keys(e.Parts)) {
		if !guessed(name) {
			continue
		}
		same := parts[name].beyond(other.Parts[name]).smaller(more)
		more = more.beyond(same)
		if parts[name] = parts[name].beyond(same); parts[name] ==
			(EarnedPart{}) {
			delete(parts, name)
		}
	}
	return more
}

// beyond is how much more e has than b, in the parts that is tells of.
func (e Earned) beyond(b Earned, is func(string) bool) EarnedPart {
	var more EarnedPart
	for name, part := range e.Parts {
		if is(name) {
			d := part.beyond(b.Parts[name])
			more.XP, more.Stars = more.XP+d.XP, more.Stars+d.Stars
		}
	}
	return more
}

func (p EarnedPart) beyond(q EarnedPart) EarnedPart {
	return EarnedPart{max(0, p.XP-q.XP), max(0, p.Stars-q.Stars)}
}

func (p EarnedPart) larger(q EarnedPart) EarnedPart {
	return EarnedPart{max(p.XP, q.XP), max(p.Stars, q.Stars)}
}

func (p EarnedPart) smaller(q EarnedPart) EarnedPart {
	return EarnedPart{min(p.XP, q.XP), min(p.Stars, q.Stars)}
}

// HasAll tells whether all in b is in e: together they are no more. What
// is FromLogs in b may have its names in e: then the sums tell.
func (e Earned) HasAll(b Earned) bool {
	both := e.Join(b)
	for name, part := range both.Parts {
		if !IsFromLogs(name) &&
			part.beyond(e.Parts[name]) != (EarnedPart{}) {
			return false
		}
	}
	return len(b.AllFromLogs()) == 0 ||
		b.Sum().beyond(e.Sum()) == (EarnedPart{})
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
