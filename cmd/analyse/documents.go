package main

// The documents of the game's server (cmd/server), which has one for
// each player in the web game: all the files the game keeps in their
// browser, in one JSON file.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// A player with an account is called "@" and the account's id here, and
// one without, a guest, "~" and the random id their browser made. So the
// first letter tells where the document lies, and no local player's
// name can be the same.
const (
	accountMark = "@"
	guestMark   = "~"
)

// documentFolders are where in the server's folder they lie.
var documentFolders = map[string]string{
	accountMark: "framgang",
	guestMark:   "gjester",
}

// documentID is what an account's or a guest's id can be. It is a file's
// name as well, so it can't lead out of the folder.
var documentID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

// document is what the server keeps of an account or a guest.
type document struct {
	// Name is what the player calls themself on the front page, or "".
	Name  string            `json:"namn"`
	Files map[string]string `json:"filer"`
}

// gameFolder is where the game keeps its files in the browser. The
// names in a document begin with it.
const gameFolder = "/gehoer-lagra/gehoer/"

// file is one of the game's files, empty when it is not there.
func (d document) file(name string) []byte {
	return []byte(d.Files[gameFolder+name])
}

// serverPlayers are the accounts and the guests.
func (s *store) serverPlayers() []string {
	return append(s.marked(accountMark), s.marked(guestMark)...)
}

// marked are the players with a document in the folder of the mark.
func (s *store) marked(mark string) []string {
	if s.server == "" {
		return nil
	}
	entries, _ := os.ReadDir(
		filepath.Join(s.server, documentFolders[mark]))
	var out []string
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if ok && documentID.MatchString(id) {
			out = append(out, mark+id)
		}
	}
	sort.Strings(out)
	return out
}

// document reads the document of an account («@…») or a guest («~…»).
// ok is false, and the document empty, when there is none, or it can't be
// read. player can't be "".
func (s *store) document(player string) (d document, ok bool) {
	folder, marked := documentFolders[player[:1]]
	if !marked || s.server == "" || !documentID.MatchString(player[1:]) {
		return document{}, false
	}
	path := filepath.Join(s.server, folder, player[1:]+".json")
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &d) != nil {
		return document{}, false
	}
	return d, true
}

// accountMade is when the account was made. It is the zero time when
// the account's file is missing or broken, and shown as unknown.
func (s *store) accountMade(id string) time.Time {
	var account struct {
		Made time.Time `json:"made"`
	}
	data, _ := os.ReadFile(
		filepath.Join(s.server, "kontoar", id+".json"))
	_ = json.Unmarshal(data, &account)
	return account.Made
}
