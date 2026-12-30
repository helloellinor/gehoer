package main

// An app sends only the answers that the account lacks
// (internal/drill/accountlines.go). Two routes beside «framgang», which
// is as it was for the browsers:
//
//	GET progress/marks   how the account's logs begin
//	PUT progress/added   {begins, document}, gzipped: the document
//	                     without the lines before the marks
//
//	204  the account has it, and nothing more
//	200  {newer, begins, document, bot}: as PUT framgang answers, with
//	     the newer document in it, shortened too
//	409  the logs here begin otherwise by now: ask for the marks again
//	413  too much, alone or together with what is kept. In the last
//	     case it is laid beside that
//	503  too much at once: again when Retry-After says (load.go)
//
// What is sent is made whole, and then goes the way of every upload
// (keepProgress). So the same sent twice, or sent again because the
// answer was lost, changes nothing.
//
// A server from before this answers 404 to both, and the app sends all
// of it to «framgang».
//
// The limits are apart, for a little gzip can hold a great deal:
//
//	maxSize    what is sent, as it is sent; and what is kept, as it is
//	           kept
//	maxPlain   the same with nothing packed
//
// A document larger than maxSize is kept with its logs packed, when that
// is turned on (-pack) and all who read them can (packed.go).

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gehoer/internal/drill"
	saved "gehoer/internal/files"
)

// maxPlain is some 160 000 answers. To merge that many takes a few
// hundred MB, so each is made whole in turn (load.go).
const maxPlain = drill.MostPlain

// marksPerMin is how often one address may ask for marks. An app asks once
// for each time it sends, and a class has one address.
const marksPerMin = 2 * perMin

// nearlyFull is when an account's progress is told of in the log, for
// each MB from there: past maxSize it needs -pack, which can't be undone.
// Half the limit, for the browsers are full before the server is: one
// holds some 30 000 answers, 6 MB here, until it may pack them too.
const nearlyFull = maxSize / 2

// tellIfNearlyFull tells the server's log, once, as an account's progress
// grows past a whole MB from nearlyFull on. Whose it is it does not say.
func (s *server) tellIfNearlyFull(before, now int) {
	const mb = 1 << 20
	if now < nearlyFull || now/mb <= before/mb {
		return
	}
	packing := "off: past the limit it will be refused"
	if s.pack {
		packing = "on"
	}
	log.Printf("NEARLY FULL: an account's progress is now %.1f MB, and "+
		"the limit is %d MB; packing (-pack) is %s",
		float64(now)/mb, maxSize/mb, packing)
}

// tellHowManyNearlyFull tells the same of those who are past it already
// when the server starts: tellIfNearlyFull has nothing on them until the
// next whole MB. It asks for the sizes only, and reads no progress.
func (s *server) tellHowManyNearlyFull() {
	folder := filepath.Join(s.dir, "framgang")
	entries, err := os.ReadDir(folder)
	if err != nil {
		log.Printf("can't tell who is nearly full: %v", cause(err))
		return
	}
	n, largest := 0, int64(0)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue // half written (saveWhole)
		}
		info, err := e.Info()
		if err == nil && info.Size() >= nearlyFull {
			n, largest = n+1, max(largest, info.Size())
		}
	}
	if n == 0 {
		return
	}
	const mb = 1 << 20
	log.Printf("NEARLY FULL: at the start, accounts past %d MB: %d. The "+
		"largest is %.1f MB, and the limit is %d MB", nearlyFull/mb, n,
		float64(largest)/mb, maxSize/mb)
}

func (s *server) progressMarks(w http.ResponseWriter, r *http.Request) {
	accountID := s.mayProgress(w, r)
	if accountID == "" {
		return
	}
	if !s.within("marks "+address(r), marksPerMin) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	marks, err := s.marksOf(accountID)
	if err != nil {
		refuse(w, err)
		return
	}
	writeJSON(w, marks)
}

func (s *server) marksOf(accountID string) (drill.Marks, error) {
	done, err := s.turn(accountID)
	if err != nil {
		return nil, err
	}
	defer done()
	own, err := s.keptFiles(accountID)
	if err != nil {
		return nil, fault{err}
	}
	return drill.MarksOf(own), nil
}

// keptFiles are the files in the account's document; none when there is
// no document, or one that can't be read.
func (s *server) keptFiles(accountID string) (map[string]string, error) {
	data, err := os.ReadFile(s.progressFile(accountID))
	if isFault(err) {
		return nil, err
	}
	d, err := readDocument(data)
	if err != nil {
		return nil, nil //nolint:nilerr // then all of it is sent
	}
	return d.files, nil
}

func (s *server) putAdded(w http.ResponseWriter, r *http.Request) {
	accountID := s.mayProgress(w, r)
	if accountID == "" {
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	packed, done, err := s.readUpload(r, maxSize)
	defer done()
	if err != nil {
		refuse(w, err)
		return
	}
	reply, err := s.takeAdded(r, accountID, packed)
	if err != nil {
		refuse(w, err)
		return
	}
	defer reply.done()
	if reply.body == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if reply.gzipped {
		w.Header().Set("Content-Encoding", "gzip")
	}
	// the status is sent; a client gone away needs nothing more
	_, _ = w.Write(reply.body)
}

// takeAdded keeps what was sent, and gives what is to be answered, nil
// when there is nothing. As in takeUpload, the next in turn need not wait
// until that is sent.
func (s *server) takeAdded(r *http.Request, accountID string,
	packed []byte) (out packedReply, err error) {
	done, err := s.turn(accountID)
	if err != nil {
		return out, err
	}
	defer done()
	added, err := readAdded(packed)
	if err != nil {
		return out, err
	}
	body, err := s.madeWhole(accountID, added)
	if err != nil {
		return out, err
	}
	k, order, err := s.keepSent(accountID, upload{body: body,
		sentBy: s.partName(r), noSettings: true})
	if err != nil {
		return out, err
	}
	if !k.stands && !k.newer {
		// it lies beside what is kept (guard.go), so nothing is lost,
		// but the account does not have it, and the app is to show
		// that. Most often the two together are too large
		return out, errTooLarge
	}
	out.done = func() {}
	if !k.newer && order == "" {
		return out, nil
	}
	reply := addedReply{Newer: k.newer, Repair: order}
	if k.newer {
		// it is kept by now. Without the document here, the device
		// asks «framgang» for it
		short, err := shortReply(k.content, body)
		if err != nil {
			log.Printf("could not shorten the answer: %v", err)
		} else {
			reply.Shortened = &short
		}
	}
	return s.packReply(r, reply)
}

// packedReply is an answer as it goes over the net. It may be large, and
// lie here for as long as a slow phone takes to fetch it. So it is packed,
// and takes room as the uploads do, until done is called.
type packedReply struct {
	body    []byte // nil: nothing to say
	gzipped bool
	done    func()
}

func (s *server) packReply(r *http.Request, reply addedReply) (
	packedReply, error) {
	gzipped := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
	body, err := packJSON(reply, gzipped)
	if err != nil {
		return packedReply{}, fault{err}
	}
	from, size := address(r), cap(body)
	if s.uploads.take(from, size) {
		return packedReply{body, gzipped,
			func() { s.uploads.give(from, size) }}, nil
	}
	// no room for it: the device is told that there is something newer,
	// and asks «framgang» for it
	reply.Shortened = nil
	body, err = packJSON(reply, gzipped)
	if err != nil {
		return packedReply{}, fault{err}
	}
	return packedReply{body, gzipped, func() {}}, nil
}

func packJSON(v any, gzipped bool) ([]byte, error) {
	var out bytes.Buffer
	if !gzipped {
		err := json.NewEncoder(&out).Encode(v)
		return out.Bytes(), err
	}
	z := gzip.NewWriter(&out)
	err := json.NewEncoder(z).Encode(v)
	if closed := z.Close(); err == nil {
		err = closed
	}
	return out.Bytes(), err
}

type addedReply struct {
	Newer  bool   `json:"newer,omitempty"`
	Repair string `json:"bot,omitempty"`
	*drill.Shortened
}

// shortReply is what is kept, without what the device just sent.
func shortReply(content, sent []byte) (drill.Shortened, error) {
	theirs, err := drill.FilesIn(sent)
	if err != nil {
		return drill.Shortened{}, err
	}
	return drill.Shorten(content, drill.MarksOf(theirs))
}

// readAdded unpacks what was sent, never more than maxPlain of it.
func readAdded(packed []byte) (added drill.Shortened, err error) {
	if len(packed) > maxSize {
		return added, errTooLarge
	}
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return added, err
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxPlain+1))
	if len(plain) > maxPlain {
		return added, errTooLarge
	}
	if err == nil && commasOutside(plain) > mostEntries {
		err = errTooLarge
	}
	if err == nil {
		err = json.Unmarshal(plain, &added)
	}
	return added, err
}

// madeWhole is the document that the device has, as it is to be kept.
// Hold the account's lock.
func (s *server) madeWhole(accountID string,
	added drill.Shortened) ([]byte, error) {
	own, err := s.keptFiles(accountID)
	if err != nil {
		return nil, fault{err}
	}
	whole, err := added.Whole(own)
	if err != nil {
		return nil, err
	}
	if len(whole) > maxPlain {
		return nil, errTooLarge
	}
	packed := false
	for name, content := range own {
		packed = packed || strings.HasSuffix(name, logEnd) &&
			saved.HasPacked(content)
	}
	// packed where it was: a browser may have no room for it plain
	if !packed && len(whole) <= maxSize {
		return whole, nil
	}
	if !packed && !s.mayPack() {
		return nil, errTooLarge
	}
	whole, err = packLogs(whole)
	if err == nil && len(whole) > maxSize {
		err = errTooLarge
	}
	return whole, err
}

// packLogs is a document with its logs packed.
func packLogs(raw []byte) ([]byte, error) {
	d, err := readDocument(raw)
	if err != nil {
		return nil, err
	}
	d.files = maps.Clone(d.files)
	for name, content := range d.files {
		if !strings.HasSuffix(name, logEnd) {
			continue
		}
		if tooLong(content) {
			return nil, errTooLarge
		}
		d.files[name] = saved.PackLines(func(yield func(string) bool) {
			// a piece that can't be unpacked is kept as it is
			for line := range saved.LogLines(content) { //nolint:errcheck
				if !yield(line) {
					return
				}
			}
		})
	}
	return d.write()
}
