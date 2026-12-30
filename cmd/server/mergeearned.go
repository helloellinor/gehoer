package main

// Merging the points and the stars of two devices on one account.
//
// The logs tell the least that there is (proved), but not what the combo
// and the luck made of an answer. So each device keeps count of its own
// in earned.json (drill.Earned), and merging those is exact:
//
//	each device's part     the larger of the two states of it
//	the sum                all the parts
//	by a guessed name      only what the other does not have by its own
//	                       (drill.Earned.Join)
//
// What does not have the file is a page or a game from before it. If it
// has no answer in common with the other, the two have never met, and all
// it has is a part more. That is the first sign-in: a phone, a Mac and a
// browser that have each been played on alone. That part is named after
// its first answer, and is found again by it.
//
// If they have answers in common, and no part, nobody can tell how much
// of the points is common too. The logs then set the sum, as before
// (counted): it may be some too low, and never counts a point twice.

import (
	"cmp"
	"encoding/json"
	"log"
	"maps"
	"slices"
	"strings"

	"gehoer/internal/drill"
	saved "gehoer/internal/files"
)

const earnedKey = savedFolder + drill.EarnedFile

// mostEarned is the most one part may tell of: far more than anyone can
// win, and little enough that the sums never run over.
const mostEarned = 1 << 40

// readEarned reads earned.json. One that is damaged is as none: the logs
// then set the sums.
func readEarned(content string) *drill.Earned {
	if content == "" {
		return nil
	}
	var e drill.Earned
	if err := json.Unmarshal([]byte(content), &e); err != nil {
		log.Printf("the parts of the points can't be read: %v", err)
		return nil
	}
	within := func(n int) int { return min(max(n, 0), mostEarned) }
	for name, part := range e.Parts {
		part = drill.EarnedPart{XP: within(part.XP),
			Stars: within(part.Stars)}
		if e.Parts[name] = part; part == (drill.EarnedPart{}) {
			delete(e.Parts, name) // it tells of nothing
		}
	}
	if len(e.Parts) == 0 {
		return nil
	}
	return &e
}

// earnedOf is the parts of a device, with all it has earned in them.
func earnedOf(d device) drill.Earned {
	p := d.file.progress
	p.XP = min(max(p.XP, 0), mostEarned)
	p.Stars = min(max(p.Stars, 0), mostEarned)
	name := openingName(d)
	if d.earned != nil {
		e := *d.earned
		if e.Here == "" {
			// the page takes the account's file as it is, and
			// that names no device: the sender does (sentBy)
			e.Here = d.sentBy
		}
		if e.Here == "" {
			e.Here = firstPart(e)
		}
		return e.Settle(&p, e.Here)
	}
	return drill.Earned{}.Settle(&p, name)
}

// openingName is the part of what was earned before there were any: named
// after the first answer ever, so that it has the same name on every
// device that has the same past.
func openingName(d device) string {
	for _, lines := range [][]logLine{d.answers, d.bonus} {
		if len(lines) > 0 {
			return drill.PastName(lines[0].text)
		}
	}
	return drill.PastName("")
}

// pastName is openingName for the files of a document. The page finds the
// same name (web/account.js).
func pastName(files map[string]string) string {
	for _, key := range []string{answersKey, bonusKey} {
		//nolint:errcheck // a piece that can't be read is a line too
		for line := range saved.LogLines(files[key]) {
			return drill.PastName(line)
		}
	}
	return drill.PastName("")
}

func firstPart(e drill.Earned) string {
	return slices.Min(slices.Collect(maps.Keys(e.Parts)))
}

// mergeEarned merges the parts of the devices that know of the newest
// reset. Where the parts can't tell it all, least does, which is what the
// logs say that there is at least: the sum is raised to it. It is never
// more than there is, so where the parts tell it all, it raises nothing.
func mergeEarned(aware []device,
	least drill.EarnedPart) drill.Earned {
	merged := drill.Earned{Parts: map[string]drill.EarnedPart{}}
	rest := drill.FromLogs // whose the points are that only logs tell of
	for i, d := range aware {
		e := earnedOf(d)
		if i > 0 && !apartOrKnown(aware[0], d) {
			// one or the other, and the logs for the rest. The names
			// stand: else those who have them would win it all anew
			named, was := d.earned != nil, aware[0].earned != nil
			rest = fromLogsOf(d)
			if len(e.Parts)+len(merged.Parts) == 0 {
				rest = drill.FromLogs // it is of both
			} else if named && !was ||
				named == was && ahead(e, merged) {
				merged.Parts, rest = e.Parts, fromLogsOf(aware[0])
			}
			continue
		}
		was := merged
		merged = was.Join(e)
		if i > 0 {
			rest = fromLogsOf(added(aware[0], d))
			if name := lessened(was, e, merged); name != "" {
				rest = drill.FromLogs
				if strings.HasPrefix(name, drill.PagePart) {
					rest = drill.FromLogsOf("", name)
				}
			}
			merged = merged.WithFromLogs(fromLogs(aware[0], d))
		}
	}
	return merged.RaisedTo(least, rest)
}

func fromLogsOf(d device) string {
	return drill.FromLogsOf(openingName(d), d.sentBy)
}

// lessened is the part that Join took the most from, by a guess: "" when
// it took nothing. If the logs then raise the sum, they do it for that.
func lessened(a, b, both drill.Earned) string {
	most, least := "", 0
	for _, e := range []drill.Earned{a, b} {
		for _, name := range slices.Sorted(maps.Keys(e.Parts)) {
			gone := e.Parts[name].XP - both.Parts[name].XP
			if gone > least || gone == least && gone > 0 &&
				name < most {
				most, least = name, gone
			}
		}
	}
	return most
}

// added is the one of the two whose lines are added when the sum is raised.
// Have they a past in common, the most of it stands (drill.Earned.Join),
// and the logs tell of what the other won. Else it is raised to the points
// of the one with the most that no line tells of, and the lines that only
// the other has (counted). When they have as much, it is the same one
// whichever came first.
func added(a, b device) device {
	past := openingName(a)
	ours, theirs := earnedOf(a).Parts[past], earnedOf(b).Parts[past]
	c := 0
	if ours.XP > 0 && theirs.XP > 0 {
		c = cmp.Compare(ours.XP, theirs.XP)
	}
	if c == 0 {
		c = cmp.Compare(unlogged(a), unlogged(b))
	}
	if c == 0 {
		c = cmp.Compare(openingName(a), openingName(b))
	}
	if c < 0 {
		return a
	}
	return b
}

// unlogged is the points that d has beyond what its logs prove.
func unlogged(d device) int {
	return d.file.progress.XP - proved(d.answers, d.bonus, d.file.tests)
}

// fromLogs is what is still told of by the logs alone (drill.FromLogs),
// when the parts of the two are laid together.
//
// Only the server writes it, so the account's own is the last word: a
// device has it as it once was. And when the account has every answer of
// the device, and the device names points that the account has no name
// for, they are what the logs told of, and would count twice:
//
//	the account   {past: 160, joined: 8}    168
//	the device    {past: 90, web: 50}       140
//	merged        {past: 160, web: 50}      210, and not 218
//
// What the device has of it already is not among them: it had those
// points when it won more. And what is another's stays: a name for one's
// own points is none for theirs (own).
//
// With a new answer among them, nobody can tell what the new one gave.
// But a device names its past before it plays on (drill.NamePast), so no
// new answer is in that: only what else it names is then counted as new.
//
//	the account   {past: 900, joined: 60}
//	the device    {its past: 400, web: 70}     70 is for a new answer
//	merged        {past: 900, its past: 400, web: 70}
//
// The past of one's own may be more than the logs told of. That is then
// new, and nothing is taken from anyone for it.
func fromLogs(account, sent device) map[string]drill.EarnedPart {
	if account.earned == nil {
		account, sent = sent, account
	}
	a, b := earnedOf(account), earnedOf(sent)
	named := b.NamedBeyond(a)
	every := hasEvery(account.answers, sent.answers) &&
		hasEvery(account.bonus, sent.bonus)
	if !every {
		named = b.PastBeyond(a)
	}
	all := a.AllFromLogs()
	for _, name := range own(all, a, b, sent, every) {
		part := all[name]
		lower := part.Less(b.Parts[name]).Least(named)
		all[name], named = part.Less(lower), named.Less(lower)
	}
	return all
}

// own is which parts of all, that the logs told the account a of, are the
// sender's, who has the parts b: those that came from the same browser.
// With a new answer (not every) it is only so for a past that the account
// has not got yet.
//
// If there are none, it may have signed in anew, or be a copy from beside.
// Then it is those with the same past, when it is only now that it is
// given a name. Has the account that past already, others may have played
// on from it too. It is then not one that came from another browser, and
// only the same when there is one such part and the sender has no answer
// that is new. Nobody can tell for sure: rather too many than too few.
func own(all map[string]drill.EarnedPart, a, b drill.Earned,
	sent device, every bool) []string {
	var here, same, unknown []string
	known := false
	for _, name := range slices.Sorted(maps.Keys(all)) {
		past, sentBy := drill.WhoseFromLogs(name)
		_, has := b.Parts[past]
		_, there := a.Parts[past]
		switch {
		case !every && (there || past == ""):
			// more in a past that others have too may be what hides
			// theirs: the most of it stands (drill.Earned.Join)
		case sentBy != "" && sentBy == sent.sentBy:
			here = append(here, name)
		case (there || past == "") && sentBy != "" && sent.sentBy != "":
		case name == drill.FromLogs || past != "" &&
			(has || past == openingName(sent)):
			same = append(same, name)
			known = known || there
		case sentBy == "":
			unknown = append(unknown, name)
		}
	}
	if len(here) > 0 {
		return here
	}
	if known && len(same) > 1 {
		return nil
	}
	if len(same) == 0 && every {
		// all the sender names is in the account already, by some name
		return unknown
	}
	return same
}

// ahead orders two states so that it never matters which came first.
func ahead(a, b drill.Earned) bool {
	if len(a.Parts) == 0 || len(b.Parts) == 0 {
		return len(b.Parts) == 0
	}
	x, y := a.Sum(), b.Sum()
	if x.XP != y.XP {
		return x.XP > y.XP
	}
	if x.Stars != y.Stars {
		return x.Stars > y.Stars
	}
	return firstPart(a) < firstPart(b)
}

// apartOrKnown tells whether the parts of the two can be laid together:
// both know whose their points are, or they have a part in common, or
// nothing at all. Two that both know nothing can be, if they began with
// the same answer. Else they may have a past in common that no answer
// tells of.
func apartOrKnown(a, b device) bool {
	if a.earned != nil && b.earned != nil {
		return true
	}
	if a.earned == nil && b.earned == nil {
		return openingName(a) == openingName(b)
	}
	if !a.lost && !b.lost {
		// what an old program let through has no name of its own, and
		// may be in the points of the one that has no parts
		ours, theirs := earnedOf(a).Parts, earnedOf(b).Parts
		_, old := ours[drill.OldProgram]
		if _, has := theirs[drill.OldProgram]; !old && !has {
			for name := range ours {
				if _, both := theirs[name]; both {
					return true
				}
			}
		}
	}
	for _, d := range []device{a, b} {
		if d.earned == nil && len(d.answers)+len(d.bonus) == 0 {
			return false // no answers to tell by
		}
	}
	return !haveCommon(a.answers, b.answers) &&
		!haveCommon(a.bonus, b.bonus)
}

func haveCommon(a, b []logLine) bool {
	lines := readableIn(a)
	return slices.ContainsFunc(b, func(line logLine) bool {
		return lines[line.text]
	})
}

// hasEvery tells whether every line of b that can be read is in a.
func hasEvery(a, b []logLine) bool {
	lines := readableIn(a)
	return !slices.ContainsFunc(b, func(line logLine) bool {
		return line.readable && !lines[line.text]
	})
}

func readableIn(log []logLine) map[string]bool {
	lines := make(map[string]bool, len(log))
	for _, line := range log {
		if line.readable {
			lines[line.text] = true
		}
	}
	return lines
}
