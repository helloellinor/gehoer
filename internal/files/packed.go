package files

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"iter"
	"log"
	"strconv"
	"strings"
)

// The browser holds some 30 000 answers of a log, a line of JSON each.
// Packed they take a sixth of the room. A log is packed a piece at a
// time, and each piece is then one line of the same log:
//
//	gehoer-packed/1 65432 9f3c01ab 7L1rcxs5…
//	              │ │     │        └ the lines, deflated, in base64
//	              │ │     └ their checksum (CRC-32)
//	              │ └ how many bytes they are
//	              └ the version of all this
//
//	{"time":…}          {"time":…}
//	{"time":…}   →      gehoer-packed/1 …
//	  (400 more)        {"time":…}
//	{"time":…}
//
// It is not JSON, and that is on purpose: a reader from before this skips
// the line, as it does one that was cut short, and never counts it as an
// answer. It is also shorter than the 64K such a reader takes in a line.
//
// Everyone who reads a log goes through LogLines, which gives the lines
// back letter for letter, packed or not.

// PackedVersion is the version of packed logs written and read here.
const PackedVersion = "1"

const (
	packedName = "gehoer-packed/"
	// maxUnpacked is the most that is unpacked of one log, so that a
	// small file made with ill will can't fill the memory. A line costs
	// its length and lineCost: some 290 000 answers.
	maxUnpacked = 64 << 20
	lineCost    = 64
)

// Why a piece can't be unpacked. Its line is then to be kept as it is.
var (
	errPackedDamaged = errors.New("files: a packed piece is damaged")
	errPackedVersion = errors.New("files: a packed piece, newer format")
	errPackedTooMuch = errors.New("files: too much packed in one log")
)

// IsPacked tells whether a line of a log is a packed piece, whole or
// damaged.
func IsPacked(line string) bool {
	return strings.HasPrefix(line, packedName)
}

// HasPacked tells whether a log has any packed piece.
func HasPacked(content string) bool {
	return strings.Contains(content, packedName)
}

func checksum(lines []byte) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE(lines))
}

// pack packs whole lines, each ended, into one line, with no end. It
// reports false when nothing is won by it, or it is too much for a piece.
func pack(lines string) (string, bool) {
	if len(lines) > partSize || !strings.HasSuffix(lines, "\n") {
		return "", false
	}
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.DefaultCompression)
	if err == nil {
		_, err = io.WriteString(w, lines)
	}
	if err == nil {
		err = w.Close()
	}
	if err != nil {
		return "", false
	}
	packed := strings.Join([]string{packedName + PackedVersion,
		strconv.Itoa(len(lines)), checksum([]byte(lines)),
		base64.RawStdEncoding.EncodeToString(b.Bytes())}, " ")
	return packed, len(packed) < len(lines)
}

// unpack is the lines of a packed piece, just as they were, or an error.
func unpack(line string) (string, error) {
	version, rest, _ := strings.Cut(line[len(packedName):], " ")
	if version != PackedVersion {
		if n, err := strconv.Atoi(version); err != nil || n < 1 {
			return "", errPackedDamaged
		}
		return "", errPackedVersion
	}
	size, rest, _ := strings.Cut(rest, " ")
	sum, data, _ := strings.Cut(rest, " ")
	n, err := strconv.Atoi(size)
	if err != nil || n < 0 || n > partSize {
		return "", errPackedDamaged
	}
	deflated, err := base64.RawStdEncoding.DecodeString(data)
	if err != nil {
		return "", errPackedDamaged
	}
	// never more than it says, whatever it holds
	r := flate.NewReader(bytes.NewReader(deflated))
	lines, err := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if err != nil || len(lines) != n || checksum(lines) != sum {
		return "", errPackedDamaged
	}
	return string(lines), nil
}

// LogLines gives every line of a log, without its end, in order, and
// those of the packed pieces in their place. Empty lines are left out.
//
// A piece that can't be unpacked is given as it stands, with the reason:
// a reader skips it, and one that writes the log again must keep it, for
// it may be mended, or be of a newer format. No other line is lost by it,
// not even one that stands on the same line because an end is missing.
func LogLines(content string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		room := maxUnpacked
		for line := range strings.SplitSeq(content, "\n") {
			for line != "" {
				var one string
				one, line = cutJoined(line)
				if !givePiece(one, &room, yield) {
					return
				}
			}
		}
	}
}

// givePiece gives a plain line, or the lines of a packed piece, for which
// it takes of room. It reports whether to go on.
func givePiece(one string, room *int,
	yield func(string, error) bool) bool {
	if !IsPacked(one) {
		return yield(one, nil)
	}
	if *room <= 0 {
		return yield(one, errPackedTooMuch) // not even tried
	}
	lines, err := unpack(one)
	cost := len(lines) + lineCost*strings.Count(lines, "\n")
	if err == nil && cost > *room {
		*room = 0
		err = errPackedTooMuch
	}
	if errors.Is(err, errPackedDamaged) {
		*room -= partSize // it may have cost as much to find out
	}
	if err != nil {
		return yield(one, err)
	}
	*room -= cost
	for line := range strings.SplitSeq(lines, "\n") {
		if line != "" && !yield(line, nil) {
			return false
		}
	}
	return true
}

// ReadableLines is LogLines for one who only reads: a piece that can't be
// unpacked is left out, and the program's own log says so.
func ReadableLines(content string) iter.Seq[string] {
	return func(yield func(string) bool) {
		var damaged Damaged
		defer damaged.Log()
		for line, err := range LogLines(content) {
			if err != nil {
				damaged.Add(line, err)
			} else if !yield(line) {
				return
			}
		}
	}
}

// Damaged counts the pieces of one log that could not be unpacked. They
// are told of together: a file made with ill will can have a hundred
// thousand, and would fill the program's own log.
type Damaged struct {
	pieces, characters int
	first              error
}

// Add counts a piece that LogLines gave with a reason.
func (d *Damaged) Add(piece string, err error) {
	if d.pieces == 0 {
		d.first = err
	}
	d.pieces++
	d.characters += len(piece)
}

// Log says in the program's own log how many they were and why the first
// could not be unpacked, and nothing of what they hold.
func (d *Damaged) Log() {
	if d.pieces > 0 {
		log.Printf("%v (pieces set aside: %d, of %d characters)",
			d.first, d.pieces, d.characters)
	}
}

// cutJoined parts what has come to stand on one line because an end is
// missing: a piece cut off midway and the line after it, or a line cut
// off and the piece after it. All other lines are given whole.
//
//	gehoer-packed/1 65432 9f3c01ab 7L1r{"time":…}
//	                                   ↑
func cutJoined(line string) (one, rest string) {
	at := strings.Index(line, packedName)
	if at < 0 {
		return line, ""
	}
	if at > 0 {
		// a player may have typed the name: then it is whole JSON
		if len(line) <= longestJSON && json.Valid([]byte(line)) {
			return line, ""
		}
		return line[:at], line[at:]
	}
	// neither of these is ever in a whole piece. The second is looked
	// for only before the first: a line may have a hundred thousand of
	// the one and none of the other
	end := len(line)
	for _, next := range []string{packedName, "{"} {
		if i := strings.Index(line[1:end], next); i >= 0 {
			end = i + 1
		}
	}
	return line[:end], line[end:]
}

// longestJSON is the longest line that cutJoined tries to read as JSON.
// The game's are some 200 characters. Without an end to it, a long line
// made with ill will is read from each of its many cuts.
const longestJSON = 4 << 10

// PackLines is a log of these lines, packed: in pieces of at most
// partSize, but for the last lines, which are left as they are for more
// to be added after them. A piece that could not be unpacked keeps its
// place between the others, as it is. The same lines always give the
// same log.
func PackLines(lines iter.Seq[string]) string {
	var out, piece strings.Builder
	flush := func() {
		if packed, ok := pack(piece.String()); ok {
			out.WriteString(packed + "\n")
		} else {
			out.WriteString(piece.String())
		}
		piece.Reset()
	}
	for line := range lines {
		if IsPacked(line) {
			flush()
			out.WriteString(line + "\n")
			continue
		}
		if piece.Len()+len(line)+1 > partSize {
			flush()
		}
		piece.WriteString(line + "\n")
	}
	out.WriteString(piece.String())
	return out.String()
}
