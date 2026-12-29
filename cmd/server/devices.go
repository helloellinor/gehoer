package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Where an account is signed in, for one who has lost a phone. Only a
// browser that has just used the passkey or the code may ask (proven,
// appsignin.go). A session will not do, neither an app's nor a browser's:
// it may be the lost phone's.

// signedInDevice is one place the account is signed in.
type signedInDevice struct {
	// ID can end the session, for the account's owner. It opens none.
	ID     string    `json:"id"`
	App    string    `json:"app"` // mac, android or browser
	Device string    `json:"device,omitempty"`
	Made   time.Time `json:"made"`
	// Used is when it was last here, to the hour; of a browser it is
	// not known
	Used *time.Time `json:"used,omitempty"`
	Here bool       `json:"here,omitempty"` // the browser that asks

	file string
}

// devicesOf are the places the account is signed in, the newest first. Have
// a reader's place (owners.go).
func (s *server) devicesOf(accountID string, r *http.Request) (
	[]signedInDevice, error) {
	all := []signedInDevice{} // [] and not null, to the page
	here := s.sessionFile(r)
	browsers, unread, err := s.sessionOwners.filesOf(
		filepath.Join(s.dir, "okter"), accountID)
	if err != nil {
		return nil, err
	}
	for _, file := range browsers {
		info, err := os.Stat(file)
		if isFault(err) {
			unread = append(unread, err)
		}
		if err == nil {
			all = append(all, signedInDevice{App: "browser",
				file: file, Made: info.ModTime().UTC(),
				Here: file == here})
		}
	}
	for _, err := range unread {
		leftOut(err)
	}
	err = s.eachAppSession(func(file string) error {
		a, used, err := s.readAppSession(file)
		if err != nil || a.Account != accountID {
			return err
		}
		used = used.UTC()
		all = append(all, signedInDevice{App: a.App, Device: a.Device,
			Made: a.Made, Used: &used, file: file})
		return nil
	})
	for i, d := range all {
		all[i].ID = hashName("device " + filepath.Base(d.file))[:24]
	}
	slices.SortFunc(all, func(a, b signedInDevice) int {
		return cmp.Or(b.Made.Compare(a.Made), cmp.Compare(a.ID, b.ID))
	})
	return all, err
}

// leftOut tells the log of a session that can't be read. It is most likely
// another's, and is passed over, so that it keeps nobody from ending the
// rest.
func leftOut(err error) {
	log.Printf("a session left out of the devices: %v", cause(err))
}

// eachAppSession calls f with each app's session. All are read each time:
// one that has been idle too long is then deleted (readAppSession).
func (s *server) eachAppSession(f func(file string) error) error {
	dir := filepath.Join(s.dir, "appsessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if len(e.Name()) != 64 { // no session: one half written
			continue
		}
		if err := f(filepath.Join(dir, e.Name())); isFault(err) {
			leftOut(err)
		}
	}
	return nil
}

func (s *server) listDevices(w http.ResponseWriter, r *http.Request) {
	accountID := s.proven(w, r, false)
	if accountID == "" {
		return
	}
	done, err := s.reader(r)
	if failedRead(w, "the devices", err) {
		return
	}
	all, err := s.devicesOf(accountID, r)
	done()
	if failedRead(w, "the devices", err) {
		return
	}
	writeJSON(w, map[string]any{"devices": all})
}

// endDevice signs out the account's device with the id. An id that is not
// the account's does nothing, and the answer is the same.
func (s *server) endDevice(w http.ResponseWriter, r *http.Request) {
	accountID := s.proven(w, r, false)
	var in struct {
		ID string `json:"id"`
	}
	if accountID == "" || !readJSON(w, r, &in) {
		return
	}
	done, err := s.reader(r)
	if failedRead(w, "the devices", err) {
		return
	}
	defer done()
	s.endWhere(w, r, accountID, func(d signedInDevice) bool {
		return d.ID == in.ID
	})
}

// endOthers signs out all but the browser that asks. What was on its way
// in goes too: codes not fetched yet, and other browsers' proofs.
func (s *server) endOthers(w http.ResponseWriter, r *http.Request) {
	if s.proven(w, r, false) == "" {
		return
	}
	// the place first: nobody who signs in is to wait for it
	done, err := s.reader(r)
	if failedRead(w, "the devices", err) {
		return
	}
	defer done()
	s.signingIn.Lock()
	defer s.signingIn.Unlock()
	// asked for in turn: one that another just ended ends nobody
	accountID := s.proven(w, r, false)
	if accountID == "" {
		return
	}
	own := hashName(r.Header.Get("Gehoer-Proof"))
	s.mu.Lock()
	for k, c := range s.appCodes {
		if c.Account == accountID {
			delete(s.appCodes, k)
		}
	}
	for k, p := range s.proofs {
		if p.account == accountID && k != own {
			delete(s.proofs, k)
		}
	}
	s.mu.Unlock()
	s.endWhere(w, r, accountID, func(d signedInDevice) bool {
		return !d.Here
	})
}

// endWhere signs out those of the account's devices that which picks. Have
// a reader's place.
func (s *server) endWhere(w http.ResponseWriter, r *http.Request,
	accountID string, which func(signedInDevice) bool) {
	all, err := s.devicesOf(accountID, r)
	if failedRead(w, "the devices", err) {
		return
	}
	for _, d := range all {
		if which(d) && !s.deleted(w, "a session", d.file) {
			return // it is still signed in, and the page says so
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
