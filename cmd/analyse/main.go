// Gehørsanalyse gathers the answers logged by Gehør and shows what the
// players get right and what they mix up, for each player and for all of
// them together.
//
//	analyse        the page on http://localhost:8440 (A = 440 Hz)
//	analyse hent   sends the logs of this Mac and the phone to it
//
// The way through the code, from the logs to the page:
//
//	store.go, answers.go, documents.go   the files, and their lines
//	analysis.go, tones.go                counted, for one player or all
//	suggestions.go                       what it says one should practise
//	players.go, visits.go, dropoff.go    the sections about people
//	serve.go, page.go, pupil.go          shown, as a page and as JSON
//	fetch.go                             `analyse hent`
//
// The names in the code are English. Those that others know it by are
// Nynorsk: the flags, the addresses, the JSON and the texts.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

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
		serve(&store{folder: *folder, server: *server,
			visits: *visits}, *address)
	default:
		fmt.Fprintln(os.Stderr, "bruk: analyse [hent|tenar]")
		os.Exit(2)
	}
}

// dataFolder is where the logs lie when -data is not given: data, beside
// the program.
func dataFolder() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	return "data"
}
