package main

// What an answer was given on, as far as it is known.
//
// The log says only whether there was a touch screen: «telefon» when
// there was, «mac» when not, in the apps and in a browser alike. But the
// logs come two ways (store.go), and that tells the rest. Those on the
// game's server are from the browser, for the apps do not send there;
// those in our own folder are fetched from the apps by `analyse hent`.

const (
	appPhone       = "app på telefon"
	appMac         = "app på mac"
	browserTouch   = "nettlesar med trykkskjerm"
	browserNoTouch = "nettlesar utan trykkskjerm"
	browser        = "nettlesar"
)

// devices are the names in the order they are shown.
var devices = []string{appPhone, appMac, browserTouch, browserNoTouch,
	browser, other}

// deviceName is one of them, or "" when nothing is known: a log of ours
// from before the game wrote what it was played on.
func deviceName(a answer) string {
	switch {
	case a.inBrowser && a.Device == "telefon":
		return browserTouch
	case a.inBrowser && a.Device == "mac":
		return browserNoTouch
	case a.inBrowser, a.Device == "nett":
		return browser
	case a.Device == "telefon":
		return appPhone
	case a.Device == "mac":
		return appMac
	case a.Device == "":
		return ""
	}
	return other
}
