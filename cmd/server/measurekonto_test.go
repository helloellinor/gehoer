package main

// How the server does when very many ask for the account, or for its
// devices, at once. As TestMeasureLoad, it is for one who asks:
//
//	GEHOER_MEASURE_OPEN=1500 go test ./cmd/server -run TestMeasureKonto -v
//
// The number is how many requests are open all the time.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// slowest asks over and over, and keeps how long the slowest took and how
// many were not answered as they should.
type slowest struct{ took, asked, failed atomic.Int64 }

func (a *slowest) ask(ctx context.Context, limit time.Duration, want int,
	request func() *http.Request) {
	client := &http.Client{Timeout: limit}
	for ctx.Err() == nil {
		begun := time.Now()
		res, err := client.Do(request())
		if err == nil {
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
		}
		if err != nil || res.StatusCode != want {
			a.failed.Add(1)
		}
		a.took.Store(max(a.took.Load(), int64(time.Since(begun))))
		a.asked.Add(1)
		time.Sleep(50 * time.Millisecond)
	}
}

func (a *slowest) String() string {
	return fmt.Sprintf("%v at the slowest, %d of %d failed",
		time.Duration(a.took.Load()).Round(100*time.Microsecond),
		a.failed.Load(), a.asked.Load())
}

func TestMeasureKonto(t *testing.T) {
	open, _ := strconv.Atoi(os.Getenv("GEHOER_MEASURE_OPEN"))
	if open <= 0 {
		t.Skip("only for one who asks: GEHOER_MEASURE_OPEN")
	}
	for _, c := range []struct {
		path  string
		codes int
	}{{"konto", 200}, {"konto", 5000}, {"devices", 5000}} {
		t.Run(fmt.Sprint(c.path, " ", c.codes), func(t *testing.T) {
			measureKonto(t, c.path, c.codes, open)
		})
	}
}

func measureKonto(t *testing.T, path string, codes, open int) {
	x := newTester(t)
	made := answer[codeAnswer](x,
		x.do("POST", "/gehoer-lagring/ny-kode", "", nil))
	session, proof := made.Session, ""
	for _, folder := range []string{"kodar", "okter"} {
		for i := range codes {
			if err := os.WriteFile(filepath.Join(x.s.dir, folder,
				hashName(fmt.Sprint(i))),
				[]byte("another-account-entirely"),
				0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	at, pid, kill := runServer(t, x.s.dir)
	defer kill()
	request := func(method, path, from string) *http.Request {
		r, err := http.NewRequest(method,
			"http://"+at+"/gehoer-lagring/"+path, nil)
		if err != nil {
			t.Error(err)
			return nil
		}
		r.Header.Set("Authorization", "Bearer "+session)
		if from != "" {
			r.Header.Set("X-Forwarded-For", from)
		}
		if proof != "" {
			r.Header.Set("Gehoer-Proof", proof)
		}
		return r
	}
	if path == "devices" {
		// the proof is in the server's memory, so it is asked for there
		body := strings.NewReader(`{"kode":"` + made.Code + `"}`)
		res, err := http.Post("http://"+at+
			"/gehoer-lagring/app/proof", "application/json", body)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]string
		err = json.NewDecoder(res.Body).Decode(&got)
		_ = res.Body.Close()
		if proof = got["proof"]; err != nil || proof == "" {
			t.Fatalf("no proof: %d, %v", res.StatusCode, err)
		}
	}
	ctx, stop := context.WithTimeout(context.Background(), 12*time.Second)
	defer stop()
	l := &load{t: t, at: at, ctx: ctx, answers: map[string]int{},
		client: &http.Client{Transport: &http.Transport{
			MaxIdleConnsPerHost: open}}}
	l.many(open, func(who, _ int) {
		// no more from one address than one address may have open
		r := request("GET", path, fmt.Sprintf("192.0.2.%d", who/50))
		res, err := l.client.Do(r.WithContext(ctx))
		if err != nil {
			l.failed(err)
			return
		}
		_, _ = io.Copy(io.Discard, res.Body) // it is used again
		_ = res.Body.Close()
		l.mu.Lock()
		l.answers[fmt.Sprint(path, " ", res.StatusCode)]++
		l.mu.Unlock()
		if res.StatusCode == 503 {
			time.Sleep(200 * time.Millisecond) // it is told to wait
		}
	})
	var watch, reader, leaving slowest
	l.all.Go(func() {
		watch.ask(ctx, 8*time.Second, 200, func() *http.Request {
			return request("GET", "", "")
		})
	})
	l.all.Go(func() {
		reader.ask(ctx, 5*time.Second, 200, func() *http.Request {
			return request("GET", "konto", "")
		})
	})
	l.all.Go(func() {
		leaving.ask(ctx, 5*time.Second, 204, func() *http.Request {
			r := request("POST", "logg-ut", "")
			r.Header.Set("Authorization", "Bearer no-such-session-here")
			return r
		})
	})
	most := 0
	for ctx.Err() == nil {
		most = max(most, rss(t, pid))
		time.Sleep(100 * time.Millisecond)
	}
	l.all.Wait()
	t.Logf("%d open: %d MB at the most", open, most>>10)
	t.Logf("does it run: %v", &watch)
	t.Logf("the reader's konto: %v", &reader)
	t.Logf("the reader's logg-ut: %v", &leaving)
	t.Logf("%v", l.answers)
	if watch.took.Load() > int64(time.Second) ||
		reader.took.Load() > int64(2*time.Second) ||
		leaving.took.Load() > int64(time.Second) ||
		watch.failed.Load()+reader.failed.Load()+
			leaving.failed.Load() > 0 {
		t.Error("those who may not wait do")
	}
	if most>>10 > 400 {
		t.Error("too much memory")
	}
}
