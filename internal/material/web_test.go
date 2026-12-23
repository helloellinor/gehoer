package material

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

// The web page's loading picture is in the same metal as the game's name:
// web/puff-worker.js has the measures written once more, and they are to
// be the game's.
func TestWebMetalInStep(t *testing.T) {
	const path = "../../web/puff-worker.js"
	js, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := SatinMetal(HomeMetal, 1)
	for _, c := range []struct {
		name string
		game float64
	}{
		{"ROUGH", m.Roughness},
		{"KAMERA", m.Camera},
	} {
		found := regexp.MustCompile(`\b` + c.name + ` = ([0-9.]+)`).
			FindSubmatch(js)
		if found == nil {
			t.Errorf("%s is not in %s", c.name, path)
			continue
		}
		web, err := strconv.ParseFloat(string(found[1]), 64)
		if err != nil {
			t.Error(err)
		}
		if web != c.game {
			t.Errorf("%s is %v in %s, and %v in the game",
				c.name, web, path, c.game)
		}
	}
}
