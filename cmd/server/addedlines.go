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
	"errors"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"strings"

	"gehoer/internal/drill"
	saved "gehoer/internal/files"
)

// maxPlain is some 160 000 answers. To merge that many takes a few
// hundred MB, so no more than atOnce are made whole at the same time.
const (
	maxPlain = drill.MostPlain
	atOnce   = 2
)

// nearlyFull is when an account's progress is told of in the log, for
// each MB from there: past maxSize it needs -pack, which can't be undone.
const nearlyFull = 6 << 20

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

func (s *server) progressMarks(w http.ResponseWriter, r *http.Request) {
	accountID := s.mayProgress(w, r)
	if accountID == "" {
		return
	}
	s.making <- struct{}{}
	defer func() { <-s.making }()
	own, err := s.keptFiles(accountID)
	if err != nil {
		log.Printf("could not read progress: %v", cause(err))
		http.Error(w, "could not read", http.StatusInternalServerError)
		return
	}
	writeJSON(w, drill.MarksOf(own))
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
	packed, err := io.ReadAll(io.LimitReader(r.Body, maxSize+1))
	if err != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	// only now, so that one on a slow net holds nobody up
	s.making <- struct{}{}
	defer func() { <-s.making }()
	added, err := readAdded(packed)
	if err != nil {
		refuse(w, err)
		return
	}

	lock := s.saving.of(accountID)
	lock.Lock()
	defer lock.Unlock()
	body, err := s.madeWhole(accountID, added)
	if err != nil {
		refuse(w, err)
		return
	}
	k, order, ok := s.keepSent(w, r, accountID, body)
	if !ok {
		return
	}
	if !k.stands && !k.newer {
		// it lies beside what is kept (guard.go), so nothing is lost,
		// but the account does not have it, and the app is to show
		// that. Most often the two together are too large
		refuse(w, errTooLarge)
		return
	}
	if !k.newer && order == "" {
		w.WriteHeader(http.StatusNoContent)
		return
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
	writeGzipped(w, r, reply)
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
		return nil, notRead{err}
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

// notRead is a fault in reading what is kept, and not in what was sent.
type notRead struct{ error }

func (n notRead) Unwrap() error { return n.error }

// refuse tells the device why what it sent is not kept.
func refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, drill.ErrOtherBeginning):
		http.Error(w, "other beginning", http.StatusConflict)
	case errors.Is(err, errTooLarge):
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
	case errors.As(err, new(notRead)):
		log.Printf("could not read progress: %v", cause(err))
		http.Error(w, "could not read", http.StatusInternalServerError)
	default:
		http.Error(w, "invalid", http.StatusBadRequest)
	}
}

// writeGzipped is writeJSON, gzipped for whoever takes that.
func writeGzipped(w http.ResponseWriter, r *http.Request, v any) {
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		writeJSON(w, v)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Encoding", "gzip")
	z := gzip.NewWriter(w)
	// the status is sent; a client gone away needs nothing more
	_ = json.NewEncoder(z).Encode(v)
	_ = z.Close()
}
