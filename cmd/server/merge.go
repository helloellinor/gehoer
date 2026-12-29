package main

// Merging what two devices on one account have kept, so that neither
// loses its play. It is called for an upload when the server is started
// with -merge (mergeuploads.go).
//
// A document is all the game's files on one device, as web/account.js
// sends them. Each file has a rule:
//
//	svar.jsonl, bonus.jsonl   every line, once      mergelogs.go
//	kort.json                 the latest review     mergecards.go
//	framgang.json             field by field        mergeprogress.go
//	earned.json               each device's part    mergeearned.go
//	bot.txt                   left out: the server sends it (repair.go)
//	*.bak                     the longer of the two
//	any other                 the server's, else the device's
//
// Two things hold for all of it, and merge_test.go tries them on many
// made-up documents. Merging the same document again changes nothing,
// so a device that never heard the answer may safely send once more.
// And the order of the devices does not matter, but for a setting that
// both have changed (newestChange), a file or field that this server
// does not know, and the oldest days of a streak (mergestreak.go).

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	saved "gehoer/internal/files"
)

// The game's files in a document. The names are saved data.
const (
	savedFolder = "/gehoer-lagra/gehoer/"
	answersKey  = savedFolder + "svar.jsonl"
	bonusKey    = savedFolder + "bonus.jsonl"
	cardsKey    = savedFolder + "kort.json"
	repairKey   = savedFolder + "bot.txt"
	backupEnd   = ".bak"
	logEnd      = ".jsonl"
)

// Why two documents can't be merged. Nothing is then to be written: the
// server keeps what it has, and the device what it has.
var (
	errBothDamaged = errors.New("a file is damaged on both devices")
	errTooLarge    = errors.New("the merged progress is too large")
	errNewerFormat = errors.New("a document of a newer format")
	errTooLong     = errors.New("a log has too many lines to merge")
)

// documentVersion is the only versjon there has been.
const documentVersion = 1

// document is what the page sends. rest is every field of it that this
// server does not know.
type document struct {
	version int
	saved   string // when it was sent, by the device's own clock
	name    string // the player's, or ""
	files   map[string]string
	rest    map[string]json.RawMessage
}

// lastSync is what the page knew when it last was in step with the
// server: how it tells which settings have been changed since then
// (newestChange).
type lastSync struct {
	name     string
	progress string // framgang.json as it was
}

// readDocument reads a document; nothing at all is an empty one. A file
// that is null or empty is none: the page sends null for one that the
// browser would not let it read.
func readDocument(data []byte) (document, error) {
	d := document{files: map[string]string{}}
	if len(data) == 0 {
		return d, nil
	}
	if err := json.Unmarshal(data, &d.rest); err != nil {
		return d, err
	}
	for name, to := range map[string]any{"versjon": &d.version,
		"lagra": &d.saved, "namn": &d.name, "filer": &d.files} {
		if raw, ok := d.rest[name]; ok {
			if err := json.Unmarshal(raw, to); err != nil {
				return d, fmt.Errorf("%s: %w", name, err)
			}
			delete(d.rest, name)
		}
	}
	if d.version > documentVersion {
		return d, errNewerFormat
	}
	maps.DeleteFunc(d.files, func(_, content string) bool {
		return content == ""
	})
	return d, nil
}

func (d document) write() ([]byte, error) {
	out := map[string]any{"versjon": documentVersion, "filer": d.files}
	for name, value := range d.rest {
		out[name] = value
	}
	if d.saved != "" {
		out["lagra"] = d.saved
	}
	if d.name != "" {
		out["namn"] = d.name
	}
	return json.Marshal(out)
}

// mergeDocuments merges the document that the server has with the one a
// device sent. known is nil when the device did not say what it knew.
// sentBy names the device, as the server knows it, for one that keeps no
// count of its own (mergeearned.go).
func mergeDocuments(stored, sent []byte, known *lastSync,
	sentBy string) ([]byte, error) {
	a, err := readDocument(stored)
	if err != nil {
		return nil, fmt.Errorf("the stored document: %w", err)
	}
	b, err := readDocument(sent)
	if err != nil {
		return nil, fmt.Errorf("the sent document: %w", err)
	}

	merged := document{saved: later(a.saved, b.saved), name: a.name,
		rest: map[string]json.RawMessage{}}
	addMissing(merged.rest, a.rest)
	addMissing(merged.rest, b.rest)
	// the name is a setting too
	if known != nil && b.name != known.name ||
		known == nil && a.name == "" {
		merged.name = b.name
	}
	merged.files, err = mergeFiles(a.files, b.files, known, sentBy)
	if err != nil {
		return nil, err
	}
	if merged.tooManyEntries() {
		return nil, errTooLarge
	}
	data, err := merged.write()
	if err == nil && len(data) > maxSize {
		return nil, errTooLarge
	}
	return data, err
}

// later is the later of two times as the page writes them. One that
// can't be read is before any that can.
func later(a, b string) string {
	ta, _ := time.Parse(time.RFC3339, a)
	tb, _ := time.Parse(time.RFC3339, b)
	if c := ta.Compare(tb); c > 0 || c == 0 && a > b {
		return a
	}
	return b
}

func addMissing[V any](to, from map[string]V) {
	for name, value := range from {
		if _, ok := to[name]; !ok {
			to[name] = value
		}
	}
}

// mergeFiles merges the files of the server, a, and of the device, b.
func mergeFiles(a, b map[string]string, known *lastSync,
	sentBy string) (map[string]string, error) {
	if anyTooLong(a) || anyTooLong(b) {
		return nil, errTooLong
	}
	fa, fb := readFiles(a), readFiles(b)
	fb.device.sentBy = sentBy
	for name := range fa.damaged {
		if fb.damaged[name] {
			return nil, fmt.Errorf("%s: %w", name, errBothDamaged)
		}
	}
	var knownFile *progressFile
	if known != nil {
		// one that can't be read tells nothing: as if not sent
		knownFile, _ = readProgress(known.progress)
	}

	// first the reset: it decides what the rest may still count
	resetAt := newestReset(fa.device, fb.device)
	fa.forgetBefore(resetAt)
	fb.forgetBefore(resetAt)

	all := device{
		answers: joinLogs(fa.device.answers, fb.device.answers),
		bonus:   joinLogs(fa.device.bonus, fb.device.bonus),
	}
	progress, err := mergeProgress(fa.device, fb.device, all, knownFile)
	if err != nil {
		return nil, err
	}

	out := mergeOthers(fa.others, fb.others)
	packed := fa.packed || fb.packed
	if len(all.answers) > 0 {
		out[answersKey] = writeLog(all.answers, packed)
	}
	if len(all.bonus) > 0 {
		out[bonusKey] = writeLog(all.bonus, packed)
	}
	if progress != nil {
		if out[progressKey], err = progress.write(); err != nil {
			return nil, err
		}
		if len(progress.earned.Parts) > 0 {
			data, err := json.Marshal(progress.earned)
			if err != nil {
				return nil, err
			}
			out[earnedKey] = string(data)
		}
	}
	if fa.hasCards || fb.hasCards {
		cards := cardFile{fields: map[string]json.RawMessage{},
			cards: mergeCards(fa.cards.cards, fb.cards.cards)}
		addMissing(cards.fields, fa.cards.fields)
		addMissing(cards.fields, fb.cards.fields)
		if out[cardsKey], err = cards.write(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// files is one device's files, read.
type files struct {
	device   device
	packed   bool // the device packs its logs (mergelogs.go)
	cards    cardFile
	hasCards bool
	damaged  map[string]bool
	others   map[string]string // the files with no reader of their own
}

// readFiles reads a device's files. One that is damaged is set aside as
// a .bak, as the game itself does (drill.LoadProgress), unless there is
// one: the older may be the better. The merge then goes by the other
// device's file, and the damaged one is still there to be mended.
func readFiles(content map[string]string) files {
	f := files{damaged: map[string]bool{}, others: map[string]string{}}
	f.device.answers = readLog(content[answersKey])
	f.device.bonus = readLog(content[bonusKey])
	f.packed = saved.HasPacked(content[answersKey]) ||
		saved.HasPacked(content[bonusKey])
	for key, text := range content {
		var err error
		switch key {
		case answersKey, bonusKey, repairKey:
		case earnedKey:
			f.device.earned = readEarned(text)
			f.device.lost = f.device.earned == nil
		case progressKey:
			f.device.file, err = readProgress(text)
		case cardsKey:
			f.cards, err = readCards(text)
			f.hasCards = err == nil
		default:
			if strings.HasSuffix(key, logEnd) {
				text = joinLogFiles(text, "")
			}
			f.others[key] = text
		}
		if err != nil {
			f.damaged[key] = true
			if content[key+backupEnd] == "" {
				f.others[key+backupEnd] = text
			}
		}
	}
	return f
}

// forgetBefore leaves out what a reset at t has made void: the answers
// up to then, and the cards of a device that has not heard of it. The
// zero t is no reset.
func (f *files) forgetBefore(t time.Time) {
	if t.IsZero() {
		return
	}
	f.device.answers = linesAfter(f.device.answers, t)
	f.device.bonus = linesAfter(f.device.bonus, t)
	if f.device.unaware(t) {
		f.cards.cards = nil
	}
}

// mergeOthers merges the files with no reader of their own.
//
// A log that this server does not know is joined all the same: what a
// newer game counts in it is then not lost. Of two backups the longer is
// kept, for it holds the most. Of any other file the server's stands,
// and so a new file of the game's should have its rule here before the
// game begins to write it.
func mergeOthers(a, b map[string]string) map[string]string {
	out := maps.Clone(a)
	for key, theirs := range b {
		ours, both := a[key]
		switch {
		case !both:
			out[key] = theirs
		case strings.HasSuffix(key, logEnd):
			out[key] = joinLogFiles(ours, theirs)
		case strings.HasSuffix(key, backupEnd):
			if len(theirs) > len(ours) ||
				len(theirs) == len(ours) && theirs > ours {
				out[key] = theirs
			}
		}
	}
	return out
}
