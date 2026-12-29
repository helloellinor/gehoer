package localization

import "strings"

// deviceLanguages are the game's languages by the codes that devices have
// for them. no is Norwegian of either kind: most who are set to it read
// bokmål.
var deviceLanguages = map[string]*Language{
	"nn": Nynorsk, "nb": Bokmal, "no": Bokmal, "en": English, "fr": French,
}

// DeviceLanguage is the first of a device's languages that the game has;
// nil when it has none. They come as tags, «fr-CA», in the order the
// person has put them. Only the language counts, not the country: en-NO
// is English. Every build asks here; the web pages, which are read before
// the game has come, have the same rule in web/language.js.
func DeviceLanguage(tags []string) *Language {
	for _, tag := range tags {
		code, _, _ := strings.Cut(strings.ReplaceAll(tag, "_", "-"), "-")
		if l := deviceLanguages[strings.ToLower(code)]; l != nil {
			return l
		}
	}
	return nil
}

// Code is the language's code, for a web page.
func (l *Language) Code() string {
	for _, code := range []string{"nb", "en", "fr"} {
		if deviceLanguages[code] == l {
			return code
		}
	}
	return "nn"
}
