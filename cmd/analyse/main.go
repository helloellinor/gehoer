// Gehørsanalyse samlar svarloggane frå Gehør og syner kva spelarane
// får til og kva dei blandar, for kvar spelar og for alle saman.
//
//	analyse            tenaren på http://localhost:8440 (A = 440 Hz)
//	analyse hent       hentar loggane frå Mac-en og telefonen inn i data/
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gehoer/internal/files"
)

//go:embed side.html
var sideKjelde string

//go:embed hus
var hus embed.FS

const standardSpelar = "ellinorlinnea"

func main() {
	adresse := flag.String("adresse", "127.0.0.1:8440", "kvar tenaren lyttar")
	mappe := flag.String("data", datamappe(), "mappa med loggane")
	spelar := flag.String("spelar", standardSpelar, "spelaren `hent` skriv til")
	lagring := flag.String("lagring", "",
		"datamappa til Gehør-lagringa "+
			"(på heim: ~/gehoer-lagring/data)")
	besok := flag.String("besok", "",
		"besøksloggen frå framfor "+
			"(på heim: ~/framfor-besok.jsonl)")
	til := flag.String("til", heim(), "tenaren `hent` sender til")
	flag.Parse()
	l := &Lager{mappe: *mappe, lagring: *lagring, besokSti: *besok}

	switch flag.Arg(0) {
	case "hent":
		if *til == "" {
			fmt.Fprintln(os.Stderr, "analyse: ingen tenar å "+
				"senda til. Gje -til http://<domene>:8440 "+
				"eller GEHOER_DOMAIN")
			os.Exit(2)
		}
		hent(*til, *spelar)
	case "", "tenar":
		tenar(l, *adresse)
	default:
		fmt.Fprintln(os.Stderr, "bruk: analyse [hent|tenar]")
		os.Exit(2)
	}
}

// domain is heim's, baked in at build time
// (go build -ldflags "-X main.domain=$GEHOER_DOMAIN")
var domain string

// heim is where `hent` sends to when -til is not given: Gehørsanalyse on
// heim, by the domain baked in, or else by GEHOER_DOMAIN; "": none.
func heim() string {
	d := domain
	if d == "" {
		d = os.Getenv("GEHOER_DOMAIN")
	}
	if d == "" {
		return ""
	}
	return "http://" + d + ":8440"
}

func datamappe() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	return "data"
}

// hent les loggane til Gehør på denne Mac-en og på telefonen (over adb)
// og sender dei til tenaren på heim.
func hent(til, spelar string) {
	conf, _ := os.UserConfigDir()
	for _, fil := range []string{"svar.jsonl", "bonus.jsonl", "framgang.json"} {
		sti := filepath.Join(conf, "gehoer", fil)
		if data, err := os.ReadFile(sti); err == nil {
			send(til, spelar, fil, "mac", data)
		}
		data, err := exec.Command(adb(), "exec-out",
			"run-as", "no.gehoer",
			"cat", "files/gehoer/"+fil).Output()
		if err != nil || len(data) == 0 ||
			strings.Contains(string(data), "run-as:") {
			fmt.Printf("telefon  %-14s ikkje å nå\n", fil)
			continue
		}
		send(til, spelar, fil, "telefon", data)
	}
}

func send(til, spelar, fil, eining string, data []byte) {
	u := til + "/svar?" + url.Values{
		"spelar": {spelar},
		"fil":    {fil},
		"eining": {eining},
	}.Encode()
	svar, err := http.Post(u, "application/x-ndjson", bytes.NewReader(data))
	if err != nil {
		fmt.Printf("%-8s %-14s feil: %v\n", eining, fil, err)
		return
	}
	defer svar.Body.Close()
	tekst, _ := io.ReadAll(svar.Body)
	fmt.Printf("%-8s %-14s %s\n", eining, fil,
		strings.TrimSpace(string(tekst))+" nye")
}

func tenar(l *Lager, adresse string) {
	side := template.Must(template.New("side").Funcs(template.FuncMap{
		"varme": func(n, maks int) string {
			if n == 0 || maks == 0 {
				return "transparent"
			}
			return fmt.Sprintf("color-mix(in oklab, "+
				"var(--feil) %d%%, transparent)",
				15+85*n/maks)
		},
		"maks": func(m [][]int) int {
			best := 0
			for _, r := range m {
				for _, v := range r {
					best = max(best, v)
				}
			}
			return best
		},
		"hogd": func(d Del, alle []Dag) int {
			maks := 1
			for _, x := range alle {
				maks = max(maks, x.Del.Alle)
			}
			return d.Alle * 100 / maks
		},
		"kort": func(namn string) string {
			if k, ok := l.lesDok(namn); ok && k.Namn != "" {
				return k.Namn // namnet spelaren valde på heimesida
			}
			return kortNamn(namn)
		},
		"ikon": func(namn string) template.HTML {
			n := template.HTMLEscapeString(namn)
			img := `<img class="ikon" alt="" src="/hus/sukker/` + n + `.png">`
			// tomt glas er mørkt um natta, som i spelet
			if strings.HasSuffix(namn, "-tom") {
				const natt = `-natt.png" media="` +
					`(prefers-color-scheme: dark)">`
				return template.HTML(`<picture>` +
					`<source srcset="/hus/sukker/` + n +
					natt + img + `</picture>`)
			}
			return template.HTML(img)
		},
		"tid": func(t time.Time) string {
			if t.IsZero() {
				return ""
			}
			return t.Local().Format("2.1. 15:04")
		},
		"gjhogd": func(d BesokDag, alle []BesokDag) int {
			maks := 1
			for _, x := range alle {
				maks = max(maks, x.Gjester)
			}
			return d.Gjester * 100 / maks
		},
		"sek": func(ms int) string {
			return fmt.Sprintf("%.1f", float64(ms)/1000)
		},
		"dato": func(a *Analyse) string {
			if a.Fyrst.IsZero() {
				return ""
			}
			return a.Fyrst.Format("2.1.") + "–" + a.Sist.Format("2.1.2006")
		},
	}).Parse(sideKjelde))

	mux := http.NewServeMux()
	mux.Handle("GET /hus/", http.FileServerFS(hus))

	// GET /pakka: the version of packed logs read here. The server asks
	// before it lets any browser pack (cmd/server/packed.go).
	mux.HandleFunc("GET /pakka",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, files.PackedVersion)
		})

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		spelar := r.URL.Query().Get("spelar")
		svar, bonus := l.Les(spelar)
		a := Analyser(spelar, svar, bonus, l.alle())
		alleSvar := svar
		if spelar != "" {
			alleSvar, _ = l.Les("")
		}
		a.Folk = l.Spelarliste(alleSvar)
		for _, sp := range a.Folk {
			if sp.Streak > 0 {
				a.IStreak++
			}
			if sp.Svar.Alle > 0 {
				a.KjemAtt.legg(sp.Dagar >= 2)
			}
		}
		if spelar == "" {
			a.Besok = l.besok()
			a.DropOff = l.readDropOff()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := side.Execute(w, a); err != nil {
			log.Print(err)
		}
	})

	mux.HandleFunc("GET /framlegg.json", func(w http.ResponseWriter,
		r *http.Request) {
		spelar := r.URL.Query().Get("spelar")
		svar, bonus := l.Les(spelar)
		fr := Analyser(spelar, svar, bonus, nil).Framlegg
		if spelar != "" {
			// vanskeordninga skal alltid koma frå alle spelarane
			alleSvar, alleBonus := l.Les("")
			fr.Vanske = Analyser("", alleSvar, alleBonus, nil).Framlegg.Vanske
		}
		w.Header().Set("Content-Type", "application/json")
		// a page gone away needs no more
		_ = json.NewEncoder(w).Encode(fr)
	})

	// GET /elev.json?spelar=@<kontoid>: det ein lærar ser um éin elev
	// (lærarsida til Gehør; lagringa spør for læraren,
	// cmd/server/classes.go): kor mykje eleven har svara og når, kvar slag
	// med formene sine, og dei fem vanlegaste forvekslingane i kvar.
	mux.HandleFunc("GET /elev.json", func(w http.ResponseWriter,
		r *http.Request) {
		spelar := r.URL.Query().Get("spelar")
		if spelar == "" { // aldri alle på éin gong her
			http.Error(w, "kven?", http.StatusBadRequest)
			return
		}
		svar, bonus := l.Les(spelar)
		a := Analyser(spelar, svar, bonus, nil)
		type form struct {
			Namn    string `json:"namn"`
			Rett    int    `json:"rett"`
			Alle    int    `json:"alle"`
			Prosent int    `json:"prosent"`
		}
		type blanding struct {
			Av     string `json:"av"`
			Med    string `json:"med"`
			Gonger int    `json:"gonger"`
		}
		type slag struct {
			Namn    string     `json:"namn"`
			Rett    int        `json:"rett"`
			Alle    int        `json:"alle"`
			Former  []form     `json:"former"`
			Blandar []blanding `json:"blandar"`
		}
		ut := struct {
			Tal   int    `json:"tal"`
			Fyrst string `json:"fyrst,omitempty"`
			Sist  string `json:"sist,omitempty"`
			Slag  []slag `json:"slag"`
		}{Tal: a.Tal, Slag: []slag{}}
		if a.Tal > 0 {
			ut.Fyrst = a.Fyrst.UTC().Format(time.RFC3339)
			ut.Sist = a.Sist.UTC().Format(time.RFC3339)
		}
		for _, s := range a.Slag {
			if s.Alt.Alle == 0 {
				continue
			}
			sl := slag{Namn: s.Namn, Rett: s.Alt.Rett, Alle: s.Alt.Alle,
				Former: []form{}, Blandar: []blanding{}}
			for _, f := range s.Former {
				if f.Alt.Alle > 0 {
					sl.Former = append(sl.Former, form{f.Namn,
						f.Alt.Rett, f.Alt.Alle, f.Alt.Prosent()})
				}
			}
			for i, fv := range s.Fv {
				if i == 5 {
					break
				}
				sl.Blandar = append(sl.Blandar,
					blanding{fv.Av, fv.Med, fv.Gonger})
			}
			ut.Slag = append(ut.Slag, sl)
		}
		w.Header().Set("Content-Type", "application/json")
		// a page gone away needs no more
		_ = json.NewEncoder(w).Encode(ut)
	})

	// POST /svar?spelar=<namn>&fil=svar.jsonl|bonus.jsonl
	//	&eining=<mac|telefon|nett>
	// med JSON-liner i kroppen. Liner som alt er komne, vert hoppa over.
	mux.HandleFunc("POST /svar", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		fil := q.Get("fil")
		if fil == "" {
			fil = "svar.jsonl"
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n, err := l.LeggTil(q.Get("spelar"), fil, data, q.Get("eining"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "%d\n", n)
	})

	log.Printf("Gehørsanalyse på http://%s", adresse)
	log.Fatal(http.ListenAndServe(adresse, mux))
}

// adb finn adb sjølv om han ikkje står i PATH.
func adb() string {
	if sti, err := exec.LookPath("adb"); err == nil {
		return sti
	}
	heim, _ := os.UserHomeDir()
	return filepath.Join(heim, "Library/Android/sdk/platform-tools/adb")
}
