package files

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

// A file set aside is a copy of a saved file (internal/drill/copies.go).
// On a disk it is a file like the others. In a browser it is an entry in
// localStorage, and three things are otherwise there:
//
//   - its key does not begin as the saved files' do, or the page would
//     send the copies to the server with the progress (web/account.js)
//   - it is packed, since the browser has little room
//   - when there is no room it is given up at once: it never takes the
//     room kept for the stars and the cards, and the player is not told
const asideKey = "gehoer-copies/"

// writeAside stores a copy, packed, or reports that there was no room.
func (p *parts) writeAside(name string, data []byte) bool {
	packed, err := packAside(data)
	return err == nil && p.store.set(asideKey+name, packed)
}

// readAside gives a copy, and whether there is one that can be read.
func (p *parts) readAside(name string) ([]byte, bool) {
	v, ok := p.store.get(asideKey + name)
	if !ok {
		return nil, false
	}
	data, err := unpackAside(v)
	return data, err == nil
}

func (p *parts) removeAside(name string) {
	p.store.remove(asideKey + name)
}

// packedAside begins an entry that is packed. One without it is plain:
// written by hand, as the wish to have a copy back is.
const packedAside = "flate:"

func packAside(data []byte) (string, error) {
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.DefaultCompression)
	if err == nil {
		_, err = w.Write(data)
	}
	if err == nil {
		err = w.Close()
	}
	return packedAside + base64.RawStdEncoding.EncodeToString(b.Bytes()),
		err
}

func unpackAside(entry string) ([]byte, error) {
	body, packed := strings.CutPrefix(entry, packedAside)
	if !packed {
		return []byte(entry), nil
	}
	deflated, err := base64.RawStdEncoding.DecodeString(body)
	if err != nil {
		return nil, err
	}
	r := io.LimitReader(flate.NewReader(bytes.NewReader(deflated)),
		maxUnpacked+1)
	data, err := io.ReadAll(r)
	if err == nil && len(data) > maxUnpacked {
		err = errors.New("files: a copy is too large")
	}
	return data, err
}
