//go:build ignore

// evenout writes a copy of every Go file in which only the words of the
// code are left to tell two versions apart: comments are gone, the space
// between the words is the same everywhere, and every word says that it
// stands on line 1, column 1. scripts/program-diff.sh builds programs
// from such copies and compares them; run it, not this.
//
//	evenout [-nomarks] <commit or -> <folder>
//
// The files are taken from the commit, or for - from the folder this is
// run in, as they stand. Beside the copies it writes overlay.json, which
// tells go build to read them in place of the files here.
//
// All three are needed. Go keeps line numbers in the program. It also
// lets the line and column decide the order of some instructions. And
// cgo names its functions by a hash of the file's text.
//
// With -nomarks the words do not say where they stand: TinyGo does not
// see an //export with such a mark right after it.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	noMarks := flag.Bool("nomarks", false, "leave out the places")
	flag.Parse()
	if flag.NArg() != 2 {
		fail(fmt.Errorf("give a commit, or -, and a folder"))
	}
	from := flag.Arg(0)
	to, err := filepath.Abs(flag.Arg(1))
	fail(err)
	here, err := os.Getwd()
	fail(err)

	replace := map[string]string{}
	// a file that is only here is hidden from the build of the commit
	for _, name := range git("ls-files", "-co", "--exclude-standard",
		"*.go") {
		replace[filepath.Join(here, name)] = ""
	}
	for name, src := range files(from) {
		mark := "/*line " + filepath.Base(name) + ":1:1*/"
		if *noMarks {
			mark = ""
		}
		file := filepath.Join(to, name)
		fail(os.MkdirAll(filepath.Dir(file), 0o755))
		fail(os.WriteFile(file, evenOut(src, mark), 0o644))
		replace[filepath.Join(here, name)] = file
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replace})
	fail(err)
	fail(os.WriteFile(filepath.Join(to, "overlay.json"), overlay, 0o644))
}

// files are the Go files of a commit, or for - of this folder, by name.
func files(from string) map[string][]byte {
	all := map[string][]byte{}
	if from == "-" {
		for _, name := range git("ls-files", "-co",
			"--exclude-standard", "*.go") {
			src, err := os.ReadFile(name)
			if os.IsNotExist(err) {
				continue // deleted here, not yet committed
			}
			fail(err)
			all[name] = src
		}
		return all
	}
	for _, name := range git("ls-tree", "-r", "--name-only", from) {
		if strings.HasSuffix(name, ".go") {
			src, err := exec.Command("git", "show",
				from+":"+name).Output()
			fail(err)
			all[name] = src
		}
	}
	return all
}

// git runs git and gives the lines it writes.
func git(args ...string) []string {
	args = append([]string{"-c", "core.quotePath=false"}, args...)
	out, err := exec.Command("git", args...).Output()
	fail(err)
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// A word is a token of the code: a name, a number, a sign.
type word struct {
	from, to  int // where it stands in the file
	token     token.Token
	startsNew bool // it begins a new statement, on a new line
}

// evenOut is src with mark before every word and the same space between
// them. The head of the file is left as it is, down to the package's
// name, or to import "C": the comment above that is C code.
func evenOut(src []byte, mark string) []byte {
	words, head := split(src)
	var out bytes.Buffer
	end := 0
	for i, w := range words {
		between := src[end:w.from] // space and comments
		end = w.to
		if i < head {
			out.Write(between)
			out.Write(src[w.from:w.to])
			continue
		}
		if endsList(words[i:]) {
			continue
		}
		switch {
		case bytes.Contains(between, []byte("//go:")),
			bytes.Contains(between, []byte("//export")):
			out.Write(between) // said to the compiler
		case w.startsNew:
			out.WriteString("\n")
		default:
			out.WriteString(" ")
		}
		out.WriteString(mark)
		out.Write(src[w.from:w.to])
	}
	out.WriteString("\n")
	return out.Bytes()
}

// split is the words of src, and how many of them its head has.
func split(src []byte) (words []word, head int) {
	set := token.NewFileSet()
	file := set.AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, 0)
	head = 2 // package and its name
	last, startsNew := token.ILLEGAL, false
	for {
		pos, tok, text := s.Scan()
		if tok == token.EOF {
			return words, head
		}
		if last == token.IMPORT && text == `"C"` {
			head = len(words) + 1
		}
		last = tok
		if tok == token.SEMICOLON && text == "\n" {
			startsNew = true // Go puts it in where a line ends
			continue
		}
		if text == "" {
			text = tok.String()
		}
		from := file.Offset(pos)
		words = append(words,
			word{from, from + len(text), tok, startsNew})
		startsNew = false
	}
}

// endsList tells whether the first of words is the comma that a list
// needs after its last item when it is folded, and only then.
func endsList(words []word) bool {
	return len(words) > 1 && words[0].token == token.COMMA &&
		(words[1].token == token.RBRACE ||
			words[1].token == token.RPAREN)
}

// fail stops the program if err is one.
func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "evenout:", err)
		os.Exit(1)
	}
}
