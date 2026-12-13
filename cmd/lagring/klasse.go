package main

import (
	"crypto/rand"
	"encoding/json"
	"io"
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
const (
	maxClasses = 20  // a teacher's
	maxPupils  = 200 // a class's
)

// class is kept as klassar/<id>.json; klassekodar/<code> names its id.
type class struct {
	Namn   string    `json:"namn"`
	Kode   string    `json:"kode"`
	Laerar string    `json:"laerar"` // the account that made it
	Elevar []string  `json:"elevar"` // the accounts in it
	Laga   time.Time `json:"laga"`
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

func (s *server) readClass(id string) (class, bool) {
	var c class
	if !idRE.MatchString(id) {
		return c, false
	}
	data, err := os.ReadFile(s.classFile(id))
	if err != nil || json.Unmarshal(data, &c) != nil {
		return c, false
	}
	return c, true
}

// classes are all the classes, by id.
func (s *server) classes() map[string]class {
	out := map[string]class{}
	files, _ := filepath.Glob(filepath.Join(s.dir, "klassar", "*.json"))
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		if c, ok := s.readClass(id); ok {
			out[id] = c
		}
	}
	return out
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
	default:
		return false
	}
	return true
}

// signedIn is the session's account; it answers itself when there is none.
func (s *server) signedIn(w http.ResponseWriter, r *http.Request) string {
	konto := s.accountOf(r)
	if konto == "" {
		http.Error(w, "logg inn", http.StatusUnauthorized)
	}
	return konto
}

func (s *server) newClass(w http.ResponseWriter, r *http.Request) {
	konto := s.signedIn(w, r)
	if konto == "" {
		return
	}
	var in struct {
		Namn string `json:"namn"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	in.Namn = strings.TrimSpace(in.Namn)
	if in.Namn == "" || len(in.Namn) > 80 {
		http.Error(w, "ugyldig namn", http.StatusBadRequest)
		return
	}
	if !s.allow(r) {
		http.Error(w, "for mange", http.StatusTooManyRequests)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	mine := 0
	for _, c := range s.classes() {
		if c.Laerar == konto {
			mine++
		}
	}
	if mine >= maxClasses {
		http.Error(w, "for mange klassar", http.StatusInsufficientStorage)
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
	c := class{Namn: in.Namn, Kode: code, Laerar: konto, Laga: time.Now()}
	if writeFile(s.classFile(id), c) != nil ||
		os.WriteFile(s.classCodeFile(code), []byte(id), 0o600) != nil {
		http.Error(w, "kunne ikkje lagra", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"id": id, "namn": c.Namn, "kode": code})
}

func (s *server) myClasses(w http.ResponseWriter, r *http.Request) {
	konto := s.signedIn(w, r)
	if konto == "" {
		return
	}
	type row struct {
		ID     string `json:"id"`
		Namn   string `json:"namn"`
		Kode   string `json:"kode,omitempty"`
		Elevar int    `json:"elevar,omitempty"`
		laga   time.Time
	}
	teach, in := []row{}, []row{}
	for id, c := range s.classes() {
		if c.Laerar == konto {
			teach = append(teach,
				row{id, c.Namn, c.Kode, len(c.Elevar), c.Laga})
		}
		for _, e := range c.Elevar {
			if e == konto { // a pupil is not told the code again
				in = append(in, row{ID: id, Namn: c.Namn, laga: c.Laga})
			}
		}
	}
	for _, l := range [][]row{teach, in} {
		sort.Slice(l, func(i, j int) bool {
			return l[i].laga.Before(l[j].laga)
		})
	}
	writeJSON(w, map[string]any{"laerar": teach, "elev": in})
}

func (s *server) joinClass(w http.ResponseWriter, r *http.Request) {
	konto := s.signedIn(w, r)
	if konto == "" {
		return
	}
	var in struct {
		Kode string `json:"kode"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !s.allow(r) { // guessing codes is slow
		http.Error(w, "for mange", http.StatusTooManyRequests)
		return
	}
	code := tidyCode(in.Kode)
	if !classCodeRE.MatchString(code) {
		http.Error(w, "ukjend kode", http.StatusNotFound)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idb, err := os.ReadFile(s.classCodeFile(code))
	c, ok := s.readClass(string(idb))
	if err != nil || !ok {
		http.Error(w, "ukjend kode", http.StatusNotFound)
		return
	}
	id := string(idb)
	for _, e := range c.Elevar {
		if e == konto { // in it already
			writeJSON(w, map[string]string{"id": id, "namn": c.Namn})
			return
		}
	}
	if len(c.Elevar) >= maxPupils {
		http.Error(w, "klassa er full", http.StatusInsufficientStorage)
		return
	}
	c.Elevar = append(c.Elevar, konto)
	if writeFile(s.classFile(id), c) != nil {
		http.Error(w, "kunne ikkje lagra", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"id": id, "namn": c.Namn})
}

// without takes account out of the class's pupils, and keeps the class.
func (s *server) without(id string, c class, konto string) error {
	kept := c.Elevar[:0]
	for _, e := range c.Elevar {
		if e != konto {
			kept = append(kept, e)
		}
	}
	c.Elevar = kept
	return writeFile(s.classFile(id), c)
}

func (s *server) leaveClass(w http.ResponseWriter, r *http.Request) {
	konto := s.signedIn(w, r)
	if konto == "" {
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
	c, ok := s.readClass(in.ID)
	if !ok {
		http.Error(w, "ukjend klasse", http.StatusNotFound)
		return
	}
	if s.without(in.ID, c, konto) != nil {
		http.Error(w, "kunne ikkje lagra", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// taught is the class with the given id, if the session is its teacher;
// it answers itself when it is not.
func (s *server) taught(w http.ResponseWriter, r *http.Request,
	id string) (class, bool) {
	konto := s.signedIn(w, r)
	if konto == "" {
		return class{}, false
	}
	c, ok := s.readClass(id)
	if !ok || c.Laerar != konto { // another's class is no class at all
		http.Error(w, "ukjend klasse", http.StatusNotFound)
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
	os.Remove(s.classCodeFile(c.Kode))
	os.Remove(s.classFile(id))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) putOut(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Elev string `json:"elev"`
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
	if s.without(id, c, in.Elev) != nil {
		http.Error(w, "kunne ikkje lagra", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pupil is what the teacher sees of one pupil.
type pupil struct {
	Elev      string         `json:"elev"` // the account, to take it out by
	Namn      string         `json:"namn,omitempty"`
	Lagra     string         `json:"lagra,omitempty"` // progress last kept
	Dagar     int            `json:"dagar"`           // days in a row
	SistDag   string         `json:"sistDag,omitempty"`
	Nivaa     int            `json:"nivaa"`
	Poeng     int            `json:"poeng"`
	Stjerner  int            `json:"stjerner"`
	Leksjonar map[string]int `json:"leksjonar,omitempty"` // records
	// what the pupil gets right and mixes up, as Gehørsanalyse reckons
	// it (its /elev.json); left out when it does not answer
	Analyse json.RawMessage `json:"analyse,omitempty"`
}

// progressKey is the game's own progress among the files of a document.
const progressKey = "/gehoer-lagra/gehoer/framgang.json"

// pupilOf reads what the teacher sees from the account's kept progress.
func (s *server) pupilOf(konto string) pupil {
	p := pupil{Elev: konto}
	file := s.progressFile(konto)
	if st, err := os.Stat(file); err == nil {
		p.Lagra = st.ModTime().UTC().Format(time.RFC3339)
	}
	var doc struct {
		Namn  string            `json:"namn"`
		Filer map[string]string `json:"filer"`
	}
	data, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(data, &doc) != nil {
		return p
	}
	p.Namn = doc.Namn
	var g struct {
		Stars      int            `json:"stars"`
		Scores     map[string]int `json:"scores"`
		XP         int            `json:"xp"`
		BestLevel  int            `json:"bestLevel"`
		StreakDays int            `json:"streakDays"`
		StreakLast string         `json:"streakLast"`
	}
	if json.Unmarshal([]byte(doc.Filer[progressKey]), &g) == nil {
		p.Dagar, p.SistDag = g.StreakDays, g.StreakLast
		p.Nivaa, p.Poeng, p.Stjerner = g.BestLevel, g.XP, g.Stars
		p.Leksjonar = g.Scores
	}
	p.Analyse = s.analysis(konto)
	return p
}

// analysis asks Gehørsanalyse, on the same machine, what the account
// gets right and mixes up; nil when it is not asked or does not answer.
func (s *server) analysis(konto string) json.RawMessage {
	if s.analyse == "" {
		return nil
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(s.analyse + "/elev.json?spelar=" +
		url.QueryEscape("@"+konto))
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
	pupils := make([]pupil, 0, len(c.Elevar))
	for _, e := range c.Elevar {
		pupils = append(pupils, s.pupilOf(e))
	}
	writeJSON(w, map[string]any{"id": id, "namn": c.Namn, "kode": c.Kode,
		"elevar": pupils})
}
