package files

import (
	"io"
	"strings"
)

// Packing the logs in the browser (packed.go), where they lie (parts.go).
//
// THE SWITCH. The game packs only when the page says so, and the page only
// says what the server answered on this visit (?pakka, web/account.js
// and cmd/server/packed.go): the version of packed logs that it and
// Gehørsanalyse read. No answer, no server or another version: nothing is
// packed. What is packed already is read all the same.
//
// A log's parts are packed the oldest first, one with each answer, before
// the answer is saved:
//
//	svar#1 packed   svar#2 packed   svar#3 plain   svar#4 grows
//	                                ↑ the next
//
// So opening the game costs nothing more, and in a browser that is full
// the answer has room. A part is replaced by one write of something
// shorter, which a full browser takes too, and which is done or not done,
// never half: it is unpacked and compared before. The last part is left,
// for it still grows.

// packNext packs the next plain piece of a log, and reports whether there
// was one.
func (p *parts) packNext(key string) bool {
	if p.packs == nil || !p.packs() {
		return false
	}
	if p.plain == nil {
		p.plain = map[string]int{}
	}
	last := p.lastPart(key)
	// The first time from 0, the log's own entry: from before the parts,
	// or from the server. Then from the first plain part.
	for i := p.plain[key]; i < last; i++ {
		p.plain[key] = i
		name := entryName(key, i)
		old, _ := p.store.get(name)
		if packed, ok := packFirst(old); ok {
			if !p.store.set(name, packed) {
				return false
			}
			p.reserved = false // there may be room for it now
			return true
		}
		if i == 0 {
			i = p.firstPlain(key, last) - 1
		}
	}
	p.plain[key] = last
	return false
}

// entryName is the entry of a log's part; part 0 is the log's own.
func entryName(key string, i int) string {
	if i == 0 {
		return key
	}
	return partKey(key, i)
}

// firstPlain is the first part that is not packed. They are packed in
// order, so it is found by halving: nine looks among 500 parts.
func (p *parts) firstPlain(key string, last int) int {
	lo, hi := 1, last
	for lo < hi {
		mid := (lo + hi) / 2
		if v, _ := p.store.get(partKey(key, mid)); IsPacked(v) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// packFirst packs the first run of plain lines in an entry that gains by
// it, at most a piece, and gives the entry as it then is.
func packFirst(entry string) (string, bool) {
	for at := 0; at < len(entry); {
		run := plainRun(entry[at:])
		if run == 0 { // a packed piece, or a line with no end
			n := strings.IndexByte(entry[at:], '\n')
			if n < 0 {
				return "", false
			}
			at += n + 1
			continue
		}
		lines := entry[at : at+run]
		if packed, ok := pack(lines); ok {
			back, err := unpack(packed)
			if err == nil && back == lines {
				return entry[:at] + packed + "\n" +
					entry[at+run:], true
			}
		}
		at += run
	}
	return "", false
}

// plainRun is how much of s, from its start, is whole lines that are not
// packed, at most a piece of them; 0 when the first line is none.
func plainRun(s string) int {
	n := 0
	for n < len(s) {
		end := strings.IndexByte(s[n:], '\n')
		if end < 0 || n+end+1 > partSize ||
			HasPacked(s[n:n+end]) {
			break
		}
		n += end + 1
	}
	return n
}

// logReader reads a log's lines, unpacked, one entry at a time and of it
// one piece at a time: a whole log unpacked is more than the memory holds.
type logReader struct {
	p     *parts
	key   string
	next  int    // the entry to read next
	last  int    // the last of them
	entry string // what is left of the one being read
	lines string // what is unpacked of it, not yet given
}

// open opens a log; false when there is none.
func (p *parts) open(key string) (*logReader, bool) {
	last := p.lastPart(key)
	if last == 0 && !p.store.has(key) {
		return nil, false
	}
	return &logReader{p: p, key: key, last: last}, true
}

func (r *logReader) Close() error { return nil }

func (r *logReader) Read(b []byte) (int, error) {
	for r.lines == "" {
		if r.entry != "" {
			r.lines, r.entry = firstLines(r.entry)
			continue
		}
		if r.next > r.last {
			return 0, io.EOF
		}
		r.entry, _ = r.p.store.get(entryName(r.key, r.next))
		r.next++
	}
	n := copy(b, r.lines)
	r.lines = r.lines[n:]
	return n, nil
}

// firstLines is the first lines of an entry, unpacked, and the rest of the
// entry. A damaged piece gives none; it is left where it lies.
func firstLines(entry string) (lines, rest string) {
	at := strings.Index(entry, packedName)
	if at < 0 {
		return entry, ""
	}
	// the plain lines before the first piece
	start := strings.LastIndexByte(entry[:at], '\n') + 1
	if start > 0 {
		return entry[:start], entry[start:]
	}
	line, rest, _ := strings.Cut(entry, "\n")
	one, joined := cutJoined(line)
	if joined != "" {
		rest = joined + "\n" + rest
	}
	if !IsPacked(one) {
		return one + "\n", rest
	}
	lines, err := unpack(one)
	if err != nil {
		var damaged Damaged
		damaged.Add(one, err)
		damaged.Log()
	}
	return lines, rest
}
