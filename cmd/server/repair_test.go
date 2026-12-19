package main

import (
	"encoding/json"
	"testing"
)

// A teacher repairs a pupil's broken streak: the order goes back with
// the pupil's next upload, and is gone once an upload shows the streak
// whole; only the teacher may order it, and only for a broken streak.
func TestRepair(t *testing.T) {
	x := newTester(t)
	teacher, pupil, other := x.codeAccount(), x.codeAccount(),
		x.codeAccount()
	upload := func(progress string) (int, string) {
		doc := map[string]any{"versjon": 1, "namn": "Kari",
			"filer": map[string]string{progressKey: progress}}
		w := x.do("PUT", "/gehoer-lagring/framgang", pupil, doc)
		var reply struct {
			Order string `json:"bot"`
		}
		json.NewDecoder(w.Body).Decode(&reply)
		return w.Code, reply.Order
	}
	whole := `{"streakDays":4,"streakLast":"2026-12-18"}`
	broken := `{"streakDays":1,"streakLast":"2026-12-18",` +
		`"brokenDays":9,"brokenLast":"2026-12-15"}`

	var made struct {
		ID   string `json:"id"`
		Code string `json:"kode"`
	}
	w := x.do("POST", "/gehoer-lagring/klasse", teacher,
		map[string]string{"namn": "8B"})
	json.NewDecoder(w.Body).Decode(&made)
	x.do("POST", "/gehoer-lagring/bli-med", pupil,
		map[string]string{"kode": made.Code})
	// the pupil's account, as the teacher's page has it from the class
	var view struct {
		Pupils []struct {
			Pupil string `json:"elev"`
		} `json:"elevar"`
	}
	json.NewDecoder(x.do("GET", "/gehoer-lagring/klasse/"+made.ID,
		teacher, nil).Body).Decode(&view)
	if len(view.Pupils) != 1 {
		t.Fatal("the pupil is not in the class")
	}
	path := "/gehoer-lagring/klasse/" + made.ID + "/bot"
	repair := func(who string) int {
		return x.do("POST", path, who,
			map[string]string{"elev": view.Pupils[0].Pupil}).Code
	}

	upload(whole)
	if c := repair(teacher); c != 409 {
		t.Fatalf("a whole streak repaired: %d", c)
	}
	upload(broken)
	if c := repair(other); c != 404 {
		t.Fatalf("another than the teacher repaired: %d", c)
	}
	if c := repair(teacher); c != 204 {
		t.Fatalf("repair: %d", c)
	}

	var seen struct {
		Pupils []struct {
			Broken   int  `json:"brotne"`
			Repaired bool `json:"bot"`
		} `json:"elevar"`
	}
	w = x.do("GET", "/gehoer-lagring/klasse/"+made.ID, teacher, nil)
	json.NewDecoder(w.Body).Decode(&seen)
	if len(seen.Pupils) != 1 || seen.Pupils[0].Broken != 9 ||
		!seen.Pupils[0].Repaired {
		t.Fatalf("the teacher sees: %s", w.Body)
	}

	// still broken on the device: the order comes back, until the
	// repaired streak is uploaded, and then never again
	code, order := upload(broken)
	if code != 200 || order != "2026-12-15" {
		t.Fatalf("order not handed back: %d %q", code, order)
	}
	if code, order = upload(whole); code != 204 || order != "" {
		t.Fatalf("order after the repair: %d %q", code, order)
	}
	if code, _ = upload(broken); code != 204 {
		t.Fatalf("an old order came back: %d", code)
	}
}
