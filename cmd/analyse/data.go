package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Svar er éi line i svar.jsonl frå Gehør: eitt spursmål og svaret på det.
// Felta er dei same som answerRecord i ~/gehoer/game/cards.go.
type Svar struct {
	Time    time.Time `json:"time"`
	Kind    int       `json:"kind"`
	Shape   int       `json:"shape"`
	Chosen  int       `json:"chosen"`
	Style   int       `json:"style"`
	Root    int       `json:"root"`
	Millis  int       `json:"millis"`
	Replays int       `json:"replays"`
	Source  string    `json:"source"`
	Device  string    `json:"device,omitempty"`
	Midi    []int     `json:"midi,omitempty"`
}

// Bonus er éi line i bonus.jsonl: ein runde der den løynde tonen skal namngjevast.
// Felta er dei same som bonusRecord i ~/gehoer/game/cards.go.
type Bonus struct {
	Time   time.Time `json:"time"`
	Shape  int       `json:"shape"`
	Style  int       `json:"style"`
	Root   int       `json:"root"`
	Tone   string    `json:"tone"`
	Typed  string    `json:"typed"`
	Result string    `json:"result"`
	Millis int       `json:"millis"`
	Device string    `json:"device,omitempty"`
	Input  string    `json:"input,omitempty"`
	Midi   int       `json:"midi,omitempty"`
	Played int       `json:"played,omitempty"`
}

func (s Svar) nykel() string  { return fmt.Sprintf("%d/%d/%d", s.Time.UnixNano(), s.Kind, s.Shape) }
func (b Bonus) nykel() string { return fmt.Sprintf("%d/%d/%s", b.Time.UnixNano(), b.Shape, b.Tone) }

// Lager held loggane til alle spelarane, éi mappe per spelar:
// data/<spelar>/svar.jsonl og data/<spelar>/bonus.jsonl.
type Lager struct {
	mappe    string
	lagring  string // datamappa til Gehør-lagringa, eller tom
	besokSti string // besøksloggen frå framfor, eller tom
	mu       sync.Mutex
}

var spelarNamn = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

func (l *Lager) spelarar() []string {
	oppf, _ := os.ReadDir(l.mappe)
	var ut []string
	for _, o := range oppf {
		if o.IsDir() && spelarNamn.MatchString(o.Name()) {
			ut = append(ut, o.Name())
		}
	}
	sort.Strings(ut)
	return ut
}

// dokSpelarar er kontoane og gjestene i lagringa.
func (l *Lager) dokSpelarar() []string { return append(l.kontoar(), l.gjester()...) }

// alle er spelarane i data/, kontoane og gjestene i lagringa.
func (l *Lager) alle() []string { return append(l.spelarar(), l.dokSpelarar()...) }

// Spelarlista: kven som spelar, streaken deira og kor mykje dei har øvd.
func (l *Lager) Spelarliste(svar map[string][]Svar) []Spelar {
	no := time.Now()
	var ut []Spelar
	for _, namn := range l.alle() {
		sp := Spelar{Namn: namn, Kort: kortNamn(namn)}
		var fg framgang
		if k, ok := l.lesDok(namn); ok {
			if id, ok := strings.CutPrefix(namn, kontoMerke); ok {
				sp.Konto, sp.Laga = true, l.kontoLaga(id)
			} else {
				sp.Gjest = true
			}
			sp.SistLagra = k.Lagra
			if k.Namn != "" {
				sp.Kort = k.Namn // namnet spelaren valde på heimesida
			}
			// broken progress counts as none, as missing does
			fil := k.Filer[spelPrefiks+"framgang.json"]
			_ = json.Unmarshal([]byte(fil), &fg)
		} else {
			fil := filepath.Join(l.mappe, namn, "framgang.json")
			if data, err := os.ReadFile(fil); err == nil {
				_ = json.Unmarshal(data, &fg) // broken: none
			}
		}
		sp.Streak, sp.Lengd = streakNo(fg, no), fg.StreakDays
		sp.Stjerner, sp.XP, sp.Nivaa, sp.Spraak = fg.Stars, fg.XP, fg.BestLevel, fg.Lang
		dagar := map[string]bool{}
		for _, s := range svar[namn] {
			sp.Svar.legg(s.Shape == s.Chosen)
			dagar[s.Time.Format("2006-01-02")] = true
			if s.Time.After(sp.Sist) {
				sp.Sist = s.Time
			}
		}
		sp.Dagar = len(dagar)
		ut = append(ut, sp)
	}
	sort.Slice(ut, func(i, j int) bool { return ut[i].Sist.After(ut[j].Sist) })
	return ut
}

func lesLiner[T any](sti string) []T {
	f, err := os.Open(sti)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ut []T
	sk := bufio.NewScanner(f)
	sk.Buffer(make([]byte, 1<<20), 1<<20)
	for sk.Scan() {
		var v T
		if json.Unmarshal(sk.Bytes(), &v) == nil {
			ut = append(ut, v)
		}
	}
	return ut
}

// Les hentar loggane til éin spelar, eller til alle når spelar er tom.
func (l *Lager) Les(spelar string) (map[string][]Svar, map[string][]Bonus) {
	l.mu.Lock()
	defer l.mu.Unlock()
	svar, bonus := map[string][]Svar{}, map[string][]Bonus{}
	for _, s := range l.spelarar() {
		if spelar != "" && s != spelar {
			continue
		}
		svar[s] = lesLiner[Svar](filepath.Join(l.mappe, s, "svar.jsonl"))
		bonus[s] = lesLiner[Bonus](filepath.Join(l.mappe, s, "bonus.jsonl"))
	}
	for _, s := range l.dokSpelarar() {
		if spelar != "" && s != spelar {
			continue
		}
		if k, ok := l.lesDok(s); ok {
			svar[s] = tolk[Svar]([]byte(k.Filer[spelPrefiks+"svar.jsonl"]))
			bonus[s] = tolk[Bonus]([]byte(k.Filer[spelPrefiks+"bonus.jsonl"]))
		}
	}
	return svar, bonus
}

// LeggTil skriv nye liner til loggen til ein spelar. Liner som alt finst
// (same tid og same spursmål) vert hoppa over, so det er trygt å senda
// heile loggen om att. Svaret er kor mange som var nye.
func (l *Lager) LeggTil(spelar, fil string, data []byte, eining string) (int, error) {
	if !spelarNamn.MatchString(spelar) {
		return 0, fmt.Errorf("ugyldig spelarnamn")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	sti := filepath.Join(l.mappe, spelar, fil)
	if err := os.MkdirAll(filepath.Dir(sti), 0o755); err != nil {
		return 0, err
	}
	sett := map[string]bool{}
	var nye bytes.Buffer
	n := 0
	switch fil {
	case "svar.jsonl":
		for _, s := range lesLiner[Svar](sti) {
			sett[s.nykel()] = true
		}
		for _, s := range tolk[Svar](data) {
			if sett[s.nykel()] || s.Time.IsZero() {
				continue
			}
			if s.Device == "" {
				s.Device = eining
			}
			sett[s.nykel()] = true
			b, _ := json.Marshal(s)
			nye.Write(append(b, '\n'))
			n++
		}
	case "bonus.jsonl":
		for _, b := range lesLiner[Bonus](sti) {
			sett[b.nykel()] = true
		}
		for _, b := range tolk[Bonus](data) {
			if sett[b.nykel()] || b.Time.IsZero() {
				continue
			}
			if b.Device == "" {
				b.Device = eining
			}
			sett[b.nykel()] = true
			j, _ := json.Marshal(b)
			nye.Write(append(j, '\n'))
			n++
		}
	case "framgang.json":
		if !json.Valid(data) {
			return 0, fmt.Errorf("ugyldig framgang")
		}
		return 1, os.WriteFile(sti, data, 0o644)
	default:
		return 0, fmt.Errorf("ukjend fil %q", fil)
	}
	if n == 0 {
		return 0, nil
	}
	f, err := os.OpenFile(sti, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	_, err = f.Write(nye.Bytes())
	return n, err
}

func tolk[T any](data []byte) []T {
	var ut []T
	for _, line := range strings.Split(string(data), "\n") {
		var v T
		if json.Unmarshal([]byte(line), &v) == nil {
			ut = append(ut, v)
		}
	}
	return ut
}
