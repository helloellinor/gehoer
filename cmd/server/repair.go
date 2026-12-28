package main

// A teacher repairs a pupil's broken streak (2026-12-18). The pupil's
// progress lives on the pupil's device and is only copied here, so the
// server cannot mend it itself: it keeps an order, boter/<account>,
// holding the last day of the broken streak the teacher saw, and hands
// it back with every upload of the pupil's progress. The page keeps it
// beside the progress (web/account.js), and the game repairs the streak
// when the day matches (drill.Progress.RepairOrdered). Once an upload
// no longer shows that broken streak, repaired or replaced by a later
// break, the order is gone.
//
//	POST /gehoer-lagring/klasse/<id>/bot   {elev}: the pupil's broken
//	                                        streak repaired (its teacher)
//	PUT  /gehoer-lagring/framgang          answers {bot: day} while an
//	                                        order waits

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// brokenStreak is a streak that broke, as the game keeps it in its
// progress (drill.Progress).
type brokenStreak struct {
	Days int    `json:"brokenDays"`
	Last string `json:"brokenLast"`
}

func (s *server) repairFile(accountID string) string {
	return filepath.Join(s.dir, "boter", accountID)
}

// repairOrder is the day of the broken streak the account's teacher has
// ordered repaired, "" when none; err when there is one that can't be
// read.
func (s *server) repairOrder(accountID string) (string, error) {
	data, err := os.ReadFile(s.repairFile(accountID))
	if isFault(err) {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// brokenIn reads the broken streak from an uploaded document.
func brokenIn(document []byte) brokenStreak {
	var doc struct {
		Files map[string]string `json:"filer"`
	}
	var b brokenStreak
	if json.Unmarshal(document, &doc) != nil ||
		json.Unmarshal([]byte(doc.Files[progressKey]), &b) != nil {
		return brokenStreak{} // unreadable: no broken streak in it
	}
	return b
}

// repairReply is the order to send back after the account uploaded
// document, "" when there is none; an order the upload shows done or
// out of date is dropped, if the upload stands as the progress: an old
// device knows nothing of the streak. The progress is kept by then, so
// trouble with the order is logged and no more.
func (s *server) repairReply(accountID string, document []byte,
	stands bool) string {
	order, err := s.repairOrder(accountID)
	if err != nil {
		log.Printf("could not read a repair order: %v", cause(err))
	}
	if order == "" {
		return ""
	}
	if b := brokenIn(document); b.Days > 0 && b.Last == order {
		return order
	}
	if !stands {
		return ""
	}
	if err := s.remove(s.repairFile(accountID)); isFault(err) {
		log.Printf("could not delete a repair order: %v", cause(err))
	}
	return ""
}

func (s *server) orderRepair(w http.ResponseWriter, r *http.Request,
	id string) {
	var in struct {
		Pupil string `json:"elev"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.taught(w, r, id)
	if !ok {
		return
	}
	if !idRE.MatchString(in.Pupil) || !slices.Contains(c.Pupils, in.Pupil) {
		http.Error(w, "unknown pupil", http.StatusNotFound)
		return
	}
	// no progress uploaded yet is no broken streak; a file that is there
	// but can't be read is the server's trouble
	data, err := os.ReadFile(s.progressFile(in.Pupil))
	if failedRead(w, "a pupil's progress", err) {
		return
	}
	b := brokenIn(data)
	if b.Days == 0 {
		http.Error(w, "no broken streak", http.StatusConflict)
		return
	}
	file := s.repairFile(in.Pupil)
	if os.WriteFile(file+".ny", []byte(b.Last), 0o600) != nil ||
		os.Rename(file+".ny", file) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
