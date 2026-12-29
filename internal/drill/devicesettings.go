package drill

import "encoding/json"

// Some of what framgang.json holds is of the device and not of the
// player: the phone may buzz and the Mac be silent. An app that shares
// its progress sends the file without these (Shared), and keeps its own
// when it takes in what the account has (TakeShared).
//
// The browsers of one account do share all but langAtStart, as they have
// from the start (web/account.js). An app neither changes theirs nor
// takes them.
var deviceSettings = []string{"langAtStart", "voiceOff", "buzzOff",
	"remindOff", "keyNamesOff"}

// Shared is framgang.json without the settings of this device.
func Shared(own []byte) ([]byte, error) {
	fields, err := fieldsOf(own)
	if err != nil {
		return nil, err
	}
	for _, name := range deviceSettings {
		delete(fields, name)
	}
	return json.MarshalIndent(fields, "", "  ")
}

// TakeShared is the account's framgang.json, for this device: with its
// own settings, and in the language chosen here, if one is.
func TakeShared(account, own []byte) ([]byte, error) {
	fields, err := fieldsOf(account)
	if err != nil {
		return nil, err
	}
	ours, err := fieldsOf(own)
	if err != nil {
		return nil, err
	}
	for _, name := range deviceSettings {
		delete(fields, name)
		if value, ok := ours[name]; ok {
			fields[name] = value
		}
	}
	if lang, ok := ours["lang"]; ok {
		fields["lang"] = lang
	}
	return json.MarshalIndent(fields, "", "  ")
}

// fieldsOf reads the fields as they are written, so that one a newer game
// has added is not lost. No file at all has none.
func fieldsOf(file []byte) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if len(file) == 0 {
		return fields, nil
	}
	err := json.Unmarshal(file, &fields)
	if fields == nil { // the file was null
		fields = map[string]json.RawMessage{}
	}
	return fields, err
}
