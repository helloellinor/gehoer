package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"
)

// Azure Speech, the service that takes the pronunciation in IPA, the
// phonetic alphabet. It has the same voices as packaging/stemme.py, which
// goes by a way that takes only plain text.
//
// The key is read from the environment, AZURE_SPEECH_KEY, and the region
// from AZURE_SPEECH_REGION. The key is never printed or written down.

// ipaFile holds how words are said: for each voice's language, the word
// as it is written, in small letters, and its IPA.
const ipaFile = "packaging/ipa.json"

// lexicon is what ipaFile holds: by language («nb», «en»), then by word.
type lexicon map[string]map[string]string

// readLexicon reads ipaFile; an empty lexicon while it is missing.
func readLexicon() (lexicon, error) {
	data, err := os.ReadFile(ipaFile)
	if errors.Is(err, fs.ErrNotExist) {
		return lexicon{}, nil
	}
	if err != nil {
		return nil, err
	}
	var lex lexicon
	if err := json.Unmarshal(data, &lex); err != nil {
		return nil, fmt.Errorf("%s: %w", ipaFile, err)
	}
	return lex, nil
}

// respelt are the words internal/voice spells wrong on purpose, for a
// service that takes no IPA, and how they are written.
var respelt = map[string]string{
	"éin": "ein", "tærs": "ters", "seksst": "sekst",
}

// split takes a word from the marks that end it: «ein,» is «ein» and «,».
func split(word string) (core, end string) {
	core = strings.TrimRight(word, ".,!?")
	return core, word[len(core):]
}

// written gives a line with its words as they are written, and those that
// were respelt.
func written(line string) (plain string, tricks []string) {
	words := strings.Fields(line)
	for i, w := range words {
		core, end := split(w)
		right, ok := respelt[strings.ToLower(core)]
		if !ok {
			continue
		}
		if core != strings.ToLower(core) {
			right = strings.ToUpper(right[:1]) + right[1:]
		}
		tricks = append(tricks, right)
		words[i] = right + end
	}
	return strings.Join(words, " "), tricks
}

// ssml is the request for a line: the voice, its pace and pitch, and the
// words, those in the lexicon with their IPA. A word that was respelt must
// have IPA: the spelling is a trick, and the word alone comes out wrong.
func ssml(who speaker, line string, lex lexicon) (string, error) {
	plain, tricks := written(line)
	said := lex[who.language()]
	for _, w := range tricks {
		if said[strings.ToLower(w)] == "" {
			return "", fmt.Errorf("«%s» needs its IPA in %s",
				w, ipaFile)
		}
	}
	var words []string
	for _, w := range strings.Fields(plain) {
		core, end := split(w)
		ipa := said[strings.ToLower(core)]
		if ipa == "" {
			words = append(words, html.EscapeString(w))
			continue
		}
		words = append(words, fmt.Sprintf(
			`<phoneme alphabet="ipa" ph="%s">%s</phoneme>%s`,
			html.EscapeString(ipa), html.EscapeString(core), end))
	}
	return fmt.Sprintf(`<speak version="1.0" `+
		`xmlns="http://www.w3.org/2001/10/synthesis" xml:lang="%s">`+
		`<voice name="%s"><prosody rate="%s" pitch="%s">%s`+
		`</prosody></voice></speak>`,
		who.locale(), who, rate, pitch,
		strings.Join(words, " ")), nil
}

// azure asks the service for a request's sound, as a WAV file of 24 000
// samples a second: what stemme.py is given too, but not packed.
func azure(request string) ([]byte, error) {
	key := os.Getenv("AZURE_SPEECH_KEY")
	region := os.Getenv("AZURE_SPEECH_REGION")
	if key == "" || region == "" {
		return nil, errors.New("AZURE_SPEECH_KEY and " +
			"AZURE_SPEECH_REGION must be set")
	}
	r, err := http.NewRequest("POST", "https://"+region+
		".tts.speech.microsoft.com/cognitiveservices/v1",
		strings.NewReader(request))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Ocp-Apim-Subscription-Key", key)
	r.Header.Set("Content-Type", "application/ssml+xml")
	r.Header.Set("X-Microsoft-OutputFormat", "riff-24khz-16bit-mono-pcm")
	r.Header.Set("User-Agent", "voice-lines")
	client := http.Client{Timeout: 30 * time.Second}
	answer, err := client.Do(r)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, err
	}
	if answer.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the service answered %s %s",
			answer.Status, bytes.TrimSpace(body))
	}
	return body, nil
}
