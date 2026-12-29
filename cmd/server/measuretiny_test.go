package main

// How much memory documents take that are full of as small entries as can
// be. As TestMeasureLoad, it is for one who asks:
//
//	GEHOER_MEASURE_TINY=1 go test ./cmd/server -run TestMeasureTiny -v

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// tinyDocument is a document as large as may be sent, full of one kind of
// tiny entries, that all begin with name. There are no more than most.
func tinyDocument(t *testing.T, kind, name string, most int) []byte {
	t.Helper()
	const size = maxSize - 4<<10
	fill := func(entry string, cost int) string {
		var out strings.Builder
		for i := 0; ; i++ {
			one := fmt.Sprintf(entry, name+fmt.Sprintf("%x", i))
			if i == most || out.Len()+(i+1)*cost+len(one) > size {
				return strings.TrimSuffix(out.String(), ",")
			}
			out.WriteString(one)
		}
	}
	files := map[string]string{progressKey: `{"xp":1}`}
	document := map[string]any{"versjon": 1, "filer": files}
	// cost is what each entry takes more as it is written in a string
	switch kind {
	case "cards":
		files[cardsKey] = `{"cards":{` + fill(`"%s":{},`, 2) + `}}`
	case "records":
		files[progressKey] = `{"xp":1,"best":{` + fill(`"%s":1,`, 2) +
			`}}`
	case "fields":
		files[progressKey] = `{"xp":1,` + fill(`"%s":1,`, 2) + `}`
	case "lines":
		files[answersKey] = fill("%s\n", 1)
	case "parts":
		files[earnedKey] = `{"parts":{` + fill(`"%s":{"xp":1},`, 4) +
			`}}`
	case "files":
		return []byte(`{"versjon":1,"filer":{` + fill(`"%s":"1",`, 0) +
			`}}`)
	case "rest":
		return []byte(`{"versjon":1,"filer":{},` + fill(`"%s":1,`, 0) +
			`}`)
	}
	return []byte(asJSON(t, document))
}

var tinyKinds = []string{"cards", "records", "fields", "lines", "parts",
	"files", "rest"}

func TestMeasureTiny(t *testing.T) {
	if os.Getenv("GEHOER_MEASURE_TINY") == "" {
		t.Skip("only for one who asks: GEHOER_MEASURE_TINY")
	}
	for _, kind := range tinyKinds {
		t.Run(kind, func(t *testing.T) {
			measureTiny(t, kind, maxSize)
		})
		if kind != "lines" { // so many as are let in, half from each
			t.Run(kind+" let in", func(t *testing.T) {
				measureTiny(t, kind, mostEntries/2-100)
			})
		}
	}
}

func measureTiny(t *testing.T, kind string, entries int) {
	const accounts, limit = 8, 700 // MB
	x, _ := newMerger(t)
	var sessions [accounts][2]string
	for i := range sessions {
		x.s.hits = map[string][]time.Time{}
		first := x.codeAccount()
		sessions[i] = [2]string{first, x.oneMore(first)}
	}
	var whole, added [2][]byte
	for d, name := range []string{"a", "b"} {
		whole[d] = tinyDocument(t, kind, name, entries)
		plain := asJSON(t, drill.Shortened{Document: whole[d]})
		var out bytes.Buffer
		z := gzip.NewWriter(&out)
		_, _ = z.Write([]byte(plain))
		_ = z.Close()
		added[d] = out.Bytes()
	}
	at, pid, kill := runServer(t, x.s.dir)
	defer kill()
	ctx, stop := context.WithTimeout(context.Background(), 7*time.Second)
	defer stop()
	l := &load{t: t, at: at, ctx: ctx, answers: map[string]int{},
		client: &http.Client{Transport: &http.Transport{
			MaxIdleConnsPerHost: 100, DisableCompression: true}}}
	l.many(2*accounts, func(who, i int) {
		from := fmt.Sprintf("10.1.%d.%d", who, i%250)
		session := sessions[who/2][who%2]
		if i%2 == 0 {
			l.ask("whole", from, "PUT", "framgang", session,
				bytes.NewReader(whole[who%2]), 0)
		} else {
			l.ask("added", from, "PUT", "progress/added", session,
				bytes.NewReader(added[who%2]), 0)
		}
	})
	most := 0
	for ctx.Err() == nil {
		most = max(most, rss(t, pid))
		time.Sleep(100 * time.Millisecond)
	}
	l.all.Wait()
	t.Logf("%s, %.1f MB, packed %.1f: %d MB at the most; %v", kind,
		mb(whole[0]), mb(added[0]), most>>10, l.answers)
	if most>>10 > limit {
		t.Errorf("more than %d MB", limit)
	}
}
