package menus

import (
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The settings page behind the gear: a row for each setting, its value
// in a window at the row's right end. It follows the lesson list's
// pattern (rows.go); with fingers the rows scroll, as the lessons do.

// Settings is the settings page: the state every screen shares, the
// frame the game draws round it, and the app's version.
//
// The game keeps one Settings and fills in its fields once, before
// the first frame.
type Settings struct {
	// State is what every screen shares: the kit, the progress the
	// settings are kept in, the voice, the list that scrolls. It is
	// embedded, so p.Progress and p.Text reach it directly.
	*commons.State

	// Version is the app's version, shown under the rows; "" where it
	// is not set, and then not shown.
	Version string
	// BuiltFrom is the code it was built from, shown beside it, if any.
	BuiltFrom string
	// Account tells how it is with the player's account, and false
	// when there is none; nil where the game has no accounts. Without
	// one it has no row.
	Account func() (AccountState, bool)
}

// AccountState is how the progress here and the player's account are.
type AccountState struct {
	Synced    time.Time // when they were last in step; zero: never
	Refused   bool      // the account does not take what is played here
	SignedOut bool      // nobody is signed in here, or not any more
	Leaving   bool      // the next press signs out
}

// The rows of the settings page, in order: what Update reports chosen.
const (
	SettingLanguage = iota // the language shown
	SettingVoice           // the voice that reads out the big moments
	SettingBuzz            // the phone's buzz
	SettingReminder        // the reminder to come back
	SettingCompare         // the comparison after a wrong answer
	SettingKeyNames        // the names on the keys (keyboard only)
	SettingAccount         // the player's account, where there is one
)

// toggleLang goes on to the next language: nynorsk, bokmål, English,
// French.
func (p *Settings) toggleLang() {
	all := localization.Languages
	for i, l := range all {
		if l == p.Tongue {
			p.Tongue = all[(i+1)%len(all)]
			break
		}
	}
	kit.ForgetLines() // lines broken in the language before
	p.Progress.Lang = p.Tongue.Name
	p.Progress.Save()
}

// settingNames are what the rows are called, by their constant.
var settingNames = [...]string{"Språk", "Stemme", "Risting", "Påminning",
	"Høyr skilnaden", "Tangentnamn", "Konto"}

// account is how it is with the account, and false when there is none.
func (p *Settings) account() (AccountState, bool) {
	if p.Account == nil {
		return AccountState{}, false
	}
	return p.Account()
}

// text is the account's value: when it was last in step, the time today
// and else the date. The row is green then, and red when it is refused:
// the time stands still while the player plays on.
func (a AccountState) text(now time.Time) string {
	synced := a.Synced.In(now.Location())
	switch {
	case a.SignedOut:
		return "Logg inn"
	case a.Leaving:
		return "Logg ut"
	case a.Synced.IsZero():
		return "–"
	case synced.Format(time.DateOnly) == now.Format(time.DateOnly):
		return synced.Format("15.04")
	}
	return synced.Format("2/1")
}

// settings are the settings that have a row, in order: the names on the
// keys, to type, only with a keyboard, and the account when there is one.
func (p *Settings) settings() []int {
	var all []int
	for i := range settingNames {
		if i == SettingKeyNames && look.Touch {
			continue
		}
		if _, ok := p.account(); i == SettingAccount && !ok {
			continue
		}
		all = append(all, i)
	}
	return all
}

// rows are the rows of the settings page, where the list stands.
func (p *Settings) rows() []control.Button {
	return p.rowsAt(p.List.Off())
}

// rowsAt lays out the rows pushed up by off (with fingers they
// scroll, as the lessons do: scroll.go).
func (p *Settings) rowsAt(off float32) []control.Button {
	var rows []control.Button
	area := p.PageRoom()
	for i, setting := range p.settings() {
		r := rl.NewRectangle(area.X, area.Y-off+float32(i)*MacRowStep,
			area.Width, MacRowH)
		if look.Touch {
			// as high as a lesson's row, so the two pages read
			// as one
			y := area.Y - off + float32(i)*(RowH+look.Pad)
			r = rl.NewRectangle(area.X, y, area.Width, RowH)
		}
		rows = append(rows, control.Button{Rect: r,
			Label: settingNames[setting], Corners: RowCorners(r)})
	}
	return rows
}

// value is the value of setting i, as its row shows it.
func (p *Settings) value(i int) string {
	switch {
	case i == SettingLanguage:
		return p.Tongue.Label
	case i == SettingAccount:
		a, _ := p.account()
		return a.text(time.Now())
	case p.on(i):
		return "På"
	}
	return "Av"
}

// on reports whether setting i is on; the language is neither on nor off.
func (p *Settings) on(i int) bool {
	switch i {
	case SettingAccount:
		a, _ := p.account()
		return !a.SignedOut && !a.Leaving && !a.Refused &&
			!a.Synced.IsZero()
	case SettingVoice:
		return !p.Progress.VoiceOff
	case SettingBuzz:
		return !p.Progress.BuzzOff
	case SettingReminder:
		return !p.Progress.RemindOff
	case SettingCompare:
		return !p.Progress.CompareOff
	case SettingKeyNames:
		return !p.Progress.KeyNamesOff
	}
	return false
}

// Draw draws the page: the rows, each with its value, and the version
// under them; the title last, over what has scrolled up under it.
func (p *Settings) Draw() {
	defer p.DrawPageHeader("Innstillingar")
	defer coverAboveList(p.State)
	rows, settings := p.rows(), p.settings()
	for n, b := range rows {
		i := settings[n]
		over := control.Hovered(b) && !p.List.Scrolling()
		fill := look.ButtonFill
		if over {
			fill = look.HoverFill
		}
		down := over && control.Held(b)
		material.DrawPuffy(b.Rect, b.Corners, fill, down)
		if down {
			b.Rect.Y += material.Sink
		}
		ts := look.TextScale()
		// the label where a lesson's number stands, in the lesson's
		// type, its capitals on the row's middle
		f := p.TextFont
		p.Text(b.Label, b.Rect.X+18, b.Rect.Y+b.Rect.Height/2-
			p.CapOffsetIn(f, 20)-p.CapHeight(f, 20)/2, 20, look.Ink)
		// the value in a window cut into the row at its right end,
		// where a lesson has «Lytt», the same size; the window's
		// ground is the indicator: green when on, an empty well
		// when off
		win, wc := rowControl(b.Rect)
		value, size := p.value(i), controlSize()
		// «Se connecter» is wider than any word of the other rows
		if more := kit.MeasureLabel(p.Tr(value), size) + size -
			win.Width; more > 0 {
			win.X, win.Width = win.X-more, win.Width+more
		}
		// as the back button: the light colour of a thing on a panel
		fill = look.Mix(look.KeyFill, rl.Black, material.RestDarken)
		ink := look.Ink
		switch {
		case i == SettingLanguage: // neither on nor off
		case p.on(i):
			fill, ink = look.Right, look.OnRight
		case i == SettingAccount:
			if a, _ := p.account(); a.Refused && !a.Leaving {
				fill, ink = look.Wrong, look.OnWrong
			}
		case !look.Dark:
			// in the dark the window is lighter than a card, and
			// only the full ink is 7 to 1 on it
			ink = look.Muted
		}
		material.DrawCutout(win, wc, fill)
		p.CentredIn(p.ButtonFont, value, win.X+win.Width/2,
			win.Y+(win.Height-size*ts)/2, size, ink)
	}
	// the version, small and dim under the rows, where it is set
	if p.Version != "" && len(rows) > 0 {
		last := rows[len(rows)-1].Rect
		version := "Versjon " + p.Version
		if p.BuiltFrom != "" {
			version += " · " + p.BuiltFrom
		}
		p.TextCentered(version, last.X+last.Width/2,
			last.Y+last.Height+2*look.Pad, 18, look.Muted)
	}
}

// Update turns the setting whose row is chosen, and saves it. It
// reports which row was chosen, -1 for none, so the game can do its
// part: the buzz felt, the reminder set anew.
func (p *Settings) Update() (chosen int) {
	settings := p.settings()
	for n, b := range p.rows() {
		i := settings[n]
		if !p.List.Chosen(b) {
			continue
		}
		switch i {
		case SettingAccount:
			return i // nothing is saved: the game asks again
		case SettingLanguage:
			p.toggleLang()
		case SettingVoice:
			p.Progress.VoiceOff = !p.Progress.VoiceOff
			if p.Progress.VoiceOff {
				p.Voice.Hush()
			}
		case SettingBuzz:
			p.Progress.BuzzOff = !p.Progress.BuzzOff
		case SettingReminder:
			p.Progress.RemindOff = !p.Progress.RemindOff
		case SettingCompare:
			p.Progress.CompareOff = !p.Progress.CompareOff
		case SettingKeyNames:
			p.Progress.KeyNamesOff = !p.Progress.KeyNamesOff
		}
		p.Progress.Save()
		return i // the rows may be others now
	}
	return -1
}

// Scroll keeps the list of rows where the finger or the wheel has
// moved it, once a frame while the page is open.
func (p *Settings) Scroll() {
	rows := p.rowsAt(0)
	h := control.RowsHeight(rows) + 3*look.Pad + 18*look.TextScale()
	p.List.Update("settings", h, listArea(p.State))
}
