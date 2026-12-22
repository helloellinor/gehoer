package main

import (
	"fmt"
	"sort"
	"time"
)

// Namna på det som vert spurt um, i same rekkjefylgje som shapes i
// internal/drill/programs.go. Held dei like når Gehør får nye.
var intervall = []string{
	"vesle sekund", "stor sekund", "vesle ters", "stor ters",
	"rein kvart", "tritonus", "rein kvint", "vesle sekst",
	"stor sekst", "vesle septim", "stor septim", "oktav",
}
var intervallKort = []string{"v2", "s2", "v3", "s3", "r4", "tt",
	"r5", "v6", "s6", "v7", "s7", "r8"}

var akkordar = []string{"dur", "moll", "forminska", "forstørra", "sus4", "sus2",
	"dominantseptim", "maj7", "moll7", "halvforminska", "forminska septim"}
var skalaer = []string{"dur", "naturleg moll", "harmonisk moll",
	"melodisk moll", "dorisk", "frygisk", "lydisk", "miksolydisk",
	"lokrisk", "durpentaton", "mollpentaton"}
var slagNamn = []string{"Intervall", "Akkordar", "Skalaer", "Tonetrinn"}
var maatar = []string{"oppover", "nedover", "samklang"}

func formNamn(slag, i int) string {
	var liste []string
	switch slag {
	case 0:
		liste = intervall
	case 1:
		liste = akkordar
	case 2:
		liste = skalaer
	case 3:
		return fmt.Sprintf("trinn %d", i+1)
	}
	if i >= 0 && i < len(liste) {
		return liste[i]
	}
	return fmt.Sprintf("nr. %d", i)
}

// Tenketid over eitt minutt er ein pause, ikkje tenking; ho vert ikkje
// rekna med.
const lengstTenking = 60000

// Del er ein brøk: kor mange rette av kor mange.
type Del struct{ Rett, Alle int }

func (d *Del) legg(rett bool) {
	d.Alle++
	if rett {
		d.Rett++
	}
}
func (d Del) Prosent() int {
	if d.Alle == 0 {
		return 0
	}
	return (d.Rett*100 + d.Alle/2) / d.Alle
}

// Form er det som er kjent um éi form (t.d. vesle sekst) i éin slag.
type Form struct {
	Namn    string
	Kort    string
	Alt     Del
	Maate   [3]Del
	Tenking int // median i millisekund
	tider   []int
}

// Forveksling: «høyrde Av, svara Med».
type Forveksling struct {
	Av, Med string
	Gonger  int
	Del     int // prosent av alle gonger Av vart spurt
}

type Rad struct {
	Namn string
	Del  Del
}

type Dag struct {
	Dato string
	Del  Del
}

type Tone struct {
	Namn                     string
	Stjerne, Sein, Feil, Hop int
	Vanlegaste               string // det oftast skrivne feilsvaret
	feil                     map[string]int
}

func (t Tone) Alle() int { return t.Stjerne + t.Sein + t.Feil + t.Hop }
func (t Tone) Prosent() int {
	if t.Alle() == 0 {
		return 0
	}
	return (t.Stjerne + t.Sein) * 100 / t.Alle()
}

// Slag samlar alt um éin slag spursmål (intervall, akkordar …).
type Slag struct {
	Namn    string
	Former  []*Form
	Matrise [][]int // [spurt][svara], berre når det er intervall
	Hoved   []string
	Fv      []Forveksling
	Alt     Del
}

// Analyse er alt sida syner for éin spelar eller for alle.
type Analyse struct {
	Spelar      string
	Spelarar    []string
	Tal         int
	Fyrst, Sist time.Time
	Slag        []*Slag
	Register    []Rad
	Gjenspel    []Rad
	Kjelder     []Rad
	Einingar    []Rad
	Dagar       []Dag
	Tonar       []*Tone
	Tonedel     Del
	Framlegg    Framlegg

	Folk    []player      // alle spelarane, med streak
	IStreak int           // spelarar med ein levande streak
	KjemAtt Del           // spelarar som har øvd minst to dagar
	Besok   *visitSummary // berre på sida for alle
	// how far the web game's sessions came (dropoff.go); only for all
	DropOff *dropOff
}

// Framlegg er det pedagogikken kan byggja på: kva ein bør øva mot kvarandre,
// og kor vanskelege formene er. Gehør kan lesa det som JSON (/framlegg.json).
type Framlegg struct {
	Spelar   string   `json:"spelar"`
	Kontrast []Par    `json:"kontrast"` // par som bør øvast mot kvarandre
	Vanske   []Vanske `json:"vanske"`   // intervalla, vanskelegast fyrst
	Svakaste string   `json:"svakaste"` // den svakaste måten å spela på
	Tonar    []string `json:"tonar"`    // tonenamn som oftast går gale
}

type Par struct {
	Spurt  int    `json:"spurt"`
	Svara  int    `json:"svara"`
	Namn   string `json:"namn"`
	Gonger int    `json:"gonger"`
}

type Vanske struct {
	Form     int     `json:"form"`
	Namn     string  `json:"namn"`
	Feil     float64 `json:"feil"` // feilprosent, kvar spelar vegen likt
	Spelarar int     `json:"spelarar"`
}

func median(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	return s[len(s)/2]
}

func register(rot int) string {
	switch {
	case rot < 21:
		return "djupt"
	case rot < 28:
		return "lågt"
	case rot < 35:
		return "midt"
	default:
		return "høgt"
	}
}

// Analyser reknar ut alt frå loggane. Spelar er "" for alle.
func Analyser(spelar string, svar map[string][]answer,
	bonus map[string][]toneRound, spelarar []string) *Analyse {
	a := &Analyse{Spelar: spelar, Spelarar: spelarar}
	slag := map[int]*Slag{}
	reg := map[string]*Del{}
	gjen := map[string]*Del{}
	kjelde := map[string]*Del{}
	eining := map[string]*Del{}
	dag := map[string]*Del{}

	for _, liste := range svar {
		for _, s := range liste {
			if s.Kind < 0 || s.Kind > 3 {
				continue
			}
			sl := slag[s.Kind]
			if sl == nil {
				sl = &Slag{Namn: slagNamn[s.Kind]}
				slag[s.Kind] = sl
			}
			for len(sl.Former) <= s.Shape {
				i := len(sl.Former)
				f := &Form{Namn: formNamn(s.Kind, i)}
				if s.Kind == 0 && i < len(intervallKort) {
					f.Kort = intervallKort[i]
				}
				sl.Former = append(sl.Former, f)
			}
			rett := s.Shape == s.Chosen
			f := sl.Former[s.Shape]
			f.Alt.legg(rett)
			sl.Alt.legg(rett)
			if s.Style >= 0 && s.Style < 3 {
				f.Maate[s.Style].legg(rett)
			}
			if s.Millis > 0 && s.Millis < lengstTenking {
				f.tider = append(f.tider, s.Millis)
			}
			if !rett && s.Chosen >= 0 {
				if s.Kind == 0 && s.Shape < 12 && s.Chosen < 12 {
					if sl.Matrise == nil {
						sl.Matrise = make([][]int, 12)
						for i := range sl.Matrise {
							sl.Matrise[i] = make([]int, 12)
						}
					}
					sl.Matrise[s.Shape][s.Chosen]++
				}
			}
			if s.Kind == 0 {
				legg(reg, register(s.Root), rett)
			}
			r := "0"
			if s.Replays == 1 {
				r = "1"
			} else if s.Replays > 1 {
				r = "2+"
			}
			legg(gjen, r, rett)
			if s.Source != "" {
				legg(kjelde, s.Source, rett)
			}
			if s.Device != "" {
				legg(eining, s.Device, rett)
			}
			legg(dag, s.Time.Format("2006-01-02"), rett)
			a.Tal++
			if a.Fyrst.IsZero() || s.Time.Before(a.Fyrst) {
				a.Fyrst = s.Time
			}
			if s.Time.After(a.Sist) {
				a.Sist = s.Time
			}
		}
	}

	// forvekslingar: talde frå alle slag, ikkje berre intervall
	feil := map[int]map[[2]int]int{}
	for _, liste := range svar {
		for _, s := range liste {
			if s.Shape != s.Chosen && s.Chosen >= 0 {
				if feil[s.Kind] == nil {
					feil[s.Kind] = map[[2]int]int{}
				}
				feil[s.Kind][[2]int{s.Shape, s.Chosen}]++
			}
		}
	}

	for k := 0; k < 4; k++ {
		sl := slag[k]
		if sl == nil {
			continue
		}
		for _, f := range sl.Former {
			f.Tenking = median(f.tider)
		}
		if sl.Matrise != nil {
			sl.Hoved = intervallKort
		}
		for p, n := range feil[k] {
			alle := 0
			if p[0] < len(sl.Former) {
				alle = sl.Former[p[0]].Alt.Alle
			}
			fv := Forveksling{Av: formNamn(k, p[0]),
				Med: formNamn(k, p[1]), Gonger: n}
			if alle > 0 {
				fv.Del = n * 100 / alle
			}
			sl.Fv = append(sl.Fv, fv)
		}
		sort.Slice(sl.Fv, func(i, j int) bool {
			if sl.Fv[i].Gonger != sl.Fv[j].Gonger {
				return sl.Fv[i].Gonger > sl.Fv[j].Gonger
			}
			return sl.Fv[i].Av < sl.Fv[j].Av
		})
		if len(sl.Fv) > 8 {
			sl.Fv = sl.Fv[:8]
		}
		a.Slag = append(a.Slag, sl)
	}

	a.Register = rader(reg, []string{"djupt", "lågt", "midt", "høgt"})
	a.Gjenspel = rader(gjen, []string{"0", "1", "2+"})
	a.Kjelder = rader(kjelde, []string{"leksjon", "spel", "fri", "repetisjon"})
	a.Einingar = rader(eining, []string{"mac", "telefon", "nett"})
	var dagar []string
	for d := range dag {
		dagar = append(dagar, d)
	}
	sort.Strings(dagar)
	for _, d := range dagar {
		a.Dagar = append(a.Dagar, Dag{d, *dag[d]})
	}

	tonar := map[string]*Tone{}
	for _, liste := range bonus {
		for _, b := range liste {
			t := tonar[b.Tone]
			if t == nil {
				t = &Tone{Namn: b.Tone, feil: map[string]int{}}
				tonar[b.Tone] = t
			}
			switch b.Result {
			case "stjerne":
				t.Stjerne++
			case "sein":
				t.Sein++
			case "feil":
				t.Feil++
				if b.Typed != "" {
					t.feil[b.Typed]++
				}
			case "hoppa":
				t.Hop++
			}
			a.Tonedel.legg(b.Result == "stjerne" || b.Result == "sein")
		}
	}
	for _, t := range tonar {
		best := 0
		for typed, n := range t.feil {
			if n > best || (n == best && typed < t.Vanlegaste) {
				best, t.Vanlegaste = n, typed
			}
		}
		a.Tonar = append(a.Tonar, t)
	}
	sort.Slice(a.Tonar, func(i, j int) bool {
		if a.Tonar[i].Prosent() != a.Tonar[j].Prosent() {
			return a.Tonar[i].Prosent() < a.Tonar[j].Prosent()
		}
		return a.Tonar[i].Namn < a.Tonar[j].Namn
	})

	a.Framlegg = lagFramlegg(spelar, a, feil[0], svar)
	return a
}

func legg(m map[string]*Del, k string, rett bool) {
	if m[k] == nil {
		m[k] = &Del{}
	}
	m[k].legg(rett)
}

func rader(m map[string]*Del, orden []string) []Rad {
	var ut []Rad
	sett := map[string]bool{}
	for _, k := range orden {
		if d := m[k]; d != nil {
			ut = append(ut, Rad{k, *d})
			sett[k] = true
		}
	}
	var resten []string
	for k := range m {
		if !sett[k] {
			resten = append(resten, k)
		}
	}
	sort.Strings(resten)
	for _, k := range resten {
		ut = append(ut, Rad{k, *m[k]})
	}
	return ut
}

func lagFramlegg(spelar string, a *Analyse, feil map[[2]int]int,
	svar map[string][]answer) Framlegg {
	fr := Framlegg{Spelar: spelar, Kontrast: []Par{},
		Vanske: []Vanske{}, Tonar: []string{}}

	// kontrastpar: forvekslingar som har skjedd minst to gonger, begge
	// vegar lagde saman
	samla := map[[2]int]int{}
	for p, n := range feil {
		lo, hi := p[0], p[1]
		if lo > hi {
			lo, hi = hi, lo
		}
		samla[[2]int{lo, hi}] += n
	}
	for p, n := range samla {
		if n >= 2 {
			namn := formNamn(0, p[0]) + " – " + formNamn(0, p[1])
			fr.Kontrast = append(fr.Kontrast, Par{
				Spurt: p[0], Svara: p[1],
				Namn: namn, Gonger: n,
			})
		}
	}
	sort.Slice(fr.Kontrast, func(i, j int) bool {
		if fr.Kontrast[i].Gonger != fr.Kontrast[j].Gonger {
			return fr.Kontrast[i].Gonger > fr.Kontrast[j].Gonger
		}
		return fr.Kontrast[i].Namn < fr.Kontrast[j].Namn
	})
	if len(fr.Kontrast) > 5 {
		fr.Kontrast = fr.Kontrast[:5]
	}

	// vanske: feilprosent per intervall, rekna per spelar og so snitta,
	// so ein flittig spelar ikkje veg tyngre enn ein som har øvd lite
	type sum struct {
		feil     float64
		spelarar int
	}
	vs := map[int]*sum{}
	for _, liste := range svar {
		per := map[int]*Del{}
		for _, s := range liste {
			if s.Kind != 0 || s.Shape >= 12 {
				continue
			}
			if per[s.Shape] == nil {
				per[s.Shape] = &Del{}
			}
			per[s.Shape].legg(s.Shape == s.Chosen)
		}
		for f, d := range per {
			if d.Alle < 3 {
				continue
			}
			if vs[f] == nil {
				vs[f] = &sum{}
			}
			vs[f].feil += 100 - float64(d.Rett*100)/float64(d.Alle)
			vs[f].spelarar++
		}
	}
	for f, s := range vs {
		fr.Vanske = append(fr.Vanske, Vanske{f, formNamn(0, f),
			float64(int(s.feil/float64(s.spelarar)*10)) / 10,
			s.spelarar})
	}
	sort.Slice(fr.Vanske, func(i, j int) bool {
		if fr.Vanske[i].Feil != fr.Vanske[j].Feil {
			return fr.Vanske[i].Feil > fr.Vanske[j].Feil
		}
		return fr.Vanske[i].Form < fr.Vanske[j].Form
	})

	// svakaste måten å spela på, for intervall
	var m [3]Del
	for _, sl := range a.Slag {
		if sl.Namn != slagNamn[0] {
			continue
		}
		for _, f := range sl.Former {
			for i := range m {
				m[i].Rett += f.Maate[i].Rett
				m[i].Alle += f.Maate[i].Alle
			}
		}
	}
	best, nok := 101, 0
	svak := ""
	for i, d := range m {
		if d.Alle >= 5 {
			nok++
			if d.Prosent() < best {
				best, svak = d.Prosent(), maatar[i]
			}
		}
	}
	if nok >= 2 { // berre når det er noko å samanlikna med
		fr.Svakaste = svak
	}

	for _, t := range a.Tonar {
		if t.Alle() >= 3 && t.Prosent() < 70 && len(fr.Tonar) < 5 {
			fr.Tonar = append(fr.Tonar, t.Namn)
		}
	}
	return fr
}
