// Gehørsanalyse gathers the answers logged by Gehør and shows what the
// players get right and what they mix up, for each player and for all of
// them together.
//
//	analyse        the page on http://localhost:8440 (A = 440 Hz)
//	analyse hent   sends the logs of this Mac and the phone to it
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

//go:embed page.html
var pageSource string

// The fonts and the pictures. The folder has the name of its route.
//
//go:embed hus
var assets embed.FS

const defaultPlayer = "ellinorlinnea"

func main() {
	address := flag.String("adresse", "127.0.0.1:8440",
		"kvar tenaren lyttar")
	folder := flag.String("data", dataFolder(), "mappa med loggane")
	player := flag.String("spelar", defaultPlayer,
		"spelaren `hent` skriv til")
	server := flag.String("lagring", "",
		"datamappa til Gehør-lagringa "+
			"(på heim: ~/gehoer-lagring/data)")
	visits := flag.String("besok", "",
		"besøksloggen frå framfor "+
			"(på heim: ~/framfor-besok.jsonl)")
	to := flag.String("til", heim(), "tenaren `hent` sender til")
	flag.Parse()
	s := &store{folder: *folder, server: *server, visits: *visits}

	switch flag.Arg(0) {
	case "hent":
		if *to == "" {
			fmt.Fprintln(os.Stderr, "analyse: ingen tenar å "+
				"senda til. Gje -til http://<domene>:8440 "+
				"eller GEHOER_DOMAIN")
			os.Exit(2)
		}
		fetch(*to, *player)
	case "", "tenar":
		serve(s, *address)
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

// dataFolder is where the logs lie when -data is not given: data, beside
// the program.
func dataFolder() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	return "data"
}

// fetch reads Gehør's logs on this Mac and on the phone (over adb), and
// sends them to the page on heim.
func fetch(to, player string) {
	config, _ := os.UserConfigDir()
	for _, file := range []string{answersFile, tonesFile, progressFile} {
		path := filepath.Join(config, "gehoer", file)
		if data, err := os.ReadFile(path); err == nil {
			send(to, player, file, "mac", data)
		}
		data, err := exec.Command(adb(), "exec-out",
			"run-as", "no.gehoer",
			"cat", "files/gehoer/"+file).Output()
		if err != nil || len(data) == 0 ||
			strings.Contains(string(data), "run-as:") {
			fmt.Printf("telefon  %-14s ikkje å nå\n", file)
			continue
		}
		send(to, player, file, "telefon", data)
	}
}

// send posts one log, and prints how many lines were new.
func send(to, player, file, device string, data []byte) {
	address := to + "/svar?" + url.Values{
		"spelar": {player},
		"fil":    {file},
		"eining": {device},
	}.Encode()
	reply, err := http.Post(address, "application/x-ndjson",
		bytes.NewReader(data))
	if err != nil {
		fmt.Printf("%-8s %-14s feil: %v\n", device, file, err)
		return
	}
	defer reply.Body.Close()
	text, _ := io.ReadAll(reply.Body)
	fmt.Printf("%-8s %-14s %s\n", device, file,
		strings.TrimSpace(string(text))+" nye")
}

// serve answers at the address until the program is stopped.
func serve(s *store, address string) {
	page := template.Must(template.New("page").Funcs(template.FuncMap{
		"heat": func(n, most int) string {
			if n == 0 || most == 0 {
				return "transparent"
			}
			return fmt.Sprintf("color-mix(in oklab, "+
				"var(--feil) %d%%, transparent)",
				15+85*n/most)
		},
		"largest": func(matrix [][]int) int {
			most := 0
			for _, line := range matrix {
				for _, n := range line {
					most = max(most, n)
				}
			}
			return most
		},
		"dayHeight": func(s share, days []dayShare) int {
			most := 1
			for _, d := range days {
				most = max(most, d.Share.All)
			}
			return s.All * 100 / most
		},
		"visitHeight": func(d visitDay, days []visitDay) int {
			most := 1
			for _, x := range days {
				most = max(most, x.Guests)
			}
			return d.Guests * 100 / most
		},
		"short": func(name string) string {
			if d, ok := s.document(name); ok && d.Name != "" {
				return d.Name // the player chose it
			}
			return shortName(name)
		},
		"icon": func(name string) template.HTML {
			n := template.HTMLEscapeString(name)
			img := `<img class="ikon" alt="" ` +
				`src="/hus/sukker/` + n + `.png">`
			// empty glass is dark at night, as in the game
			if strings.HasSuffix(name, "-tom") {
				const night = `-natt.png" media="` +
					`(prefers-color-scheme: dark)">`
				return template.HTML(`<picture>` +
					`<source srcset="/hus/sukker/` + n +
					night + img + `</picture>`)
			}
			return template.HTML(img)
		},
		"clock": func(t time.Time) string {
			if t.IsZero() {
				return ""
			}
			return t.Local().Format("2.1. 15:04")
		},
		"seconds": func(millis int) string {
			return fmt.Sprintf("%.1f", float64(millis)/1000)
		},
		"period": func(a *analysis) string {
			if a.First.IsZero() {
				return ""
			}
			return a.First.Format("2.1.") + "–" +
				a.Last.Format("2.1.2006")
		},
	}).Parse(pageSource))

	mux := http.NewServeMux()
	mux.Handle("GET /hus/", http.FileServerFS(assets))

	// GET /pakka: the version of packed logs read here. The server asks
	// before it lets any browser pack (cmd/server/packed.go).
	mux.HandleFunc("GET /pakka",
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, files.PackedVersion)
		})

	// GET /?spelar=<name>: the page, for all without spelar.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter,
		r *http.Request) {
		player := r.URL.Query().Get("spelar")
		answers, rounds := s.read(player)
		a := analyse(player, answers, rounds)
		everyone := answers
		if player != "" {
			everyone, _ = s.read("")
		}
		a.Players = s.listPlayers(everyone)
		for _, p := range a.Players {
			if p.Streak > 0 {
				a.WithStreak++
			}
			if p.Answers.All > 0 {
				a.CameBack.add(p.Days >= 2)
			}
		}
		if player == "" {
			a.Visits = s.readVisits()
			a.DropOff = s.readDropOff()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, a); err != nil {
			log.Print(err)
		}
	})

	// GET /framlegg.json?spelar=<name>: the suggestions alone.
	mux.HandleFunc("GET /framlegg.json", func(w http.ResponseWriter,
		r *http.Request) {
		player := r.URL.Query().Get("spelar")
		answers, rounds := s.read(player)
		out := analyse(player, answers, rounds).Suggestions
		if player != "" {
			// how hard the shapes are always comes from everyone
			answers, rounds = s.read("")
			all := analyse("", answers, rounds)
			out.Hardest = all.Suggestions.Hardest
		}
		w.Header().Set("Content-Type", "application/json")
		// a page gone away needs no more
		_ = json.NewEncoder(w).Encode(out)
	})

	// GET /elev.json?spelar=@<account id>: what a teacher sees of one
	// pupil. The server asks for the teacher (cmd/server/classes.go):
	// how much the pupil has answered and when, each kind with its
	// shapes, and the five most common mix-ups of each.
	mux.HandleFunc("GET /elev.json", func(w http.ResponseWriter,
		r *http.Request) {
		player := r.URL.Query().Get("spelar")
		if player == "" { // never all at once here
			http.Error(w, "kven?", http.StatusBadRequest)
			return
		}
		answers, rounds := s.read(player)
		a := analyse(player, answers, rounds)
		type pupilShape struct {
			Name    string `json:"namn"`
			Right   int    `json:"rett"`
			All     int    `json:"alle"`
			Percent int    `json:"prosent"`
		}
		type pupilMixUp struct {
			Heard    string `json:"av"`
			Answered string `json:"med"`
			Times    int    `json:"gonger"`
		}
		type pupilKind struct {
			Name   string       `json:"namn"`
			Right  int          `json:"rett"`
			All    int          `json:"alle"`
			Shapes []pupilShape `json:"former"`
			MixUps []pupilMixUp `json:"blandar"`
		}
		out := struct {
			Answers int         `json:"tal"`
			First   string      `json:"fyrst,omitempty"`
			Last    string      `json:"sist,omitempty"`
			Kinds   []pupilKind `json:"slag"`
		}{Answers: a.Answers, Kinds: []pupilKind{}}
		if a.Answers > 0 {
			out.First = a.First.UTC().Format(time.RFC3339)
			out.Last = a.Last.UTC().Format(time.RFC3339)
		}
		for _, k := range a.Kinds {
			if k.Share.All == 0 {
				continue
			}
			kind := pupilKind{Name: k.Name, Right: k.Share.Right,
				All: k.Share.All, Shapes: []pupilShape{},
				MixUps: []pupilMixUp{}}
			for _, sh := range k.Shapes {
				if sh.Share.All > 0 {
					kind.Shapes = append(kind.Shapes,
						pupilShape{sh.Name,
							sh.Share.Right,
							sh.Share.All,
							sh.Share.Percent()})
				}
			}
			for i, m := range k.MixUps {
				if i == 5 {
					break
				}
				kind.MixUps = append(kind.MixUps, pupilMixUp{
					m.Heard, m.Answered, m.Times})
			}
			out.Kinds = append(out.Kinds, kind)
		}
		w.Header().Set("Content-Type", "application/json")
		// a page gone away needs no more
		_ = json.NewEncoder(w).Encode(out)
	})

	// POST /svar?spelar=<name>&fil=<svar.jsonl, bonus.jsonl or
	// framgang.json>&eining=<mac or telefon>, with the file as the body.
	// Lines that have come before are passed over.
	mux.HandleFunc("POST /svar", func(w http.ResponseWriter,
		r *http.Request) {
		q := r.URL.Query()
		file := q.Get("fil")
		if file == "" {
			file = answersFile
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n, err := s.add(q.Get("spelar"), file, data, q.Get("eining"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "%d\n", n)
	})

	log.Printf("Gehørsanalyse på http://%s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

// adb is the path of adb, also when it is not in PATH.
func adb() string {
	if path, err := exec.LookPath("adb"); err == nil {
		return path
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home,
		"Library/Android/sdk/platform-tools/adb")
}
