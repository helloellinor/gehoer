package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const catalogHead = `package game

// The game's texts: each as written in the code (nn), and as shown in
// bokmål (nb) and English (en). Change the nb and en lines here to
// rewrite a text. The nn line is the key: it must stay as the code has
// it, and nynorsk itself is rewritten where the code has the text.
// «?» marks an English text that looks unfinished. %d, %s and the like
// stand for a number or a word the game puts in; keep them.
//
// Made by cmd/texts, which keeps what is here and adds what is new:
//
//	go run ./cmd/texts -catalog > new.go
//	mv new.go internal/game/catalog_texts.go

var catalog = []wholeText{`

// printCatalog writes internal/game/catalog_texts.go: each text whole,
// as the game shows it now in the three languages. What the file
// already holds comes back out as it was (the game reads it), so
// running this again keeps every change made by hand.
func printCatalog(all []text, nb, en []string) {
	os.Stdout.WriteString(catalogHead)
	last := ""
	for i, t := range all {
		if t.file != last {
			fmt.Printf("\n\t// ---- %s ----\n", t.file)
			last = t.file
		}
		fmt.Println()
		if strings.ContainsAny(en[i], "æøåÆØÅ") || en[i] == t.s {
			fmt.Println("\t// ?")
		}
		fmt.Println("\t{")
		fmt.Println("\t\tnn:", strconv.Quote(t.s)+",")
		fmt.Println("\t\tnb:", strconv.Quote(nb[i])+",")
		fmt.Println("\t\ten:", strconv.Quote(en[i])+",")
		fmt.Println("\t},")
	}
	fmt.Println("}")
}
