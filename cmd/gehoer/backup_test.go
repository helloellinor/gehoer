//go:build !tinyweb

package main

import (
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"
)

// notBackedUp is all that Android may leave out of its backup, each with
// the folder it lies in: file is the app's own, external the one that adb
// can read. The player's own, gehoer/ and the mark asks-for-english, must
// never be here.
var notBackedUp = []string{"file assets", "file external",
	"file crash.txt", "file crash-last.txt", "external rhythm.json"}

// Android's backup leaves out the game's own files and what was measured on
// this phone (results_android.go), and nothing else, by the rules of
// Android 11 and by those from 12 on.
func TestBackupRules(t *testing.T) {
	const res = "../../android/res/xml/"
	manifest, err := os.ReadFile("../../android/AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file, use string
		lists     []string // the elements that hold a list
	}{
		{"backup_rules", "android:fullBackupContent",
			[]string{"full-backup-content"}},
		{"backup_rules_12", "android:dataExtractionRules",
			[]string{"cloud-backup", "device-transfer"}},
	} {
		if !strings.Contains(string(manifest),
			c.use+`="@xml/`+c.file+`"`) {
			t.Errorf("the manifest does not use %s", c.file)
		}
		f, err := os.Open(res + c.file + ".xml")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		found := map[string][]string{}
		in := ""
		for d := xml.NewDecoder(f); ; {
			token, _ := d.Token()
			if token == nil {
				break
			}
			e, ok := token.(xml.StartElement)
			if !ok {
				continue
			}
			if slices.Contains(c.lists, e.Name.Local) {
				in = e.Name.Local
				continue
			}
			if e.Name.Local == "data-extraction-rules" {
				continue
			}
			rule := e.Name.Local
			for _, a := range e.Attr {
				rule += " " + a.Value
			}
			found[in] = append(found[in], rule)
		}
		var want []string
		for _, name := range notBackedUp {
			want = append(want, "exclude "+name)
		}
		for _, list := range c.lists {
			if !slices.Equal(found[list], want) {
				t.Errorf("%s, %s: %q, want %q", c.file, list,
					found[list], want)
			}
		}
	}
}
