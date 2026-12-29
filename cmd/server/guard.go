package main

// Older progress never takes the place of newer. A device sends all it
// has, and may have lain in a drawer for a month. So before an upload
// takes the place of what is kept, the two are compared by what is in
// them; an old page, which tells nothing of where its progress comes
// from, is guarded as well as a new one.
//
//	the upload has all that is kept     it takes its place
//	what is kept has all of the upload  it stands: {newer: true}
//	each has something of its own       the one with the most play
//	                                    stands, the other lies beside
//
// With -merge (mergeuploads.go) the last is only for those that can't be
// merged. The others are, and the merged stands: {newer: true}.
//
// The best level, the medals and the records are then raised to the
// highest of the two, and each step of a scale is the one practised last
// (drill.Progress.JoinScaleSteps). XP and stars are not raised: the logs
// count them, and the merge (merge.go) would then count them twice.
//
// The copies beside lie in apart/<account>/, each a document as it was
// sent. One goes when the progress, or a later copy, has all that it
// has: so there is one for each time a device has gone its own way. When
// uploads are merged, they are merged in at the account's next upload.

import (
	"encoding/json"
	"errors"
	"log"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gehoer/internal/drill"
)

// The most copies beside one account's progress, and the most they may
// take together. One more is refused; the device still has it.
const (
	maxApart     = 32
	maxApartSize = 4 * maxSize
)

var errManyApart = errors.New("too many copies beside the progress")

// sentCopy is a document, read as far as it can be.
type sentCopy struct {
	raw      []byte
	readable bool // it is a document; if not, there is only raw
	document document
	progress *progressFile // nil when there is none, or a damaged one
	cards    *cardFile     // the same
	damaged  int           // how many of its files do not parse
}

func readCopy(raw []byte) sentCopy {
	c := sentCopy{raw: raw}
	d, err := readDocument(raw)
	if err != nil {
		return c
	}
	c.readable, c.document = true, d
	if text, ok := d.files[progressKey]; ok {
		if c.progress, err = readProgress(text); err != nil {
			c.damaged++
		}
	}
	if text, ok := d.files[cardsKey]; ok {
		cards, err := readCards(text)
		if err != nil {
			c.damaged++
		} else {
			c.cards = &cards
		}
	}
	return c
}

// hasAll tells whether everything played in b is in a too. Settings and
// the streak do not count: they are changed, and not only added to.
func (a sentCopy) hasAll(b sentCopy) bool {
	if !a.readable || !b.readable {
		return string(a.raw) == string(b.raw)
	}
	for key, text := range b.document.files {
		ours, ok := a.document.files[key]
		if ok && ours == text || key == repairKey ||
			a.document.files[key+backupEnd] == text {
			continue
		}
		switch {
		case !ok && key != earnedKey:
			return false
		case key == progressKey:
			ok = a.progress != nil && b.progress != nil &&
				a.progress.hasAll(b.progress)
		case key == cardsKey:
			ok = a.cards != nil && b.cards != nil &&
				hasCards(a.cards.cards, b.cards.cards)
		case key == earnedKey:
			ok = hasParts(a.parts(), b.parts())
		case strings.HasSuffix(key, logEnd):
			ok = hasLines(ours, text)
		case strings.HasSuffix(key, backupEnd):
			ok = false // each is a damaged original
		}
		if !ok {
			return false
		}
	}
	return true
}

// parts is who has won what of the points in c. What nobody has put a
// name to is from before there were names.
func (c sentCopy) parts() map[string]drill.EarnedPart {
	if e := readEarned(c.document.files[earnedKey]); e != nil {
		return e.Parts
	}
	if c.progress == nil {
		return nil
	}
	p := &c.progress.progress
	return map[string]drill.EarnedPart{
		pastName(c.document.files): {XP: p.XP, Stars: p.Stars}}
}

// hasParts tells whether each part in b is as large in a.
func hasParts(a, b map[string]drill.EarnedPart) bool {
	for name, part := range b {
		if a[name].XP < part.XP || a[name].Stars < part.Stars {
			return false
		}
	}
	return true
}

func (f *progressFile) hasAll(b *progressFile) bool {
	ours, theirs := &f.progress, &b.progress
	if ours.XP < theirs.XP || ours.Stars < theirs.Stars ||
		ours.BestLevel < theirs.BestLevel ||
		ours.ScoreScale < theirs.ScoreScale ||
		!asHigh(ours.Best, theirs.Best) ||
		!asHigh(ours.Medals, theirs.Medals) ||
		!ours.HasScaleSteps(theirs) ||
		ours.ScoreScale == theirs.ScoreScale &&
			!asHigh(ours.Scores, theirs.Scores) {
		return false
	}
	tests := map[weeklyTest]bool{}
	for _, test := range f.tests {
		tests[test] = true
	}
	for _, test := range b.tests {
		if !tests[test] {
			return false
		}
	}
	return true
}

// asHigh tells whether each record in b is as high in a, or higher.
func asHigh(a, b map[string]int) bool {
	for key, n := range b {
		if old, ok := a[key]; !ok || old < n {
			return false
		}
	}
	return true
}

// hasCards tells whether a has each card reviewed in b, reviewed as late.
func hasCards(a, b map[string]card) bool {
	for id, c := range b {
		if c.LastReview.IsZero() {
			continue // only met: it is met again
		}
		ours, ok := a[id]
		if !ok || ours.LastReview.Before(c.LastReview) {
			return false
		}
	}
	return true
}

// hasLines tells whether every line of the log b is in the log a.
func hasLines(a, b string) bool {
	if strings.HasPrefix(a, b) {
		return true // a has only grown, as nearly always
	}
	ours, ok := linesOf(a)
	theirs, small := linesOf(b)
	if !ok || !small {
		return false // too many to say
	}
	for line := range theirs {
		if !ours[line] {
			return false
		}
	}
	return true
}

// raised is a with the records of b where they are higher, and with the
// files that this server does not know and only b has.
func (a sentCopy) raised(b sentCopy) sentCopy {
	if !a.readable || !b.readable {
		return a
	}
	files, changed := maps.Clone(a.document.files), false
	for key, text := range b.document.files {
		// (the parts follow the points, and those are not raised)
		if _, ok := files[key]; ok || key == progressKey ||
			key == cardsKey || key == repairKey || key == earnedKey ||
			strings.HasSuffix(key, logEnd) {
			continue
		}
		files[key], changed = text, true
	}
	if a.progress != nil && b.progress != nil &&
		!a.progress.asHigh(b.progress) {
		text, err := a.progress.raisedTo(b.progress)
		if err != nil {
			log.Printf("could not raise the records: %v", err)
			return a
		}
		files[progressKey], changed = text, true
	}
	if !changed {
		return a // byte for byte as it was sent
	}
	d := a.document
	d.files = files
	raw, err := d.write()
	if err != nil {
		log.Printf("could not raise the records: %v", err)
		return a
	}
	return readCopy(raw)
}

// named is a with the player's name from b, when it has none.
func (a sentCopy) named(b sentCopy) sentCopy {
	if !a.readable || a.document.name != "" || b.document.name == "" {
		return a
	}
	a.document.name = b.document.name
	if raw, err := a.document.write(); err == nil {
		a.raw = raw
	}
	return a
}

// records are the maps of records in f that count beside b's: scores of
// an older scale do not.
func (f *progressFile) records(b *progressFile) map[string]map[string]int {
	all := map[string]map[string]int{
		"best": f.progress.Best, "medals": f.progress.Medals}
	if f.progress.ScoreScale == b.progress.ScoreScale {
		all["scores"] = f.progress.Scores
	}
	return all
}

func (f *progressFile) asHigh(b *progressFile) bool {
	theirs := b.records(f)
	for name, ours := range f.records(b) {
		if !asHigh(ours, theirs[name]) {
			return false
		}
	}
	return f.progress.BestLevel >= b.progress.BestLevel &&
		f.progress.HasScaleSteps(&b.progress)
}

// raisedTo is framgang.json with each record the higher of the two, each
// step of a scale the one practised last, and everything else as it was.
func (f *progressFile) raisedTo(b *progressFile) (string, error) {
	out := progressFile{fields: maps.Clone(f.fields)}
	set := func(name string, v any) error {
		data, err := json.Marshal(v)
		out.fields[name] = string(data)
		return err
	}
	theirs := b.records(f)
	for name, ours := range f.records(b) {
		if asHigh(ours, theirs[name]) {
			continue
		}
		both := map[string]int{}
		highest(both, ours)
		highest(both, theirs[name])
		if err := set(name, both); err != nil {
			return "", err
		}
	}
	if err := set("bestLevel", max(f.progress.BestLevel,
		b.progress.BestLevel)); err != nil {
		return "", err
	}
	if !f.progress.HasScaleSteps(&b.progress) {
		var steps drill.Progress
		steps.JoinScaleSteps(&f.progress)
		steps.JoinScaleSteps(&b.progress)
		err := set("scaleSteps", steps.ScaleSteps)
		if err == nil && steps.ScaleStepsAt != nil {
			err = set("scaleStepsAt", steps.ScaleStepsAt)
		}
		if err != nil {
			return "", err
		}
	}
	return out.write()
}

// ahead tells whether a is to stand before b, when each has something of
// its own: the sounder, then the one with the most play, then the one of
// the later day. The most play and not the latest: a month on the phone
// is not to give way to one answer on the laptop.
func (a sentCopy) ahead(b sentCopy) bool {
	if a.readable != b.readable {
		return a.readable
	}
	if a.damaged != b.damaged {
		return a.damaged < b.damaged
	}
	if a.progress == nil || b.progress == nil {
		return a.progress != nil
	}
	if a.progress.progress.XP != b.progress.progress.XP {
		return a.progress.progress.XP > b.progress.progress.XP
	}
	return a.progress.progress.GoalDay > b.progress.progress.GoalDay
}

// kept is what became of an upload.
type kept struct {
	stands  bool   // it is now the account's progress
	newer   bool   // what is kept has all of it, and is newer
	content []byte // the account's progress now
}

// laysOnTop is what a page asks with, PUT framgang?on-top, when it knows
// what is new in what it sends: when the two have gone apart it fetches
// what is kept, lays its own on top, and sends that. So what is kept
// stands, however little it is. If the upload took its place, a third
// device would be in step with something that no longer was.
const laysOnTop = "on-top"

// upload is what a device sent.
type upload struct {
	body   []byte
	sentBy string // names the browser it is from (partName)
	onTop  bool   // the device lays its own on top (laysOnTop)
	// noSettings is for an app: it leaves out the settings that are the
	// device's own (drill.WithoutSettings)
	noSettings bool
}

// withSettings is a, that an app sent, with the settings that the account
// has from its browsers.
func (a sentCopy) withSettings(stored sentCopy) sentCopy {
	if a.progress == nil || stored.progress == nil {
		return a
	}
	text, err := drill.KeepSettings(
		[]byte(a.document.files[progressKey]),
		[]byte(stored.document.files[progressKey]))
	if err == nil && string(text) == a.document.files[progressKey] {
		return a
	}
	if err == nil {
		d := a.document
		d.files = maps.Clone(d.files)
		d.files[progressKey] = string(text)
		var raw []byte
		if raw, err = d.write(); err == nil {
			return readCopy(raw)
		}
	}
	log.Printf("could not keep the settings: %v", err)
	return a
}

// keepProgress puts an upload in its place. Hold the account's lock.
func (s *server) keepProgress(accountID string, up upload) (kept, error) {
	file, body, sentBy := s.progressFile(accountID), up.body, up.sentBy
	old, err := os.ReadFile(file)
	if isFault(err) {
		return kept{}, err // it may be read again later
	}
	sent := readCopy(body).credited(sentBy)
	if err != nil {
		if !s.pack && sent.tooMuchPacked() {
			return kept{}, errTooLarge
		}
		return kept{stands: true, content: sent.raw},
			saveWhole(file, sent.raw)
	}
	if s.merge {
		if err := s.endFirstMerge(accountID, old); err != nil {
			return kept{}, err
		}
	}
	was := readCopy(old)
	if !s.pack && !was.hasPacked() && sent.tooMuchPacked() {
		return kept{}, errTooLarge
	}
	stored, unsure := was.restNamed()
	if unsure {
		// what the sender counts as its own may be in it already
		if plain := readCopy(body); stored.hasAll(plain) {
			sent, sentBy = plain, ""
		}
	}
	if up.noSettings {
		sent = sent.withSettings(stored)
	}
	here := sent.raised(stored).credited(sentBy)
	there := stored.raised(sent)
	hasStored, hasSent := here.hasAll(stored), there.hasAll(sent)

	k, main := kept{stands: true}, here
	var beside []byte
	var both sentCopy
	merged := false
	if s.merge && !hasStored && !hasSent {
		both, merged = stored.mergedWith(sent, sentBy, s.mayPack)
	}
	switch {
	case hasStored && !(hasSent && stored.ahead(sent)):
	case hasSent:
		k, main = kept{newer: true}, there.named(sent)
	case merged:
		k, main = kept{stands: true, newer: true}, both
	case up.onTop || stored.ahead(sent):
		k, main, beside = kept{}, there, sent.raw
	default:
		beside = stored.raw
	}
	if s.merge {
		var joined [][]byte
		main, joined = s.joinApart(accountID, main)
		if merged || len(joined) > 0 {
			k.newer = true
			err = s.keepBeforeMerge(accountID,
				append([][]byte{old, body}, joined...))
		}
		if err != nil {
			return kept{}, err // the device sends it again
		}
	}
	k.content = main.raw
	if main.document.tooManyEntries() {
		// each had few enough, and the two together have not
		return kept{}, errTooLarge
	}

	gone, err := s.keepApart(accountID, beside, main, here)
	if err == nil && string(main.raw) != string(old) {
		err = saveWhole(file, main.raw)
	}
	if err != nil {
		return kept{}, err
	}
	s.tellIfNearlyFull(len(old), len(main.raw))
	if s.merge {
		if err := s.mergeSaved(accountID); err != nil {
			// the next upload does it (endFirstMerge)
			log.Printf("could not name a copy: %v", cause(err))
		}
	}
	for _, path := range gone {
		if err := s.remove(path); isFault(err) {
			log.Printf("could not delete a copy: %v", cause(err))
		}
	}
	return k, nil
}

func (s *server) apartFolder(accountID string) string {
	return filepath.Join(s.dir, "apart", accountID)
}

// keepApart puts a copy beside the progress, when there is one and no
// other has all of it. It gives the copies that may go once the progress
// is saved: those that one of now has all of.
func (s *server) keepApart(accountID string, beside []byte,
	now ...sentCopy) (gone []string, err error) {
	folder := s.apartFolder(accountID)
	entries, err := os.ReadDir(folder)
	if isFault(err) {
		return nil, err
	}
	left, size := 0, len(beside)
	add := readCopy(beside)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), halfWritten) {
			continue // no copy (tidy)
		}
		path := filepath.Join(folder, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			left++ // it may be read again later
			log.Printf("could not read a copy: %v", cause(err))
			continue
		}
		c, has := readCopy(data), false
		for _, one := range now {
			has = has || one.hasAll(c)
		}
		if beside != nil && c.hasAll(add) {
			beside, has = nil, false
		}
		if has {
			gone = append(gone, path)
		} else {
			left++
			size += len(data)
		}
	}
	if beside == nil {
		return gone, nil
	}
	if left >= maxApart || size > maxApartSize {
		return nil, errManyApart
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	name := time.Now().UTC().Format("20060102-150405-") + randomID(6)
	return gone, saveWhole(filepath.Join(folder, name+".json"), beside)
}
