//go:build !tinyweb && !android

package main

// The signing of the Mac app's updates (docs/UPDATES.md), for the scripts:
//
//	-new-update-key <file>     makes a key: the private half in the file,
//	                           the public one written out
//	                           (scripts/make-update-key.sh)
//	-count-update-keys <file>  how many keys there are in this
//	                           updatekeys.txt; a damaged one is an error,
//	                           and not 0
//	-fits-update-key <file>    is this private key's other half among the
//	                           -known-keys (the same script)
//	-sign-update <text>        signs versjon-mac.txt, with the zip it
//	                           names beside it, and the key in the file
//	                           -update-key (scripts/publish-test.sh, and
//	                           again in scripts/release.sh)
//	-check-update <text>       tells whether an app would take it
//	                           (scripts/release.sh)
//
// Both of the last take -channel, who it is for, and -known-keys, the
// updatekeys.txt of the apps that are to take it.
//
// The private key is never written out, and no error tells of it.

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"gehoer/internal/files"
)

// updates are the flags for it. asked tells which was given, if any.
type updates struct {
	fresh, count, fits, sign, check, key, known, channel string
}

func (u *updates) flags(f *flag.FlagSet) {
	f.StringVar(&u.fresh, "new-update-key", "",
		"make a key for the Mac app's updates, in this `file`")
	f.StringVar(&u.count, "count-update-keys", "",
		"how many keys there are in this updatekeys.txt `file`")
	f.StringVar(&u.fits, "fits-update-key", "",
		"is the other half of this private key's `file` in -known-keys")
	f.StringVar(&u.sign, "sign-update", "",
		"sign the update that this versjon-mac.txt `file` tells of")
	f.StringVar(&u.key, "update-key", "",
		"with -sign-update: the private key's `file`")
	f.StringVar(&u.check, "check-update", "",
		"would an app take what this versjon-mac.txt `file` tells of")
	f.StringVar(&u.known, "known-keys", "",
		"the updatekeys.txt `file` of the apps that are to take it")
	f.StringVar(&u.channel, "channel", "",
		"who the update is for: test or release")
}

func (u *updates) asked() bool {
	return u.fresh+u.count+u.fits+u.sign+u.check != ""
}

func (u *updates) run(out io.Writer) error {
	if u.fresh != "" {
		public, err := newUpdateKey(u.fresh)
		if err == nil {
			_, err = fmt.Fprintln(out, public)
		}
		return err
	}
	if u.count != "" {
		keys, err := keysIn(u.count)
		if err == nil {
			_, err = fmt.Fprintln(out, len(keys))
		}
		return err
	}
	keys, err := keysIn(u.known)
	if err != nil {
		return err
	}
	if u.fits != "" {
		_, err := keyAmong(u.fits, keys)
		return err
	}
	if u.sign != "" {
		return signUpdate(u.sign, u.key, keys, files.Channel(u.channel))
	}
	return checkUpdate(u.check, keys, files.Channel(u.channel))
}

func keysIn(path string) ([]ed25519.PublicKey, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return files.ReadUpdateKeys(string(text))
}

func newUpdateKey(path string) (public string, err error) {
	private, public, err := files.NewUpdateKey()
	if err != nil {
		return "", err
	}
	// O_EXCL: a key that is there is never written over
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(path) // it was made here just now
		}
	}()
	_, err = f.WriteString(private)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	// read again from the disk: a key that can't be used is found now
	key, err := readUpdateKey(path)
	if err != nil {
		return "", err
	}
	got, _ := key.Public().(ed25519.PublicKey)
	if base64.StdEncoding.EncodeToString(got) != public {
		return "", errors.New("the key was not kept as it was made")
	}
	return public, nil
}

func readUpdateKey(path string) (ed25519.PrivateKey, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("others can read %s. Run: chmod 600 %q",
			path, path)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return files.ReadPrivateKey(string(text))
}

// keyAmong reads a private key whose other half must be one of keys.
func keyAmong(path string, keys []ed25519.PublicKey) (ed25519.PrivateKey,
	error) {
	key, err := readUpdateKey(path)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(keys, func(k ed25519.PublicKey) bool {
		return k.Equal(key.Public())
	}) {
		return nil, errors.New("the key is not one that the apps know " +
			"(updatekeys.txt)")
	}
	return key, nil
}

// signUpdate writes the signature into the text at path.
func signUpdate(path, keyPath string, keys []ed25519.PublicKey,
	channel files.Channel) error {
	key, err := keyAmong(keyPath, keys)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	u, err := files.ReadUpdate(string(text), nil)
	if err != nil {
		return err
	}
	zip, err := os.Open(filepath.Join(filepath.Dir(path), u.Zip))
	if err != nil {
		return err
	}
	defer zip.Close()
	signed, err := u.Sign(zip, key, channel)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(signed), 0o644); err != nil {
		return err
	}
	return checkUpdate(path, keys, channel)
}

// checkUpdate wants the text at path signed, and the zip beside it whole.
func checkUpdate(path string, keys []ed25519.PublicKey,
	channel files.Channel) error {
	if len(keys) == 0 {
		return errors.New("signing is not set up")
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	u, err := files.ReadUpdate(string(text), keys, channel)
	if err != nil {
		return err
	}
	zip, err := os.Open(filepath.Join(filepath.Dir(path), u.Zip))
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("the zip that was signed is not there")
	} else if err != nil {
		return err
	}
	defer zip.Close()
	return u.CheckZip(zip)
}
