package main

// The addresses the program answers at. It asks no one who they are, so
// it must only be reached by those who may see everything: it listens on
// this machine alone unless -adresse says otherwise, and the game's
// server asks for a teacher (cmd/server/classes.go).

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"gehoer/internal/files"
)

// assets are the fonts and the pictures. The folder has the name of its
// route.
//
//go:embed hus
var assets embed.FS

// largestLog is the most that is taken in one request, in bytes. More is
// refused whole. A longer log is sent in parts (fetch.go).
const largestLog = 8 << 20

// site answers from the logs in the store. Each request reads them anew.
type site struct{ store *store }

// serve answers at the address until the program is stopped.
func serve(s *store, address string) {
	log.Printf("Gehørsanalyse på http://%s", address)
	log.Fatal(http.ListenAndServe(address, site{s}.routes()))
}

func (s site) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /hus/", http.FileServerFS(assets))
	mux.Handle("GET /{$}", s.page())
	mux.HandleFunc("GET /framlegg.json", s.suggestions)
	mux.HandleFunc("GET /elev.json", s.pupil)
	mux.HandleFunc("GET /pakka", packedVersion)
	mux.HandleFunc("POST /svar", s.receive)
	return mux
}

// analyse counts the logs of one player, or of all when player is "".
func (s site) analyse(player string) *analysis {
	return analyse(player, s.store.read(player))
}

// suggestions answers GET /framlegg.json?spelar=<name>, for a program
// that would choose what to ask. How hard the intervals are always comes
// from everyone: one player's answers are too few to tell.
func (s site) suggestions(w http.ResponseWriter, r *http.Request) {
	player := r.URL.Query().Get("spelar")
	out := s.analyse(player).Suggestions
	if player != "" {
		out.Hardest = s.analyse("").Suggestions.Hardest
	}
	writeJSON(w, out)
}

// packedVersion answers GET /pakka: the version of packed logs read
// here. The server asks before it lets any browser pack
// (cmd/server/packed.go).
func packedVersion(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, files.PackedVersion)
}

// receive answers POST /svar, which `analyse hent` sends (fetch.go):
//
//	?spelar=<name>&eining=<mac or telefon>
//	&fil=<svar.jsonl, bonus.jsonl or framgang.json>
//
// with the file as the body. The reply is how many lines were new, and in
// the header unreadHeader how many could not be read and were not kept.
// A file that is too large gets 413, and nothing of it is kept.
func (s site) receive(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	file := q.Get("fil")
	if file == "" {
		file = answersFile
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, largestLog))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "fila er for stor: ho kan vera 8 MB",
			http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	got, err := s.store.add(q.Get("spelar"), file, data, q.Get("eining"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if got.unread > 0 {
		w.Header().Set(unreadHeader, strconv.Itoa(got.unread))
	}
	fmt.Fprintf(w, "%d\n", got.added)
}

const unreadHeader = "Gehoer-Unread-Lines"

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	// it fails when the one who asked has gone away, and needs no more
	_ = json.NewEncoder(w).Encode(v)
}
