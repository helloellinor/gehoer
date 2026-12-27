package files

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// In a browser a saved file is one entry in localStorage, and adding a
// line means writing the whole entry again: the answer log, a line per
// answer, cost more with every answer given. So what is added goes into
// parts of at most partSize: the file "k" is the entry k, then k#1,
// k#2 … read back as one. The entry k itself never grows again, so a
// log saved before the parts came is kept as it was. The account page
// (web/account.js) joins the parts the same way before it sends them.

// partSize is the most an added-to part holds, in characters.
const partSize = 64 << 10

// keyStore is the browser's storage, one entry at a time. set reports
// whether the entry was stored; when not, the entry is as it was.
type keyStore interface {
	has(key string) bool
	get(key string) (string, bool)
	set(key, value string) bool
	remove(key string)
}

// parts reads, writes and adds to files kept in parts.
type parts struct {
	store keyStore
	last  map[string]int // the number of each file's last part
	// reserved is whether the reserve has been taken (keepReserve)
	reserved bool
	// packs is whether full parts are to be packed, asked before each
	// line (packparts.go); plain is, for each log, the part to look at
	// next, all before it being packed
	packs func() bool
	plain map[string]int
}

func partKey(key string, n int) string {
	return key + "#" + strconv.Itoa(n)
}

// lastPart is the number of the file's last part, 0 when it has none.
func (p *parts) lastPart(key string) int {
	if p.last == nil {
		p.last = map[string]int{}
	}
	n, known := p.last[key]
	// the account page may have put other files in place meanwhile
	if known && n > 0 {
		known = p.store.has(partKey(key, n))
	}
	if !known {
		n = 0
	}
	// the game in another tab may have gone on to a new part
	for p.store.has(partKey(key, n+1)) {
		n++
	}
	p.last[key] = n
	return n
}

// read gives the whole file, and whether there is one.
func (p *parts) read(key string) (string, bool) {
	v, ok := p.store.get(key)
	n := p.lastPart(key)
	if !ok && n == 0 {
		return "", false
	}
	for i := 1; i <= n; i++ {
		s, _ := p.store.get(partKey(key, i))
		v += s
	}
	return v, true
}

// The browser gives a site only so much room (Chrome 5 million
// characters, some 30 000 answers), and the logs fill it. The files
// written whole, the stars, the cards and the streak, are small and
// matter most, but they need a few characters more now and then too: in
// a full browser they were lost with the answers. So some room is taken
// in time, by an entry of nothing, and only these files may have it.
//
//	free    a log grows             a small file grows
//	yes     into the free room      into the free room
//	no      it is refused           into the reserve
const (
	reserveKey  = "gehoer-reserve"
	reserveSize = 128 << 10 // some 400 cards
)

// keepReserve takes the reserve, or as much of it as there is room for.
// It is asked before every line of a log, so it looks in the storage
// only once, and again when some of the reserve is used.
func (p *parts) keepReserve() {
	if p.reserved {
		return
	}
	p.reserved = true
	held, _ := p.store.get(reserveKey)
	n := len(held)
	for step := reserveSize; step > 0; step /= 2 {
		if n+step <= reserveSize && p.reserve(n+step) {
			n += step
		}
	}
}

// reserve makes the reserve n characters.
func (p *parts) reserve(n int) bool {
	return p.store.set(reserveKey, strings.Repeat(" ", n))
}

// write puts the whole file in place, as one entry, and reports whether
// it was stored. A file with no parts (every file written whole) keeps
// its old entry when not.
func (p *parts) write(key, value string) bool {
	for i := p.lastPart(key); i > 0; i-- {
		p.store.remove(partKey(key, i))
	}
	p.last[key] = 0
	stored := p.writeSmall(key, value)
	p.keepReserve()
	return stored
}

// remove takes the file away, with its parts.
func (p *parts) remove(key string) {
	for i := p.lastPart(key); i > 0; i-- {
		p.store.remove(partKey(key, i))
	}
	p.last[key] = 0
	p.store.remove(key)
}

// writeSmall stores the file, and when there is no room for it, makes
// some: first by leaving out the spaces that make it easy to read, then
// by the reserve, of which it takes just what it needs. What is left is
// still held, so no log can come between.
func (p *parts) writeSmall(key, value string) bool {
	if p.store.set(key, value) {
		return true
	}
	held, _ := p.store.get(reserveKey)
	var b bytes.Buffer
	if json.Compact(&b, []byte(value)) == nil {
		value = b.String()
		if p.store.set(key, value) {
			// the spaces have left some room: a first reserve
			p.reserved = held != ""
			return true
		}
	}
	old, there := p.store.get(key)
	need := len(value) - len(old)
	if !there {
		need += len(key)
	}
	if need < len(held) && p.reserve(len(held)-need) &&
		p.store.set(key, value) {
		return true
	}
	// all of it is the last there is to try; keepReserve takes back what
	// is not used
	p.store.remove(reserveKey)
	p.reserved = false
	return p.store.set(key, value)
}

// add puts value at the end of the file, writing one part only, and
// reports whether it was stored.
func (p *parts) add(key, value string) bool {
	p.packNext(key)
	p.keepReserve() // before the log can take the last of the room
	n := p.lastPart(key)
	old := ""
	if n > 0 {
		old, _ = p.store.get(partKey(key, n))
	}
	if n == 0 || len(old)+len(value) > partSize {
		n, old = n+1, ""
	}
	for !p.store.set(partKey(key, n), old+value) {
		// full: the reserve took what the last piece left. The first
		// three or four pieces in a browser that had none go to that
		if !p.packNext(key) {
			return false
		}
		p.keepReserve()
	}
	p.last[key] = n
	return true
}
