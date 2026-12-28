package drill

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSettle(t *testing.T) {
	p := &Progress{XP: 1000, Stars: 3}
	e := Earned{}.Settle(p, "phone")
	want := Earned{Here: "phone",
		Parts: map[string]EarnedPart{"phone": {1000, 3}}}
	if !reflect.DeepEqual(e, want) {
		t.Errorf("at first: %v, want %v", e, want)
	}
	if again := e.Settle(p, "phone"); !reflect.DeepEqual(again, want) {
		t.Errorf("again: %v, want %v", again, want)
	}

	// played on by a game that knows of no parts, then moved to a new
	// phone with the backup: it is the old one that has earned it
	p.XP = 1200
	moved := e.Settle(p, "new phone")
	p.XP = 1250
	moved = moved.Settle(p, "new phone")
	want = Earned{Here: "new phone", Parts: map[string]EarnedPart{
		"phone": {1200, 3}, "new phone": {50, 0}}}
	if !reflect.DeepEqual(moved, want) {
		t.Errorf("moved: %v, want %v", moved, want)
	}
	if e.Parts["phone"].XP != 1000 {
		t.Error("the parts before were changed")
	}
}

func TestDeviceSettings(t *testing.T) {
	own := []byte(`{"xp":1,"langAtStart":"nynorsk","voiceOff":true,
		"buzzOff":false,"lang":"en","future":[1]}`)
	sent, err := Shared(own)
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, "sent", sent, `{"xp":1,"lang":"en","future":[1]}`)

	account := []byte(`{"xp":9,"langAtStart":"device","voiceOff":false,
		"remindOff":true,"lang":"nb","compareOff":true,"future":[2]}`)
	taken, err := TakeShared(account, own)
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, "taken", taken, `{"xp":9,"langAtStart":"nynorsk",
		"voiceOff":true,"buzzOff":false,"lang":"en",
		"compareOff":true,"future":[2]}`)

	// a device with no language chosen, and one with nothing at all
	taken, err = TakeShared(account, []byte(`{"xp":1}`))
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, "none chosen", taken,
		`{"xp":9,"lang":"nb","compareOff":true,"future":[2]}`)
	if _, err = TakeShared(account, nil); err != nil {
		t.Error(err)
	}
	if _, err = TakeShared([]byte(`{"xp":`), own); err == nil {
		t.Error("took a damaged file")
	}
}

func wantFields(t *testing.T, what string, got []byte, want string) {
	t.Helper()
	var a, b map[string]any
	if err := json.Unmarshal(got, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("%s: %v, want %v", what, a, b)
	}
}
