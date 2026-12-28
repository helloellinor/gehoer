package drill

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"gehoer/internal/files"
)

// Sending only the answers that the other side lacks. The logs grow at
// the end, so two who were in step have the same beginning:
//
//	the account   1 2 3 4 5 6
//	the device    1 2 3 4 5 6 7 8
//	sent                      7 8   after «6 lines with this checksum»
//
// The account tells how its logs begin, with a checksum at some places
// (Marks). The device finds the last place where its own log has the same
// checksum, and leaves out what is before it (Shorten). The account puts
// its own lines there again (Whole), and has then the very document that
// the device would have sent whole. So nothing else needs to know of
// this: not the merge, and not what is done when a reply is lost or the
// same is sent twice.
//
// The answer goes back the same way, with the device's log as the one
// known.
//
// A line is as LogLines gives it, so a packed log and a plain one of the
// same lines are the same here.
//
// Any other file, such as the cards, is left out when it is the very same
// on both sides, and else sent whole.

// Mark tells how a log begins: the checksum of its first lines. That of
// another file is of all of it, and has no lines.
type Mark struct {
	Lines int    `json:"lines,omitempty"`
	Sum   string `json:"sum"`
}

func markOf(content string) Mark {
	sum := sha256.Sum256([]byte(content))
	return Mark{0, base64.RawURLEncoding.EncodeToString(sum[:])}
}

// Marks are the marks of each file, the fewest lines first, by its name
// in the document.
type Marks map[string][]Mark

// Shortened is a document with the beginnings of its logs left out, and
// the files that are the same.
type Shortened struct {
	// Begins is what is left out of each file. One that is not here is
	// whole
	Begins   map[string]Mark `json:"begins,omitempty"`
	Document json.RawMessage `json:"document"`
}

// ErrOtherBeginning is when a log does not begin as the other side said:
// it has been changed since, and the marks must be asked for again.
var ErrOtherBeginning = errors.New("drill: the log begins otherwise")

// filesField is where the files lie in a document (document.Files).
const filesField = "filer"

func isLog(name string) bool { return strings.HasSuffix(name, ".jsonl") }

// MarksOf are the marks of the logs among the files of a document: at the
// end of each, and one line, two, four and so on before it. If the other
// side lacks the last hundred lines, or has some among them that are not
// here, no more than twice as many are sent as need be.
func MarksOf(content map[string]string) Marks {
	all := Marks{}
	for name, log := range content {
		if !isLog(name) {
			all[name] = []Mark{markOf(log)}
			continue
		}
		n := countLines(log)
		if n == 0 {
			continue
		}
		at := []int{n}
		for back := 1; back < n; back *= 2 {
			at = append(at, n-back)
		}
		slices.Reverse(at)
		all[name] = marksAt(log, at)
	}
	return all
}

// marksAt are the marks of a log after so many lines, the fewest first.
// Those beyond its end are left out.
func marksAt(log string, lines []int) []Mark {
	var all []Mark
	sum, n := sha256.New(), 0
	for line := range files.LogLines(log) { //nolint:errcheck // a line too
		if len(all) == len(lines) {
			break
		}
		sum.Write([]byte(line))
		sum.Write([]byte("\n"))
		n++
		for len(all) < len(lines) && lines[len(all)] == n {
			all = append(all, Mark{n,
				base64.RawURLEncoding.EncodeToString(sum.Sum(nil))})
		}
	}
	return all
}

// fields are a document's, and its files.
func fields(document []byte) (all map[string]json.RawMessage,
	content map[string]string, err error) {
	if err = json.Unmarshal(document, &all); err != nil {
		return nil, nil, err
	}
	if all == nil {
		return nil, nil, errors.New("drill: no document")
	}
	if all[filesField] != nil {
		err = json.Unmarshal(all[filesField], &content)
	}
	if content == nil {
		content = map[string]string{}
	}
	return all, content, err
}

// FilesIn are the files in a document, by their names there.
func FilesIn(document []byte) (map[string]string, error) {
	_, content, err := fields(document)
	return content, err
}

func withFiles(all map[string]json.RawMessage,
	content map[string]string) ([]byte, error) {
	data, err := json.Marshal(content)
	if err != nil {
		return nil, err
	}
	all[filesField] = data
	return json.Marshal(all)
}

// Shorten leaves out of a document the lines that the other side has.
func Shorten(document []byte, known Marks) (Shortened, error) {
	all, content, err := fields(document)
	if err != nil {
		return Shortened{}, err
	}
	s := Shortened{Begins: map[string]Mark{}}
	for name, log := range content {
		theirs := known[name]
		if !isLog(name) {
			if len(theirs) == 1 && theirs[0] == markOf(log) {
				s.Begins[name] = theirs[0]
				delete(content, name)
			}
			continue
		}
		if !rising(theirs) {
			continue
		}
		at := make([]int, len(theirs))
		for i, mark := range theirs {
			at[i] = mark.Lines
		}
		var same Mark
		for i, mark := range marksAt(log, at) {
			if mark == theirs[i] {
				same = mark
			}
		}
		if same.Lines == 0 {
			continue
		}
		var rest strings.Builder
		n := 0
		for line := range files.LogLines(log) { //nolint:errcheck // too
			if n++; n > same.Lines {
				rest.WriteString(line)
				rest.WriteByte('\n')
			}
		}
		s.Begins[name], content[name] = same, rest.String()
	}
	s.Document, err = withFiles(all, content)
	return s, err
}

// rising tells whether each mark is after more lines than the one before.
func rising(marks []Mark) bool {
	last := 0
	for _, mark := range marks {
		if mark.Lines <= last {
			return false
		}
		last = mark.Lines
	}
	return true
}

// Whole is the document that was shortened. own are the files that the
// marks were made of. It fails with ErrOtherBeginning when they don't
// begin so any longer.
func (s Shortened) Whole(own map[string]string) ([]byte, error) {
	all, content, err := fields(s.Document)
	if err != nil {
		return nil, err
	}
	if len(s.Begins) == 0 {
		return s.Document, nil
	}
	for name, begins := range s.Begins {
		if !isLog(name) {
			file, ok := own[name]
			if !ok || markOf(file) != begins {
				return nil, ErrOtherBeginning
			}
			content[name] = file
			continue
		}
		if begins.Lines <= 0 {
			return nil, ErrOtherBeginning
		}
		mark := marksAt(own[name], []int{begins.Lines})
		if len(mark) == 0 || mark[0] != begins {
			return nil, ErrOtherBeginning
		}
		var log strings.Builder
		n := 0
		for line := range files.LogLines(own[name]) { //nolint:errcheck // too
			if n++; n > begins.Lines {
				break
			}
			log.WriteString(line)
			log.WriteByte('\n')
		}
		log.WriteString(content[name])
		content[name] = log.String()
	}
	return withFiles(all, content)
}
