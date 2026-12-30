// Command lagring keeps the progress of Gehør played in a browser, so it
// can be had back after the browser forgot it, or on another machine. It
// runs on heim, reached through Tailscale Funnel at /gehoer-lagring/.
//
// The browser's own storage does the work; this keeps a copy. An account
// is a passkey: the browser makes one for the site, the phone's or the
// computer's keychain keeps it (and moves it to the player's other devices
// itself), and with it the player signs in again anywhere. No names, no
// passwords: the account is a random id, so two can never collide.
//
//	POST /gehoer-lagring/utfordring   a challenge to sign
//	POST /gehoer-lagring/registrer    a new passkey: the account, a session
//	POST /gehoer-lagring/logg-inn     a signed challenge: a session
//	POST /gehoer-lagring/ny-kode      an account with a code, for devices
//	                                  without passkeys: the code, a session
//	POST /gehoer-lagring/kode         the code: a session
//	GET  /gehoer-lagring/konto        the session's account: its
//	                                  passkeys, whether it has a
//	                                  code, when progress was last
//	                                  kept
//	POST /gehoer-lagring/passkey      one more passkey for the
//	                                  session's account
//	POST /gehoer-lagring/byt-kode     a new code for the session's account, in
//	                                  place of any old one: the code
//	POST /gehoer-lagring/logg-ut      the session ends
//	GET  /gehoer-lagring/framgang     the progress (Authorization: Bearer …)
//	PUT  /gehoer-lagring/framgang     keep this progress (JSON, ≤ 8 MB);
//	                                  answers a teacher's repair (repair.go)
//	PUT  /gehoer-lagring/gjest/<id>   a guest's progress, for Gehørsanalyse: a
//	                                  player without an account sends the same
//	                                  document under a random id of its own
//	                                  (framgang also answers newer: true
//	                                  when what is kept has all that was
//	                                  sent, and more: guard.go)
//	GET  /gehoer-lagring/app/…        the page where a player lets an
//	                                  app in (apppage.go)
//	POST /gehoer-lagring/app/proof    the passkey or the code, just used
//	POST /gehoer-lagring/app/allow    yes to an app: a one-time code
//	POST /gehoer-lagring/app/token    the code: an app's session, for the
//	                                  progress only (appsignin.go)
//	POST /gehoer-lagring/app/sign-out the app's session ends
//	GET  /gehoer-lagring/devices      where the account is signed in
//	POST /gehoer-lagring/devices/end  one of them is signed out
//	POST /gehoer-lagring/devices/end-others  all but this browser
//	                                  (devices.go)
//	POST /gehoer-lagring/funnel      a session's events, anonymous
//	                                  (funnel.go; Gehørsanalyse counts
//	                                  them on its page, «Fråfall»)
//	GET  /gehoer-lagring/             "ok", for Tilstand
//	GET  /gehoer-lagring/?pakka       the version of packed logs read here,
//	                                  or 0, as without -pack (packed.go)
//
// The studio's reader signs in through utfordring, registrer, logg-inn,
// kode, konto and logg-ut: contract_test.go pins them. Read it first.
//
// Run: lagring -port 8735 -dir ~/gehoer-lagring/data
package main

import (
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	// the answer log grows: some 40 000 answers fit, half a year for one
	// who plays much each day (nearlyFull tells of it in good time)
	maxSize  = 8 << 20
	perMin   = 30 // writes a minute from one address
	pathRoot = "/gehoer-lagring"
)

var idRE = regexp.MustCompile(`^[A-Za-z0-9_-]{16,200}$`)

func main() {
	port := flag.String("port", "8735", "port on 127.0.0.1")
	dir := flag.String("dir", "data",
		"where the accounts and progress are kept")
	analyse := flag.String("analyse", "",
		"where Gehørsanalyse answers, for a class's teacher")
	domain := flag.String("domain", os.Getenv("GEHOER_DOMAIN"),
		"the domain the page is served from; its passkeys belong to "+
			"it (default: GEHOER_DOMAIN)")
	page := flag.String("page", "",
		"a folder to serve as the page, beside the accounts "+
			"(build/tinyweb-side); none: the accounts only")
	pack := flag.Bool("pack", false,
		"let the browsers pack their logs; it can not be undone "+
			"(packed.go)")
	merge := flag.Bool("merge", false,
		"merge what two devices each have of their own; without it "+
			"again, all is as before (mergeuploads.go)")
	flag.Parse()
	if *domain == "" || strings.ContainsAny(*domain, "/:") {
		log.Fatalf("lagring: domenet manglar eller er feil (%q). Gje "+
			"-domain eller GEHOER_DOMAIN: domenet sida er på, "+
			"utan https:// og utan stig, til dømes "+
			"-domain gehoer.example.org", *domain)
	}
	s, err := newServer(*dir, *domain)
	if err != nil {
		log.Fatal(err)
	}
	s.analyse = strings.TrimSuffix(*analyse, "/")
	s.pack = *pack
	s.merge = *merge
	h := http.Handler(s)
	if *page != "" {
		// the page at the root, the accounts under pathRoot: one
		// program and one port for the whole game. Every file goes
		// with the two headers without which the page may not share
		// memory between its threads, and the game does not start
		files := http.FileServer(http.Dir(*page))
		h = http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			p := r.URL.Path
			if p == pathRoot || strings.HasPrefix(p, pathRoot+"/") {
				s.ServeHTTP(w, r)
				return
			}
			head := w.Header()
			head.Set("Cross-Origin-Opener-Policy", "same-origin")
			head.Set("Cross-Origin-Embedder-Policy", "require-corp")
			files.ServeHTTP(w, r)
		})
		log.Printf("sida frå %s", *page)
	}
	s.tellHowManyNearlyFull()
	log.Printf("lagring svarar på 127.0.0.1:%s, lagrar i %s", *port, *dir)
	log.Fatal(serverFor("127.0.0.1:"+*port, h).ListenAndServe())
}

type server struct {
	// rpID is the site the passkeys belong to, origin the page that
	// may use them: the domain the page is served from (-domain)
	rpID   string
	origin string
	dir    string
	mu     sync.Mutex
	hits   map[string][]time.Time // writes by address, the last minute
	// challenges handed out, by when they lapse
	challenges map[string]time.Time
	// proofs and appCodes are by the hash of what was handed out, and
	// signingIn is held while a code is traded (appsignin.go)
	proofs    map[string]proof
	appCodes  map[string]*appCode
	signingIn sync.Mutex
	nextSweep time.Time // when to forget what is past (helpers.go)
	// analyse is where Gehørsanalyse answers, for a class's teacher
	// (classes.go); "": not asked
	analyse string
	pack    bool // the browsers may pack their logs (-pack; packed.go)
	merge   bool // uploads are merged (-merge; mergeuploads.go)
	// remove deletes a file: os.Remove, but for a test of what is
	// answered when it fails
	remove func(path string) error
	saving saveLocks // save.go
	// uploads is the room that they take, making has one in it for each
	// that is worked on, and patience is how long one waits (load.go)
	uploads  *room
	making   chan struct{}
	patience time.Duration
	inHand   *room         // requests that are being answered
	looking  chan struct{} // one in it while a pupil's is read
	// localInHand is as inHand, for the programs on this machine, and in
	// readers is one for each that goes through a folder (owners.go)
	localInHand               *room
	readers, localReaders     chan struct{}
	codeOwners, sessionOwners owners
}

func newServer(dir, domain string) (*server, error) {
	for _, d := range []string{"kontoar", "framgang", "okter", "kodar",
		"gjester", "klassar", "klassekodar", "funnel", "boter",
		"before-merge", "appsessions"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	tidy(dir)
	return &server{rpID: domain, origin: "https://" + domain, dir: dir,
		hits:       map[string][]time.Time{},
		challenges: map[string]time.Time{},
		proofs:     map[string]proof{},
		appCodes:   map[string]*appCode{},
		remove:     os.Remove,
		uploads:    newRoom(maxReading, maxReadingFrom),
		inHand:     newRoom(mostInHand, mostInHandFrom),
		looking:    make(chan struct{}, 1),

		localInHand:  newRoom(mostLocalInHand, mostLocalInHand),
		readers:      make(chan struct{}, readersAtOnce),
		localReaders: make(chan struct{}, localReadersAtOnce),

		making:   make(chan struct{}, atOnce),
		patience: patience}, nil
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Funnel may hand the path on with its mount point or without it
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, pathRoot), "/")
	if !alwaysAnswered(r.Method, path) {
		from, hand := address(r), s.inHand
		if isLocal(r) {
			hand = s.localInHand
		}
		if !hand.take(from, 1) {
			full(w)
			return
		}
		defer hand.give(from, 1)
	}
	switch {
	case path == "" && r.Method == http.MethodGet &&
		r.URL.Query().Has("pakka"):
		s.packedLogs(w)
	case path == "" && r.Method == http.MethodGet:
		_, _ = io.WriteString(w, "ok\n") // a health check gone away
	case path == "utfordring" && r.Method == http.MethodPost:
		s.challenge(w, r)
	case path == "registrer" && r.Method == http.MethodPost:
		s.register(w, r)
	case path == "logg-inn" && r.Method == http.MethodPost:
		s.signIn(w, r)
	case path == "ny-kode" && r.Method == http.MethodPost:
		s.newCode(w, r)
	case path == "kode" && r.Method == http.MethodPost:
		s.signInCode(w, r)
	case path == "konto" && r.Method == http.MethodGet:
		s.accountInfo(w, r)
	case path == "passkey" && r.Method == http.MethodPost:
		s.addPasskey(w, r)
	case path == "byt-kode" && r.Method == http.MethodPost:
		s.replaceCode(w, r)
	case path == "logg-ut" && r.Method == http.MethodPost:
		s.signOut(w, r)
	case path == "framgang" && r.Method == http.MethodGet:
		s.getProgress(w, r)
	case path == "framgang" && r.Method == http.MethodPut:
		s.putProgress(w, r)
	case path == "progress/marks" && r.Method == http.MethodGet:
		s.progressMarks(w, r)
	case path == "progress/added" && r.Method == http.MethodPut:
		s.putAdded(w, r)
	case strings.HasPrefix(path, "gjest/") && r.Method == http.MethodPut:
		s.putGuest(w, r, strings.TrimPrefix(path, "gjest/"))
	case path == "funnel" && r.Method == http.MethodPost:
		s.putFunnel(w, r)
	case s.classRoutes(w, r, path):
	case s.appRoutes(w, r, path): // appsignin.go
	default:
		http.Error(w, "unknown", http.StatusNotFound)
	}
}
