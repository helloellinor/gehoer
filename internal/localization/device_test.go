package localization

import (
	"strings"
	"testing"
)

// The first language the game has, in the device's own order, decides.
func TestDeviceLanguage(t *testing.T) {
	for tags, want := range map[string]*Language{
		"en-US": English, "en-GB": English, "en": English,
		"en-NO": English, // English in Norway
		"fr-FR": French, "fr-CA": French, "fr-BE": French, "fr": French,
		"nn-NO": Nynorsk, "nb-NO": Bokmal, "no": Bokmal, "no-NO": Bokmal,
		"NB_no":       Bokmal,
		"de-DE fr-FR": French, "de-DE fr-FR en-US": French,
		"en-US nb-NO": English, "nn-NO en-US": Nynorsk,
		"zh-Hans-CN en-CN": English,
		"de-DE":            nil, "": nil,
		"fy-NL": nil, "nds-DE": nil, "enm": nil, // no fr, no nn, no en
	} {
		if got := DeviceLanguage(strings.Fields(tags)); got != want {
			t.Errorf("%q: %v, want %v", tags, got, want)
		}
	}
}

func TestLanguageCode(t *testing.T) {
	for _, l := range Languages {
		if DeviceLanguage([]string{l.Code()}) != l {
			t.Errorf("%s has the code %s", l.Name, l.Code())
		}
	}
}
