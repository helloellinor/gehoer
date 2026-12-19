package files

import "strconv"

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
	get(key string) (string, bool)
	set(key, value string) bool
	remove(key string)
}

// parts reads, writes and adds to files kept in parts.
type parts struct {
	store keyStore
	last  map[string]int // the number of each file's last part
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
		if _, ok := p.store.get(partKey(key, n)); !ok {
			known = false
		}
	}
	if !known {
		n = 0
		for {
			if _, ok := p.store.get(partKey(key, n+1)); !ok {
				break
			}
			n++
		}
		p.last[key] = n
	}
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

// write puts the whole file in place, as one entry, and reports whether
// it was stored. A file with no parts (every file written whole) keeps
// its old entry when not.
func (p *parts) write(key, value string) bool {
	for i := p.lastPart(key); i > 0; i-- {
		p.store.remove(partKey(key, i))
	}
	p.last[key] = 0
	return p.store.set(key, value)
}

// add puts value at the end of the file, writing one part only, and
// reports whether it was stored.
func (p *parts) add(key, value string) bool {
	n := p.lastPart(key)
	old := ""
	if n > 0 {
		old, _ = p.store.get(partKey(key, n))
	}
	if n == 0 || len(old)+len(value) > partSize {
		n, old = n+1, ""
	}
	if !p.store.set(partKey(key, n), old+value) {
		return false
	}
	p.last[key] = n
	return true
}
