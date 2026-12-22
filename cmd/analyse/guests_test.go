package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// playedLines are answers and hidden tones number from up to to.
func playedLines(from, to int) (answers, tones string) {
	var a, r strings.Builder
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for i := from; i < to; i++ {
		at := start.Add(time.Duration(i) * time.Minute).
			Format(time.RFC3339Nano)
		fmt.Fprintf(&a, `{"time":%q,"shape":3,"chosen":4}`+"\n", at)
		fmt.Fprintf(&r, `{"time":%q,"tone":"c","typed":"c",`+
			`"result":"stjerne"}`+"\n", at)
	}
	return a.String(), r.String()
}

// Of the guests, one got an account, one got it and played on signed
// out, and one is nobody else.
func TestGuestWithAccountCountsOnce(t *testing.T) {
	logs := func(from, to int) [2]string {
		answers, tones := playedLines(from, to)
		return [2]string{answers + "damaged\n", tones}
	}
	s := guestStore(t, map[string][2]string{
		"before": logs(0, 10),
		"after":  logs(0, 23),
		"other":  logs(100, 107),
	})
	// an account's document is as a guest's, in another folder
	account := logs(0, 20)
	writeGuest(t, s.server, "account", account[0], account[1])
	folder := filepath.Join(s.server, documentFolders[accountMark])
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	err := os.Rename(filepath.Join(s.server, "gjester", "account.json"),
		filepath.Join(folder, "account.json"))
	if err != nil {
		t.Fatal(err)
	}

	l := s.read("")
	for player, want := range map[string]int{
		"@account": 20, "~before": 0, "~after": 3, "~other": 7,
	} {
		if a, r := len(l.answers[player]), len(l.tones[player]); a !=
			want || r != want {
			t.Errorf("%s: %d answers, %d tones, want %d of each",
				player, a, r, want)
		}
	}
	page := site{s}.pageData("")
	if page.Answers != 30 || page.ToneShare.All != 30 ||
		len(page.Players) != 3 || page.Unread != 3 {
		t.Errorf("%d answers, %d tones, %d players, %d unread",
			page.Answers, page.ToneShare.All, len(page.Players),
			page.Unread)
	}
	// the guest's document stays, and has a page still
	if n := (site{s}).analyse("~before").Answers; n != 10 {
		t.Errorf("the guest's own page: %d answers", n)
	}
}
