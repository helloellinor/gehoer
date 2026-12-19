package main

// Dei andre kjeldene på heim: kontoane i Gehør-lagringa (cmd/lagring i
// ~/gehoer) og besøksloggen som framfor (~/snoggvev/framfor) skriv.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Ein spelar med konto i lagringa heiter "@" + kontoid-en.
const kontoMerke = "@"

// lagra er fila lagringa held for ein konto: alle filene spelet har lagra.
type lagra struct {
	Lagra time.Time         `json:"lagra"`
	Namn  string            `json:"namn"` // det spelaren valde på heimesida, eller tomt
	Filer map[string]string `json:"filer"`
}

// framgang er det analysen treng frå framgang.json i Gehør (progress i game/progress.go).
type framgang struct {
	Stars      int    `json:"stars"`
	XP         int    `json:"xp"`
	BestLevel  int    `json:"bestLevel"`
	StreakDays int    `json:"streakDays"`
	StreakLast string `json:"streakLast"`
	Freezes    int    `json:"freezes"`
	GoalDay    string `json:"goalDay"`
	GoalDone   int    `json:"goalDone"`
	Lang       string `json:"lang"`
}

const spelPrefiks = "/gehoer-lagra/gehoer/"

// Ein gjest (spelar utan konto) heiter "~" + id-en nettlesaren laga.
const gjestMerke = "~"

// Dokumenta i lagringa: kontoane i framgang/ («@<id>») og gjestene i
// gjester/ («~<id>», spelarar utan konto som sender under ein tilfeldig id).
var dokMapper = map[string]string{kontoMerke: "framgang", gjestMerke: "gjester"}

func (l *Lager) dokument(merke string) []string {
	if l.lagring == "" {
		return nil
	}
	oppf, _ := os.ReadDir(filepath.Join(l.lagring, dokMapper[merke]))
	var ut []string
	for _, o := range oppf {
		if id, ok := strings.CutSuffix(o.Name(), ".json"); ok {
			ut = append(ut, merke+id)
		}
	}
	sort.Strings(ut)
	return ut
}

func (l *Lager) kontoar() []string { return l.dokument(kontoMerke) }
func (l *Lager) gjester() []string { return l.dokument(gjestMerke) }

// lesDok les dokumentet til ein konto («@…») eller ein gjest («~…»).
func (l *Lager) lesDok(namn string) (lagra, bool) {
	var k lagra
	mappe, ok := dokMapper[namn[:1]]
	if !ok || l.lagring == "" {
		return k, false
	}
	data, err := os.ReadFile(filepath.Join(l.lagring, mappe, namn[1:]+".json"))
	if err != nil || json.Unmarshal(data, &k) != nil {
		return k, false
	}
	return k, true
}

// kontoLaga er når kontoen vart laga.
func (l *Lager) kontoLaga(id string) time.Time {
	var k struct {
		Made time.Time `json:"made"`
	}
	// no account file, or a broken one: the zero time, shown as unknown
	fil := filepath.Join(l.lagring, "kontoar", id+".json")
	data, _ := os.ReadFile(fil)
	_ = json.Unmarshal(data, &k)
	return k.Made
}

// Spelar er éi line i spelarlista.
type Spelar struct {
	Namn      string
	Kort      string
	Konto     bool
	Gjest     bool
	Laga      time.Time
	SistLagra time.Time
	Streak    int // den som gjeld no: 0 når han er broten
	Lengd     int // streakDays slik han står i fila
	Stjerner  int
	XP        int
	Nivaa     int
	Svar      Del
	Dagar     int
	Sist      time.Time
	Spraak    string
}

// streakNo gjev streaken som gjeld i dag: han lever um siste dagen var i
// dag eller i går (Gehør har frysingar, men dei vert brukte når spelaren
// kjem att, so ein dag til kan òg leva; det tel me ikkje).
func streakNo(f framgang, no time.Time) int {
	if f.StreakDays == 0 || f.StreakLast == "" {
		return 0
	}
	sist, err := time.ParseInLocation("2006-01-02", f.StreakLast, no.Location())
	if err != nil {
		return 0
	}
	dagar := int(no.Sub(sist).Hours() / 24)
	if dagar <= 1+f.Freezes {
		return f.StreakDays
	}
	return 0
}

func kortNamn(namn string) string {
	if _, ok := dokMapper[namn[:min(1, len(namn))]]; ok && len(namn) > 7 {
		return namn[:7]
	}
	return namn
}

// Besok er det framfor skriv for kvar opning av spelsida.
type Besok struct {
	Tid    time.Time `json:"tid"`
	Gjest  string    `json:"gjest"`
	Eining string    `json:"eining"`
	Stad   string    `json:"stad"`
	Fra    string    `json:"fra"`
}

type BesokDag struct {
	Dato     string
	Gjester  int
	Opningar int
}

type Besoksoversyn struct {
	IDag, IGaar int
	Dagar       []BesokDag
	Einingar    []Rad // Del.Alle = gjester
	Fra         []Rad
	Opningar    int
}

func (l *Lager) besok() *Besoksoversyn {
	if l.besokSti == "" {
		return nil
	}
	liner := lesLiner[Besok](l.besokSti)
	if len(liner) == 0 {
		return &Besoksoversyn{}
	}
	o := &Besoksoversyn{Opningar: len(liner)}
	gjester := map[string]map[string]bool{} // dato → gjester
	opn := map[string]int{}
	eining := map[string]map[string]bool{}
	fra := map[string]int{}
	for _, b := range liner {
		d := b.Tid.Local().Format("2006-01-02")
		if gjester[d] == nil {
			gjester[d] = map[string]bool{}
		}
		gjester[d][b.Gjest] = true
		opn[d]++
		if eining[b.Eining] == nil {
			eining[b.Eining] = map[string]bool{}
		}
		eining[b.Eining][d+b.Gjest] = true
		if b.Fra != "" {
			vert := b.Fra
			if i := strings.Index(vert, "://"); i >= 0 {
				vert = vert[i+3:]
			}
			vert, _, _ = strings.Cut(vert, "/")
			fra[vert]++
		}
	}
	var datoar []string
	for d := range gjester {
		datoar = append(datoar, d)
	}
	sort.Strings(datoar)
	for _, d := range datoar {
		o.Dagar = append(o.Dagar, BesokDag{d, len(gjester[d]), opn[d]})
	}
	no := time.Now()
	o.IDag = len(gjester[no.Format("2006-01-02")])
	o.IGaar = len(gjester[no.AddDate(0, 0, -1).Format("2006-01-02")])
	for _, e := range []string{"mobil", "nettbrett", "datamaskin"} {
		if n := len(eining[e]); n > 0 {
			o.Einingar = append(o.Einingar, Rad{e, Del{Alle: n}})
		}
	}
	for v, n := range fra {
		o.Fra = append(o.Fra, Rad{v, Del{Alle: n}})
	}
	sort.Slice(o.Fra, func(i, j int) bool { return o.Fra[i].Del.Alle > o.Fra[j].Del.Alle })
	return o
}
