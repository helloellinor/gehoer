package drill

import (
	"encoding/json"
	"errors"
	"hash/crc32"
	"io/fs"
	"log"
	"maps"
	"slices"

	"gehoer/internal/files"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// The game holds its progress and its cards in memory and saves each as
// a whole. Twice there is something in a file that the memory has not:
//
//   - Another game is open, in another tab, and has saved. So before a
//     save the file is looked at. When it is not as this game left it,
//     what the other has won is taken in first.
//   - The file could not be read when the game started, for a fault of
//     the disk or of permission. It is then left as it is, and all is
//     saved beside it (apartEnd), until a start when it can be read.
//     Then the two are joined.

// apartEnd ends the name of what is saved beside a file not read.
const apartEnd = ".apart"

// readOwn reads the saved file at path. saveTo is where to save from now
// on: the file itself; one beside it when it is there and can't be read;
// "", nowhere, when that one can't be read either.
func readOwn(path string) (data []byte, saveTo string, err error) {
	for _, name := range []string{path, path + apartEnd} {
		data, err = files.ReadSaved(name)
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			return data, name, err
		}
		log.Printf("drill: left as it is: %v", err)
	}
	return nil, "", err
}

// joinApart joins what was saved beside the file at path while it could
// not be read. It goes once it is saved with the rest.
func joinApart(path string, join func([]byte) error, save func() error) {
	data, err := files.ReadSaved(path + apartEnd)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil {
		err = join(data)
	}
	if err == nil {
		err = save()
	}
	if err == nil {
		err = files.RemoveSaved(path + apartEnd)
	}
	if err != nil {
		log.Printf("drill: joining %s: %v", path+apartEnd, err)
	}
}

// changedFile is what is saved at path when it is not what this game last
// read or wrote there (seen, a checksum).
func changedFile(path string, seen uint32) ([]byte, bool) {
	data, err := files.ReadSaved(path)
	return data, err == nil && crc32.ChecksumIEEE(data) != seen
}

// writeNow saves the progress, with what another game has saved.
func (p *Progress) writeNow() error {
	if data, changed := changedFile(p.path, p.seen); changed {
		var other Progress
		if json.Unmarshal(data, &other) == nil {
			p.join(&other)
		}
	}
	return writeOwn(p.path, p, &p.seen)
}

// writeOwn saves v at path. seen is then the checksum of what lies there,
// read again: a full browser stores it without its spaces.
func writeOwn(path string, v any, seen *uint32) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		err = files.WriteSaved(path, data)
	}
	if err == nil {
		data, err = files.ReadSaved(path)
	}
	if err != nil {
		log.Printf("drill: saving %s: %v", path, err)
		return err
	}
	*seen = crc32.ChecksumIEEE(data)
	return nil
}

// joinApart takes in what was played while the file could not be read. It
// began at nothing, so its points come on top.
func (p *Progress) joinApart(data []byte) error {
	var other Progress
	if err := json.Unmarshal(data, &other); err != nil {
		return err
	}
	xp, stars := p.XP+other.XP, p.Stars+other.Stars
	p.join(&other)
	p.XP, p.Stars = xp, stars
	return nil
}

// join takes in what another game has won: the higher of each count and
// record, the later day, each step of a scale as it was practised last,
// and every Vekeprøve. The settings stay as they
// are here.
func (p *Progress) join(other *Progress) {
	raise(&p.Best, other.Best)
	raise(&p.Medals, other.Medals)
	if other.ScoreScale == p.ScoreScale {
		raise(&p.Scores, other.Scores)
	}
	p.XP = max(p.XP, other.XP)
	p.Stars = max(p.Stars, other.Stars)
	p.BestLevel = max(p.BestLevel, other.BestLevel)
	if other.GoalDay > p.GoalDay {
		p.GoalDay, p.GoalDone = other.GoalDay, other.GoalDone
	} else if other.GoalDay == p.GoalDay {
		p.GoalDone = max(p.GoalDone, other.GoalDone)
	}
	p.joinStreak(other)
	p.JoinScaleSteps(other)
	for _, test := range other.WeeklyTests {
		same := func(t WeeklyTest) bool {
			return t.Day == test.Day && t.Right == test.Right &&
				t.Total == test.Total &&
				slices.Equal(t.Answers, test.Answers)
		}
		if !slices.ContainsFunc(p.WeeklyTests, same) {
			p.WeeklyTests = append(p.WeeklyTests, test)
		}
	}
	slices.SortStableFunc(p.WeeklyTests, func(a, b WeeklyTest) int {
		if a.Day < b.Day {
			return -1
		} else if a.Day > b.Day {
			return 1
		}
		return 0
	})
}

// joinStreak takes the other's streak when it was kept later. With no
// day between the two they are one.
func (p *Progress) joinStreak(other *Progress) {
	if other.StreakDays == 0 || other.StreakLast <= p.StreakLast {
		return // one that broke here stays broken
	}
	last, days := p.StreakLast, p.StreakDays
	p.StreakDays, p.StreakLast = other.StreakDays, other.StreakLast
	first := dayAfter(other.StreakLast, 1-other.StreakDays)
	if days > 0 && first <= dayAfter(last, 1) {
		began := dayAfter(last, 1-days)
		p.StreakDays = max(p.StreakDays,
			daysBetween(began, other.StreakLast)+1)
	} else if days > 0 {
		p.BrokenDays, p.BrokenLast = days, last
	}
	if p.BrokenDays > 0 && first <= p.BrokenLast {
		p.BrokenDays, p.BrokenLast = 0, "" // repaired there
	}
}

// raise raises each record in to that is higher in from.
func raise(to *map[string]int, from map[string]int) {
	for key, n := range from {
		if old, ok := (*to)[key]; !ok || n > old {
			if *to == nil {
				*to = map[string]int{}
			}
			(*to)[key] = n
		}
	}
}

// writeNow saves the cards, with what another game has saved.
func (c *CardStore) writeNow() error {
	if data, changed := changedFile(c.cardsPath, c.seen); changed {
		// one that does not parse has nothing to take
		_ = c.join(data)
	}
	return writeOwn(c.cardsPath, c, &c.seen)
}

// join takes in the cards of another game: those not met here, and those
// reviewed later there.
func (c *CardStore) join(data []byte) error {
	var other struct {
		Cards map[string]fsrs.Card `json:"cards"`
	}
	if err := json.Unmarshal(data, &other); err != nil {
		return err
	}
	maps.DeleteFunc(other.Cards, func(id string, card fsrs.Card) bool {
		ours, met := c.Cards[id]
		return met && !card.LastReview.After(ours.LastReview)
	})
	maps.Copy(c.Cards, other.Cards)
	return nil
}
