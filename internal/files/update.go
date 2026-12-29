//go:build !tinyweb && !android

package files

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	_ "embed" // updatekeys.txt
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The Mac app fetches its own new version, puts it in its place, and gives
// it the player's sign-in (cmd/gehoer/newversion_mac.go). So it must know
// that the new one is ours, also when someone else can write on the site.
// Each is signed on the Mac it is built on, with a key that lies there
// alone; docs/UPDATES.md tells the whole of it.

// UpdateBundle is the app that an update is for, as its Info.plist says.
const UpdateBundle = "local.gehoer"

// Update is what versjon-mac.txt says of the newest Mac app:
//
//	2098765                      its number
//	Gehoer-mac-1.0.2098765.zip   its zip, in the same folder
//	9f86d081884c7d65…            the zip's SHA-256, in hex
//	kX2vB0…                      the signature, in base64
//
// An app from before there were signatures reads the first two lines and
// no more.
type Update struct {
	Number int64
	Zip    string
	sum    string // "" in one that is not signed
	signed []byte
}

// Channel is who an update is for. It is part of what is signed, so that
// nobody can take a test version from the test place and give it to all.
type Channel string

// The channels there are: Test is signed as it is published, and Release
// when it is let out.
const (
	Test    Channel = "test"
	Release Channel = "release"
)

//go:embed updatekeys.txt
var updateKeys string

// UpdateKeys are the public keys an update may be signed with. None means
// that signing is not set up.
func UpdateKeys() ([]ed25519.PublicKey, error) {
	return ReadUpdateKeys(updateKeys)
}

// ReadUpdateKeys reads an updatekeys.txt. What is wrong in it is an error,
// and never passed over: else a slip in the file would turn the check off.
// With the line ends of another system all of it is one comment, and a key
// that is commented out was meant to be there.
func ReadUpdateKeys(text string) (keys []ed25519.PublicKey, err error) {
	for _, r := range text {
		if r != '\n' && r != '\t' && (r < ' ' || r > '~') {
			return nil, fmt.Errorf("updatekeys.txt is damaged: it has "+
				"the character %U", r)
		}
	}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		comment := line[0] == '#'
		key, err := base64.StdEncoding.Strict().DecodeString(
			strings.TrimLeft(line, "# \t"))
		isKey := err == nil && len(key) == ed25519.PublicKeySize
		switch {
		case comment && isKey:
			return nil, errors.New("updatekeys.txt: a key is commented " +
				"out; one that is not to be used is taken away")
		case !comment && !isKey:
			return nil, errors.New("updatekeys.txt: a line is no key")
		case isKey:
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// ReadUpdate reads versjon-mac.txt. With keys the signature must be by one
// of them, for one of the channels; with none nothing is checked.
func ReadUpdate(text string, keys []ed25519.PublicKey,
	channels ...Channel) (Update, error) {
	var lines []string
	for line := range strings.Lines(text) {
		lines = append(lines, strings.TrimSpace(line))
	}
	if len(lines) < 2 {
		return Update{}, errors.New("no version is told of")
	}
	number, err := strconv.ParseInt(lines[0], 10, 64)
	if err != nil {
		return Update{}, errors.New("the version is no number")
	}
	u := Update{Number: number, Zip: lines[1]}
	if len(keys) == 0 {
		return u, nil
	}
	if len(lines) < 4 {
		return Update{}, errors.New("the update is not signed")
	}
	u.sum = lines[2]
	u.signed, err = base64.StdEncoding.Strict().DecodeString(lines[3])
	if err != nil {
		return Update{}, errors.New("the update's signature is broken")
	}
	for _, c := range []Channel{Test, Release} {
		for _, key := range keys {
			if !ed25519.Verify(key, u.message(c), u.signed) {
				continue
			}
			if !slices.Contains(channels, c) {
				return Update{}, fmt.Errorf(
					"the update is signed as a %s, and that is not "+
						"for here", c)
			}
			return u, nil
		}
	}
	return Update{}, errors.New("the update is not signed by us")
}

// message is what is signed. It begins with what it is about, so that
// nothing else signed with the key could pass for an update.
func (u Update) message(c Channel) []byte {
	return fmt.Appendf(nil, "gehoer update 2\n%s\n%s\n%d\n%s\n%s\n",
		UpdateBundle, c, u.Number, u.Zip, u.sum)
}

// CheckZip tells whether zip is the one that was signed, whole.
func (u Update) CheckZip(zip io.Reader) error {
	sum, err := sumOf(zip)
	if err != nil {
		return err
	}
	if u.sum == "" || sum != u.sum {
		return errors.New("the zip is not the one that was signed")
	}
	return nil
}

func sumOf(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Sign gives versjon-mac.txt with the signature, for the zip u tells of
// and those who follow the channel.
func (u Update) Sign(zip io.Reader, key ed25519.PrivateKey,
	c Channel) (string, error) {
	if c != Test && c != Release {
		return "", fmt.Errorf("there is no channel %q", c)
	}
	if u.Number <= 0 || u.Zip != path.Base(u.Zip) ||
		!strings.HasSuffix(u.Zip, ".zip") {
		return "", errors.New("the version or the zip's name is wrong")
	}
	sum, err := sumOf(zip)
	if err != nil {
		return "", err
	}
	u.sum = sum
	return fmt.Sprintf("%d\n%s\n%s\n%s\n", u.Number, u.Zip, u.sum,
		base64.StdEncoding.EncodeToString(
			ed25519.Sign(key, u.message(c)))), nil
}

// NewUpdateKey makes a key: the text of its private file, which is shown
// to nobody, and the line of its public half for updatekeys.txt.
func NewUpdateKey() (private, public string, err error) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return privateTitle +
			base64.StdEncoding.EncodeToString(key.Seed()) + "\n",
		base64.StdEncoding.EncodeToString(pub), nil
}

// privateTitle is the private file's first line.
const privateTitle = "gehoer update key: PRIVATE, show it to nobody\n"

// ReadPrivateKey reads what NewUpdateKey made. Its errors tell nothing of
// what is in it.
func ReadPrivateKey(text string) (ed25519.PrivateKey, error) {
	line, ours := strings.CutPrefix(text, privateTitle)
	seed, err := base64.StdEncoding.Strict().DecodeString(
		strings.TrimSpace(line))
	if !ours || err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("that file is no update key")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
