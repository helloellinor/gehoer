package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Classes (Sak 218): a teacher makes a class and gets a short code; a
// pupil who types the code in is in the class, and the teacher then
// sees that pupil's progress, by the name the pupil wrote. Nothing new
// is gathered: the progress is what the account keeps here already.
//
//	POST   /gehoer-lagring/klasse           {namn}: a new class, its code
//	GET    /gehoer-lagring/klassar          the session's classes: those
//	                                        it teaches, those it is in
//	GET    /gehoer-lagring/klasse/<id>      the class and its pupils'
//	                                        progress (its teacher only)
//	DELETE /gehoer-lagring/klasse/<id>      the class is gone (its teacher)
//	POST   /gehoer-lagring/klasse/<id>/ut   {elev}: a pupil taken out
//	POST   /gehoer-lagring/bli-med          {kode}: the session joins
//	POST   /gehoer-lagring/forlat           {id}: the session leaves
//	POST   /gehoer-lagring/klasse/<id>/bot  {elev}: a pupil's broken streak
//	                                        repaired (repair.go)
const (
	maxClasses = 20  // a teacher's
	maxPupils  = 200 // a class's
)

// class is kept as klassar/<id>.json; klassekodar/<code> names its id.
type class struct {
	Name    string    `json:"namn"`
	Code    string    `json:"kode"`
	Teacher string    `json:"laerar"` // the account that made it
	Pupils  []string  `json:"elevar"` // the accounts in it
	Made    time.Time `json:"laga"`
}

var classCodeRE = regexp.MustCompile(`^[A-Z0-9]{6}$`)

// newClassCode is six letters and digits, none easily taken for another
// (no O and 0, I and 1): short enough for a child to type from the board.
func newClassCode() string {
	const set = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = set[int(b[i])%len(set)]
	}
	return string(b)
}

// tidyCode is a code as typed made into the code as kept.
func tidyCode(s string) string {
	s = strings.NewReplacer("-", "", " ", "").Replace(s)
	return strings.ToUpper(s)
}

func (s *server) classFile(id string) string {
	return filepath.Join(s.dir, "klassar", id+".json")
}

func (s *server) classCodeFile(code string) string {
	return filepath.Join(s.dir, "klassekodar", code)
}

// readClass reads a class; fs.ErrNotExist when there is none by that id.
func (s *server) readClass(id string) (c class, err error) {
	if !idRE.MatchString(id) {
		return c, fs.ErrNotExist
	}
	err = readFile(s.classFile(id), &c)
	return c, err
}

// findClass is readClass for a request: it answers itself, with missing
// and 404 when there is no such class.
func (s *server) findClass(w http.ResponseWriter, id,
	missing string) (class, bool) {
	c, err := s.readClass(id)
	if failedRead(w, "a class", err) {
		return c, false
	}
	if err != nil {
		http.Error(w, missing, http.StatusNotFound)
		return c, false
	}
	return c, true
}

// classes are all the classes, by id. One that can't be read is left out
// and logged; err is when they can't be listed at all.
func (s *server) classes() (map[string]class, error) {
	files, err := os.ReadDir(filepath.Join(s.dir, "klassar"))
	if err != nil {
		return nil, err
	}
	out := map[string]class{}
	for _, f := range files {
		id, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok {
			continue
		}
		c, err := s.readClass(id)
		if isFault(err) {
			log.Printf("a class left out of a list: %v",
				cause(err))
		} else if err == nil {
			out[id] = c
		}
	}
	return out, nil
}

// classRoutes answers the requests about classes; false when the path
// is none of them.
func (s *server) classRoutes(w http.ResponseWriter, r *http.Request,
	path string) bool {
	post := r.Method == http.MethodPost
	id, rest, _ := strings.Cut(strings.TrimPrefix(path, "klasse/"), "/")
	switch {
	case path == "klasse" && post:
		s.newClass(w, r)
	case path == "klassar" && r.Method == http.MethodGet:
		s.myClasses(w, r)
	case path == "bli-med" && post:
		s.joinClass(w, r)
	case path == "forlat" && post:
		s.leaveClass(w, r)
	case !strings.HasPrefix(path, "klasse/"):
		return false
	case rest == "" && r.Method == http.MethodGet:
		s.showClass(w, r, id)
	case rest == "" && r.Method == http.MethodDelete:
		s.dropClass(w, r, id)
	case rest == "ut" && post:
		s.putOut(w, r, id)
	case rest == "bot" && post:
		s.orderRepair(w, r, id)
	default:
		return false
	}
	return true
}

func (s *server) newClass(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	var in struct {
		Name string `json:"namn"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 80 {
		http.Error(w, "invalid name", http.StatusBadRequest)
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	mine := 0
	all, _ := s.classes() // not listed: made all the same, uncounted
	for _, c := range all {
		if c.Teacher == accountID {
			mine++
		}
	}
	if mine >= maxClasses {
		http.Error(w, "too many classes", http.StatusInsufficientStorage)
		return
	}
	code := newClassCode()
	for range 20 { // a code another class has: another
		if _, err := os.Stat(s.classCodeFile(code)); err != nil {
			break
		}
		code = newClassCode()
	}
	id := randomID(18)
	c := class{Name: in.Name, Code: code, Teacher: accountID, Made: time.Now()}
	if writeFile(s.classFile(id), c) != nil ||
		os.WriteFile(s.classCodeFile(code), []byte(id), 0o600) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"id": id, "namn": c.Name, "kode": code})
}

func (s *server) myClasses(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	type row struct {
		ID     string `json:"id"`
		Name   string `json:"namn"`
		Code   string `json:"kode,omitempty"`
		Pupils int    `json:"elevar,omitempty"`
		made   time.Time
	}
	all, err := s.classes()
	if failedRead(w, "the classes", err) {
		return
	}
	teach, in := []row{}, []row{}
	for id, c := range all {
		if c.Teacher == accountID {
			teach = append(teach,
				row{id, c.Name, c.Code, len(c.Pupils), c.Made})
		}
		for _, e := range c.Pupils {
			if e == accountID { // a pupil is not told the code again
				in = append(in, row{ID: id, Name: c.Name, made: c.Made})
			}
		}
	}
	for _, l := range [][]row{teach, in} {
		sort.Slice(l, func(i, j int) bool {
			return l[i].made.Before(l[j].made)
		})
	}
	writeJSON(w, map[string]any{"laerar": teach, "elev": in})
}

func (s *server) joinClass(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	var in struct {
		Code string `json:"kode"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !s.allow(r) { // guessing codes is slow
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	code := tidyCode(in.Code)
	if !classCodeRE.MatchString(code) {
		http.Error(w, "unknown code", http.StatusNotFound)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idb, err := os.ReadFile(s.classCodeFile(code))
	if failedRead(w, "a class's code", err) {
		return
	}
	id := string(idb) // "" when there is no such code: no class
	c, ok := s.findClass(w, id, "unknown code")
	if !ok {
		return
	}
	for _, e := range c.Pupils {
		if e == accountID { // in it already
			writeJSON(w, map[string]string{"id": id, "namn": c.Name})
			return
		}
	}
	if len(c.Pupils) >= maxPupils {
		http.Error(w, "the class is full", http.StatusInsufficientStorage)
		return
	}
	c.Pupils = append(c.Pupils, accountID)
	if writeFile(s.classFile(id), c) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"id": id, "namn": c.Name})
}

// without takes account out of the class's pupils, and keeps the class.
func (s *server) without(id string, c class, accountID string) error {
	kept := c.Pupils[:0]
	for _, e := range c.Pupils {
		if e != accountID {
			kept = append(kept, e)
		}
	}
	c.Pupils = kept
	return writeFile(s.classFile(id), c)
}

func (s *server) leaveClass(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.findClass(w, in.ID, "unknown class")
	if !ok {
		return
	}
	if s.without(in.ID, c, accountID) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// taught is the class with the given id, if the session is its teacher;
// it answers itself when it is not.
func (s *server) taught(w http.ResponseWriter, r *http.Request,
	id string) (class, bool) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return class{}, false
	}
	c, ok := s.findClass(w, id, "unknown class")
	if !ok {
		return c, false
	}
	if c.Teacher != accountID { // another's class is no class at all
		http.Error(w, "unknown class", http.StatusNotFound)
		return c, false
	}
	return c, true
}

func (s *server) dropClass(w http.ResponseWriter, r *http.Request,
	id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.taught(w, r, id)
	if !ok {
		return
	}
	// the code first: if the class then stays, the teacher still sees it
	// and can delete it again
	if !s.deleted(w, "a class's code", s.classCodeFile(c.Code)) ||
		!s.deleted(w, "a class", s.classFile(id)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) putOut(w http.ResponseWriter, r *http.Request, id string) {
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
	if s.without(id, c, in.Pupil) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pupil is what the teacher sees of one pupil.
type pupil struct {
	Pupil   string `json:"elev"` // the account, to take it out by
	Name    string `json:"namn,omitempty"`
	Saved   string `json:"lagra,omitempty"` // progress last kept
	Days    int    `json:"dagar"`           // days in a row
	LastDay string `json:"sistDag,omitempty"`
	// a streak that broke and may be repaired: its days; and whether the
	// teacher has repaired it, the pupil's game not yet told
	Broken   int            `json:"brotne,omitempty"`
	Repaired bool           `json:"bot,omitempty"`
	Level    int            `json:"nivaa"`
	Points   int            `json:"poeng"`
	Stars    int            `json:"stjerner"`
	Lessons  map[string]int `json:"leksjonar,omitempty"` // records
	// what the pupil gets right and mixes up, as Gehørsanalyse reckons
	// it (its /elev.json); left out when it does not answer
	Analyse json.RawMessage `json:"analyse,omitempty"`
}

// progressKey is the game's own progress among the files of a document.
const progressKey = "/gehoer-lagra/gehoer/framgang.json"

// pupilOf reads what the teacher sees from the account's kept progress;
// err when it is there and can't be read. What the pupil's own document
// holds is no such fault: of an odd one the teacher sees what there is.
func (s *server) pupilOf(accountID string) (p pupil, err error) {
	p.Pupil = accountID
	file := s.progressFile(accountID)
	st, err := os.Stat(file)
	if isFault(err) {
		return p, err
	}
	if err == nil {
		p.Saved = st.ModTime().UTC().Format(time.RFC3339)
	}
	var doc struct {
		Name  string            `json:"namn"`
		Files map[string]string `json:"filer"`
	}
	readable := false
	err = s.lookAt(func() error {
		data, err := os.ReadFile(file)
		readable = err == nil && json.Unmarshal(data, &doc) == nil
		// no more of it than what is read below
		doc.Files = map[string]string{
			progressKey: strings.Clone(doc.Files[progressKey])}
		return err
	})
	if isFault(err) {
		return p, err
	}
	if !readable {
		return p, nil
	}
	p.Name = doc.Name
	var g struct {
		Stars      int            `json:"stars"`
		Scores     map[string]int `json:"scores"`
		XP         int            `json:"xp"`
		BestLevel  int            `json:"bestLevel"`
		StreakDays int            `json:"streakDays"`
		StreakLast string         `json:"streakLast"`
		brokenStreak
	}
	if json.Unmarshal([]byte(doc.Files[progressKey]), &g) == nil {
		p.Days, p.LastDay = g.StreakDays, g.StreakLast
		p.Level, p.Points, p.Stars = g.BestLevel, g.XP, g.Stars
		p.Lessons = g.Scores
		p.Broken = g.Days
		order, err := s.repairOrder(accountID)
		if err != nil {
			return p, err
		}
		p.Repaired = g.Days > 0 && order == g.Last
	}
	p.Analyse = s.analysis(accountID)
	return p, nil
}

// analysis asks Gehørsanalyse, on the same machine, what the account
// gets right and mixes up; nil when it is not asked or does not answer.
func (s *server) analysis(accountID string) json.RawMessage {
	if s.analyse == "" {
		return nil
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(s.analyse + "/elev.json?spelar=" +
		url.QueryEscape("@"+accountID))
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || res.StatusCode != http.StatusOK || !json.Valid(body) {
		return nil
	}
	return body
}

func (s *server) showClass(w http.ResponseWriter, r *http.Request,
	id string) {
	c, ok := s.taught(w, r, id)
	if !ok {
		return
	}
	pupils := make([]pupil, 0, len(c.Pupils))
	for _, e := range c.Pupils {
		p, err := s.pupilOf(e)
		if errors.Is(err, errFull) {
			full(w)
			return
		}
		if failedRead(w, "a pupil's progress", err) {
			return
		}
		pupils = append(pupils, p)
	}
	writeJSON(w, map[string]any{"id": id, "namn": c.Name, "kode": c.Code,
		"elevar": pupils})
}
