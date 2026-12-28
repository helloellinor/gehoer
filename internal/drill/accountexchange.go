package drill

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
)

// What is asked, and the statuses that mean something here. They are not
// taken from net/http, for this is built into the page too, where that is
// many times larger than the game's own code.
const (
	methodGet, methodPut = "GET", "PUT"

	okay         = 200
	noContent    = 204
	badRequest   = 400
	unauthorized = 401
	notFound     = 404
	conflict     = 409
	tooLarge     = 413
	noRoom       = 507
)

// Ask puts one question to the account's server: a path below its
// address, and what goes with it. It fails when no answer came.
type Ask func(method, path string, body []byte) (status int,
	answer []byte, err error)

// MostPlain is the most that a server takes and gives, unpacked.
const MostPlain = 32 << 20

// ErrRefused is Exchange's error when the server will not have what was
// sent, and would not the next time either.
var ErrRefused = errors.New("drill: the account does not take it")

// Exchange sends a document to the account's server, but not the answers
// that it has (accountlines.go), and gives what came back. A server from
// before that knows only whole documents, and gets one.
func Exchange(ask Ask, document []byte) (Reply, error) {
	// once more if another device came between the two questions
	for range 2 {
		status, body, err := ask(methodGet, "progress/marks", nil)
		if err != nil {
			return Reply{}, err
		}
		if status == notFound {
			return exchangeWhole(ask, document)
		}
		var marks Marks
		if status != okay {
			return Reply{}, unwanted(status)
		}
		if json.Unmarshal(body, &marks) != nil {
			return Reply{}, errUnreadable
		}
		r, err := sendAdded(ask, document, marks)
		if !errors.Is(err, ErrOtherBeginning) {
			return r, err
		}
	}
	return Reply{}, ErrOtherBeginning
}

var errUnreadable = errors.New("the server's answer can't be read")

func sendAdded(ask Ask, document []byte, marks Marks) (r Reply, err error) {
	short, err := Shorten(document, marks)
	if err != nil {
		return r, err
	}
	data, err := json.Marshal(short)
	if err != nil {
		return r, err
	}
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	_, err = z.Write(data)
	if err == nil {
		err = z.Close()
	}
	if err != nil {
		return r, err
	}
	status, body, err := ask(methodPut, "progress/added",
		packed.Bytes())
	switch {
	case err != nil || status == noContent:
		return r, err
	case status == conflict:
		return r, ErrOtherBeginning
	case status != okay:
		return r, unwanted(status)
	}
	var reply struct {
		Newer  bool   `json:"newer"`
		Repair string `json:"bot"`
		Shortened
	}
	if json.Unmarshal(body, &reply) != nil {
		return r, errUnreadable
	}
	r.Repair = reply.Repair
	if !reply.Newer {
		return r, nil
	}
	if reply.Document != nil {
		own, err := FilesIn(document)
		if err == nil {
			r.Newer, err = reply.Whole(own)
		}
		if err == nil {
			return r, nil
		}
	}
	r.Newer, err = getWhole(ask)
	return r, err
}

// exchangeWhole sends all of the document, as the browsers do.
func exchangeWhole(ask Ask, document []byte) (r Reply, err error) {
	status, body, err := ask(methodPut, "framgang?"+WithoutSettings,
		document)
	switch {
	case err != nil || status == noContent:
		return r, err
	case status != okay:
		return r, unwanted(status)
	}
	var reply struct {
		Newer  bool   `json:"newer"`
		Apart  bool   `json:"apart"`
		Repair string `json:"bot"`
	}
	if json.Unmarshal(body, &reply) != nil {
		return r, errUnreadable
	}
	r.Repair = reply.Repair
	if reply.Apart {
		return r, ErrBeside
	}
	if reply.Newer {
		r.Newer, err = getWhole(ask)
	}
	return r, err
}

func getWhole(ask Ask) ([]byte, error) {
	status, body, err := ask(methodGet, "framgang", nil)
	if err == nil && status != okay {
		err = unwanted(status)
	}
	if err != nil {
		return nil, err
	}
	return body, nil
}

// unwanted is what a status other than those hoped for means.
func unwanted(status int) error {
	switch status {
	case unauthorized:
		return ErrSignedOut
	case badRequest, tooLarge,
		noRoom:
		return fmt.Errorf("%w: %d", ErrRefused, status)
	}
	return fmt.Errorf("the server answers %d", status)
}
