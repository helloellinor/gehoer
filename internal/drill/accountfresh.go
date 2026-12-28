package drill

import (
	"encoding/json"
	"hash/crc32"
	"time"

	"gehoer/internal/files"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// Fresh is an account's progress made ready to take the place of what is
// here: written beside the files, read, and counted. With years of answers
// that takes many frames, so it is done on another thread (Sync.Prepare,
// Sync.SignIn). Putting it in place (Place) is a few renames.
type Fresh struct {
	// Mastery and DayBegan are what the game counts from the answers as
	// it starts (CountMastery, DayBegan).
	Mastery  map[string]*Mastery
	DayBegan time.Time

	sync     Sync
	stamps   map[string]files.Stamp // of the files it was made from
	switched bool                   // another account's than those here
	staged   []string               // the files to be put in place
	state    syncState              // account.json meanwhile
	progress *Progress
	cards    *CardStore
}

// stagedEnd ends the name of a file that is to be put in place.
const stagedEnd = ".staged"

const (
	stateFile  = "account.json"
	movingFile = "moving.json" // account.json as it is meanwhile
)

// Switched tells whether it is another account's than what was here. That
// account is then still to be asked what it has.
func (f *Fresh) Switched() bool { return f.switched }

// readAll reads the files, each with its stamp from before it was read: a
// change meanwhile is then seen by the stamp.
func (s Sync) readAll() (map[string][]byte, map[string]files.Stamp, error) {
	all, stamps := map[string][]byte{}, map[string]files.Stamp{}
	for _, name := range syncedFiles {
		var err error
		stamps[name], err = files.StampSaved(s.path(name))
		if err == nil {
			all[name], err = readIfAny(s.path(name))
		}
		if err != nil {
			return nil, nil, err
		}
	}
	return all, stamps, nil
}

// stage writes what is in all, and not in own, beside the files, and reads
// and counts it.
func (f *Fresh) stage(own, all map[string][]byte, state syncState) error {
	err := f.stageFiles(own, all, state)
	if err == nil {
		err = f.read(all)
	}
	if err != nil {
		f.Drop()
	}
	return err
}

func (f *Fresh) stageFiles(own, all map[string][]byte,
	state syncState) error {
	f.state = state
	f.state.Moving = true
	if f.switched {
		f.state.Gone = []string{repairOrder} // the other's
	}
	for _, name := range syncedFiles {
		switch data := all[name]; {
		case data == nil:
			if own[name] != nil {
				f.state.Gone = append(f.state.Gone, name)
			}
		case own[name] == nil || string(data) != string(own[name]):
			err := files.WriteSaved(f.sync.path(name)+stagedEnd, data)
			if err != nil {
				return err
			}
			f.staged = append(f.staged, name)
		}
	}
	for name, state := range map[string]syncState{stateFile: state,
		movingFile: f.state} {
		data, err := json.MarshalIndent(state, "", "  ")
		if err == nil {
			err = files.WriteSaved(f.sync.path(name)+stagedEnd, data)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// read makes the progress and the cards of the files, as LoadProgress and
// LoadCards do, and counts what the game counts as it starts. They have
// nowhere to save until that is done.
func (f *Fresh) read(all map[string][]byte) error {
	p := &Progress{}
	if err := json.Unmarshal(all[progressFile], p); err != nil {
		return err
	}
	if p.Best == nil {
		p.Best = map[string]int{}
	}
	if p.Scores == nil || p.ScoreScale < scoreScale {
		p.Scores, p.ScoreScale = map[string]int{}, scoreScale
	}
	c := &CardStore{scheduler: fsrs.NewFSRS(fsrs.DefaultParam())}
	if all["kort.json"] != nil {
		if err := json.Unmarshal(all["kort.json"], c); err != nil {
			return err
		}
	}
	if c.Cards == nil {
		c.Cards = map[string]fsrs.Card{}
	}

	c.LogPath = f.sync.path("svar.jsonl")
	for _, name := range f.staged {
		if name == "svar.jsonl" {
			c.LogPath += stagedEnd
		}
	}
	answers := c.Answers()
	f.Mastery, f.DayBegan = CountMastery(answers), DayBegan(answers)
	p.RightAt(LastRight(answers)...)
	p.DropDoubleDay(answers)
	c.IntroduceBass(answers)

	p.path, c.cardsPath = f.sync.path(progressFile),
		f.sync.path("kort.json")
	c.LogPath, c.bonusPath = f.sync.path("svar.jsonl"),
		f.sync.path("bonus.jsonl")
	p.seen = crc32.ChecksumIEEE(all[progressFile])
	c.seen = crc32.ChecksumIEEE(all["kort.json"])
	f.progress, f.cards = p, c
	return nil
}

// Place puts it in place, in the files and in p and c, which all who hold
// them then have. It fails with ErrPlayed, and changes nothing, when
// anything was saved since it was made. It is for the game's own thread:
// no one may save meanwhile.
//
// Cut off between two files, the next start puts the rest in place
// (Sync.Finish).
func (f *Fresh) Place(p *Progress, c *CardStore) error {
	if err := f.unchanged(p); err != nil {
		f.Drop()
		return err
	}
	err := files.MoveSaved(f.sync.path(movingFile)+stagedEnd,
		f.sync.path(stateFile))
	if err != nil {
		f.Drop()
		return err
	}
	if err := f.sync.move(f.state); err != nil {
		return err // the next start tries again
	}
	f.progress.version, f.cards.version = p.version+1, c.version+1
	*p, *c = *f.progress, *f.cards
	return nil
}

// unchanged fails when anything was saved since f was made.
func (f *Fresh) unchanged(p *Progress) error {
	if p.batch > 0 || p.dirty {
		return ErrPlayed
	}
	for name, stamp := range f.stamps {
		now, err := files.StampSaved(f.sync.path(name))
		if err != nil {
			return err
		}
		if !now.Same(stamp) {
			return ErrPlayed
		}
	}
	return nil
}

// Drop takes away what was written beside the files. It is as if it was
// never made.
func (f *Fresh) Drop() { f.sync.dropStaged() }

func (s Sync) dropStaged() {
	for _, name := range append([]string{stateFile, movingFile},
		syncedFiles...) {
		// most often there is none
		_ = files.RemoveSaved(s.path(name) + stagedEnd)
	}
}
