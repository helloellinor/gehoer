package main

// Fråfall (Gehør, Sak 240): kor langt kvar økt i nettutgåva kom.
// Nettsida sender små hendingar til Gehør-lagringa (cmd/server/funnel.go
// i Gehør), som skriv dei i funnel/<dato>.jsonl i datamappa. Ei økt er
// eit tilfeldig merke som berre finst i minnet til sida: ei ny opning er
// ei ny økt. Kven som kjem att, syner spelarlista alt (Dagar, Kjem att).

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const fraafallDagar = 14 // så langt attende bolken ser

// Hending er éi line i funnel/<dato>.jsonl.
type Hending struct {
	Tid    time.Time `json:"t"`
	Okt    string    `json:"s"`
	Eining string    `json:"k"` // "finger" eller "mus"
	Namn   string    `json:"e"`
	Verdi  int       `json:"v"`
}

// okt er det éi økt kom til.
type okt struct {
	dato   string
	lastMs int // 0: lastinga vart aldri ferdig
	lyd    bool
	svar   int
	skjerm string // siste skjermen som vart opna
	bilete []int
}

// FraafallDag er éin dag i tabellen.
type FraafallDag struct {
	Dato                    string
	Opna, Lasta, Lyd, Svara int
	Lastetid, BileteISekund string // «–» når ingen
}

// Fraafall er bolken: dag for dag, og kvar øktene stogga.
type Fraafall struct {
	Dagar []FraafallDag
	Stopp []Rad // Del.Alle = økter som stogga der
}

// skjermord er skjermane slik bolken nemner dei.
var skjermord = map[string]string{
	"home": "Heim", "program": "Leksjonsliste", "exercise": "Øving",
	"result": "Resultat", "review_done": "Repetisjon ferdig",
	"stats": "Statistikk", "collection": "Samling",
	"game_over": "Spelet slutt", "settings": "Innstillingar",
	"rhythm": "Rytme", "step": "Tonestige", "key_sig": "Forteikn",
}

func midtverdi(v []int) int {
	if len(v) == 0 {
		return 0
	}
	c := append([]int{}, v...)
	sort.Ints(c)
	return c[len(c)/2]
}

// stoppa er kvar økta stogga, med ord.
func (o *okt) stoppa() string {
	switch {
	case o.skjerm != "" && skjermord[o.skjerm] != "":
		return skjermord[o.skjerm]
	case o.skjerm != "":
		return o.skjerm
	case o.lastMs > 0:
		return "Før fyrste skjerm"
	}
	return "Lasta ikkje ferdig"
}

// lokalDag er dagen t fell på her.
func lokalDag(t time.Time) string { return t.Local().Format("2006-01-02") }

// fraafall les hendingane dei siste dagane; nil utan lagring eller
// utan hendingar.
func (l *Lager) fraafall() *Fraafall {
	if l.lagring == "" {
		return nil
	}
	okter := map[string]*okt{}
	no := time.Now()
	for i := fraafallDagar - 1; i >= 0; i-- {
		namn := no.AddDate(0, 0, -i).UTC().Format("2006-01-02")
		sti := filepath.Join(l.lagring, "funnel", namn+".jsonl")
		for _, h := range lesLiner[Hending](sti) {
			o := okter[h.Okt]
			if o == nil {
				o = &okt{dato: lokalDag(h.Tid)}
				okter[h.Okt] = o
			}
			switch slag, arg, _ := strings.Cut(h.Namn, ":"); slag {
			case "load_done":
				o.lastMs = max(1, h.Verdi)
			case "sound":
				o.lyd = true
			case "answer":
				o.svar++
			case "screen":
				o.skjerm = arg
			case "fps":
				o.bilete = append(o.bilete, h.Verdi)
			}
		}
	}
	if len(okter) == 0 {
		return nil
	}

	type sum struct {
		d            FraafallDag
		last, bilete []int
	}
	dagar := map[string]*sum{}
	stopp := map[string]int{}
	for _, o := range okter {
		s := dagar[o.dato]
		if s == nil {
			s = &sum{d: FraafallDag{Dato: o.dato}}
			dagar[o.dato] = s
		}
		s.d.Opna++
		if o.lastMs > 0 {
			s.d.Lasta++
			s.last = append(s.last, o.lastMs)
		}
		if o.lyd {
			s.d.Lyd++
		}
		if o.svar > 0 {
			s.d.Svara++
		}
		if len(o.bilete) > 0 {
			s.bilete = append(s.bilete, midtverdi(o.bilete))
		}
		stopp[o.stoppa()]++
	}

	f := &Fraafall{}
	for _, s := range dagar {
		s.d.Lastetid, s.d.BileteISekund = "–", "–"
		if len(s.last) > 0 {
			sek := float64(midtverdi(s.last)) / 1000
			s.d.Lastetid = fmt.Sprintf("%.1f s", sek)
		}
		if len(s.bilete) > 0 {
			s.d.BileteISekund = fmt.Sprint(midtverdi(s.bilete))
		}
		f.Dagar = append(f.Dagar, s.d)
	}
	sort.Slice(f.Dagar, func(i, j int) bool {
		return f.Dagar[i].Dato > f.Dagar[j].Dato // nyaste fyrst
	})
	for namn, n := range stopp {
		f.Stopp = append(f.Stopp, Rad{Namn: namn, Del: Del{Alle: n}})
	}
	sort.Slice(f.Stopp, func(i, j int) bool {
		return f.Stopp[i].Del.Alle > f.Stopp[j].Del.Alle
	})
	return f
}
