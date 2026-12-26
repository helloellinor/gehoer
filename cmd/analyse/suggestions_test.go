package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// madeAnswers is a log of so many answers to stor ters, right and wrong.
func madeAnswers(right, wrong int) string {
	const storTers, kvart = 3, 4
	var log strings.Builder
	from := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for i := range right + wrong {
		chosen := storTers
		if i >= right {
			chosen = kvart
		}
		at := from.Add(time.Duration(i) * time.Minute)
		fmt.Fprintf(&log, `{"time":%q,"shape":%d,"chosen":%d}`+"\n",
			at.Format(time.RFC3339), storTers, chosen)
	}
	return log.String()
}

// One style is called the weakest only when it is.
func TestWeakestStyle(t *testing.T) {
	for _, c := range []struct {
		styles [len(styleNames)]share
		want   string
	}{
		{[...]share{{8, 10}, {5, 10}, {9, 10}}, "nedover"},
		{[...]share{{5, 10}, {5, 10}, {9, 10}}, ""},
		{[...]share{{5, 10}, {9, 10}, {9, 10}}, "oppover"},
		{[...]share{{5, 10}, {0, 4}, {9, 10}}, "oppover"}, // too few
		{[...]share{{5, 10}, {}, {}}, ""},
	} {
		got := weakestStyle([]*shapeStats{{Styles: c.styles}})
		if got != c.want {
			t.Errorf("%v: %q, want %q", c.styles, got, c.want)
		}
	}
}

func TestDaysBetween(t *testing.T) {
	for _, c := range []struct {
		first, second string
		want          int
	}{
		{"", "2026-12-01", 0},
		{"2026-12-01", "2026-12-02", 0},
		{"2026-12-01", "2026-12-15", 13},
		{"2026-12-31", "2027-01-02", 1},
		{"2026-03-28", "2026-03-30", 1}, // summer time begins between
	} {
		if got := daysBetween(c.first, c.second); got != c.want {
			t.Errorf("%s to %s: %d, want %d", c.first, c.second,
				got, c.want)
		}
	}
}

// The two lists hold only intervals told apart by ear. An augmented or
// diminished one is in neither, not even beside one of the twelve.
func TestOnlyHeardIntervals(t *testing.T) {
	const ters, kvart, oktav = 3, 4, drill.Heard - 1
	const read = drill.Heard // the first that is only read
	pairs := contrasts(map[confusion]int{
		{ters, kvart}: 3, {ters, read}: 9, {read, ters}: 9,
		{read, read + 1}: 9, {oktav, kvart}: 2,
	})
	if len(pairs) != 2 || pairs[0].Name != "stor ters – rein kvart" ||
		pairs[1].Times != 2 {
		t.Errorf("mixed up: %+v, want ters and kvart, and oktav", pairs)
	}
	var list []answer
	for _, shape := range []int{ters, oktav, read, read + 4} {
		for range fewestAnswers {
			list = append(list, answer{Shape: shape, Chosen: kvart})
		}
	}
	hard := hardest(map[string][]answer{"made up": list})
	if len(hard) != 2 || hard[0].Shape != ters || hard[1].Shape != oktav {
		t.Errorf("hardest: %+v, want ters and oktav", hard)
	}
}

// «Vanskelegast» shows the percent wrong rounded once, a half upwards, as
// every other percent on the page.
func TestHardestIsRoundedOnce(t *testing.T) {
	for _, c := range []struct {
		right, wrong int
		want         string
	}{
		{46, 47, "51%"}, // 50.54, by way of 50.5 it became 50
		{3, 5, "63%"},   // 62.5
		{1, 2, "67%"},
		{0, 3, "100%"},
		{3, 0, "0%"},
	} {
		s := guestStore(t, map[string][2]string{
			"guest": {madeAnswers(c.right, c.wrong), ""},
		})
		page := ask(s, "/").Body.String()
		_, list, _ := strings.Cut(page, "Vanskelegast")
		list, _, _ = strings.Cut(list, "</section>")
		want := `<td>stor ters</td><td class="tal">` + c.want
		if !strings.Contains(list, want) {
			t.Errorf("%d right and %d wrong: want %s in%s",
				c.right, c.wrong, c.want, list)
		}
	}
}
