//go:build !tinyweb && !android

package files

import (
	"bufio"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"strconv"
	"strings"
	"testing"
)

// testKey is made here and forgotten: no key lies in the repository.
func testKey(t *testing.T) (ed25519.PrivateKey, ed25519.PublicKey) {
	t.Helper()
	private, public, err := NewUpdateKey()
	if err != nil {
		t.Fatal(err)
	}
	key, err := ReadPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	known, err := ReadUpdateKeys("# a test's\n\n" + public + "\n")
	if err != nil || len(known) != 1 || !known[0].Equal(key.Public()) {
		t.Fatalf("the public half: %v, %v", known, err)
	}
	return key, known[0]
}

func signedUpdate(t *testing.T, key ed25519.PrivateKey) string {
	t.Helper()
	return signedFor(t, key, Release)
}

func signedFor(t *testing.T, key ed25519.PrivateKey, c Channel) string {
	t.Helper()
	u := Update{Number: 200, Zip: "Gehoer-mac-1.0.200.zip"}
	text, err := u.Sign(strings.NewReader("the zip"), key, c)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// An update is taken by the key in use and by the spare, and by no other;
// and not one letter of what was signed can be changed.
func TestReadUpdate(t *testing.T) {
	key, public := testKey(t)
	spare, spares := testKey(t)
	stranger, _ := testKey(t)
	keys := []ed25519.PublicKey{public, spares}
	text := signedUpdate(t, key)
	for name, good := range map[string]string{
		"in use": text, "the spare": signedUpdate(t, spare),
		"lines from Windows": strings.ReplaceAll(text, "\n", "\r\n"),
		"a line more":        text + "for a later app\n",
	} {
		u, err := ReadUpdate(good, keys, Release)
		if err != nil || u.Number != 200 ||
			u.Zip != "Gehoer-mac-1.0.200.zip" {
			t.Errorf("%s: %+v, %v", name, u, err)
		}
		if err := u.CheckZip(strings.NewReader("the zip")); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, other := range []string{"", "the zi", "the zip.", "The zip"} {
			if u.CheckZip(strings.NewReader(other)) == nil {
				t.Errorf("%s: the zip %q is taken", name, other)
			}
		}
	}

	l := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	with := func(i int, line string) string {
		c := append([]string(nil), l...)
		c[i] = line
		return strings.Join(c, "\n")
	}
	for name, bad := range map[string]string{
		"nothing":            "",
		"not signed":         l[0] + "\n" + l[1] + "\n",
		"no signature":       strings.Join(l[:3], "\n"),
		"an empty signature": with(3, ""),
		"a cut signature":    with(3, l[3][:40]),
		"no base64":          with(3, "*"+l[3][1:]),
		"another number":     with(0, "201"),
		"another zip":        with(1, "Gehoer-mac-1.0.199.zip"),
		"another sum":        with(2, strings.Repeat("0", 64)),
		"a stranger's":       signedUpdate(t, stranger),
		"a test version":     signedFor(t, key, Test),
		"the lines out of row": l[0] + "\n" + l[1] + "\n" + l[3] + "\n" +
			l[2],
	} {
		if u, err := ReadUpdate(bad, keys, Release); err == nil {
			t.Errorf("%s is taken: %+v", name, u)
		}
	}
	for _, c := range []Channel{Test, Release} {
		// the tester's app takes both, and one that follows none nothing
		_, err := ReadUpdate(signedFor(t, key, c), keys, Test, Release)
		if err != nil {
			t.Errorf("the tester's app and a %s: %v", c, err)
		}
		if _, err := ReadUpdate(signedFor(t, key, c), keys); err == nil {
			t.Errorf("a %s is taken by one that follows nothing", c)
		}
	}
	for i := range text {
		b := []byte(text)
		b[i] ^= 1
		if _, err := ReadUpdate(string(b), keys, Release); err == nil &&
			b[i] > ' ' && text[i] > ' ' {
			t.Errorf("changed at %d (%q), it is taken", i, text[i])
		}
	}
}

// Without keys all is as before there were any, signed or not.
func TestReadUpdateWithoutKeys(t *testing.T) {
	key, _ := testKey(t)
	signed := signedUpdate(t, key)
	for _, text := range []string{signed, "200\nGehoer-mac-1.0.200.zip\n",
		"200\nGehoer-mac-1.0.200.zip\nx\ny", "200\n", "", "a\nb\n",
		" 200 \r\n Gehoer-mac-1.0.200.zip"} {
		number, zip, ok := readBefore(text)
		u, err := ReadUpdate(text, nil)
		if (err == nil) != ok || u.Number != number || u.Zip != zip {
			t.Errorf("%q: %+v, %v; before: %d %q %v", text, u, err,
				number, zip, ok)
		}
	}
	if _, zip, ok := readBefore(signed); !ok ||
		zip != "Gehoer-mac-1.0.200.zip" {
		t.Error("an app from before can't read what is signed")
	}
}

// readBefore is how the apps from before 2026-12-29 read the file, word
// for word: they must go on finding their way to the new ones.
func readBefore(text string) (newest int64, zip string, ok bool) {
	sc := bufio.NewScanner(strings.NewReader(text))
	var lines []string
	for sc.Scan() {
		lines = append(lines, strings.TrimSpace(sc.Text()))
	}
	if len(lines) < 2 {
		return 0, "", false
	}
	newest, err := strconv.ParseInt(lines[0], 10, 64)
	if err != nil {
		return 0, "", false
	}
	return newest, lines[1], true
}

// The keys in the repository can be read, and are public ones. A slip in
// the file is an error, and never the same as no keys.
func TestUpdateKeys(t *testing.T) {
	if _, err := UpdateKeys(); err != nil {
		t.Error(err)
	}
	if strings.Contains(updateKeys, strings.TrimSpace(privateTitle)) {
		t.Fatal("A PRIVATE KEY IS IN updatekeys.txt")
	}
	private, public, err := NewUpdateKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"x", public[:20], public + public,
		private, public + " # mine"} {
		if keys, err := ReadUpdateKeys(bad); err == nil {
			t.Errorf("a slip gives %d keys and no error", len(keys))
		}
	}
	// damaged so that it once was read as having none
	for _, bad := range []string{"# in use\r" + public + "\r",
		"# in use\r\n" + public + "\r\n", "#" + public, "## " + public,
		"\ufeff# none", "# in use\u2028" + public, "# none\x00"} {
		if keys, err := ReadUpdateKeys(bad); err == nil {
			t.Errorf("%q gives %d keys and no error", bad, len(keys))
		}
	}
	for _, none := range []string{"", "\n", "# none yet\n\n\t\n"} {
		if keys, err := ReadUpdateKeys(none); err != nil || keys != nil {
			t.Errorf("%q: %v, %v", none, keys, err)
		}
	}
	seed := strings.Split(private, "\n")[1]
	for _, bad := range []string{"", seed, public,
		privateTitle + seed[:30], privateTitle} {
		_, err := ReadPrivateKey(bad)
		if err == nil || strings.Contains(err.Error(), seed[:30]) {
			t.Error("a broken private key is taken, or told of")
		}
	}
	if _, err := base64.StdEncoding.DecodeString(seed); err != nil {
		t.Error(err)
	}
}

func TestSignRefuses(t *testing.T) {
	key, _ := testKey(t)
	for _, u := range []Update{{Number: 0, Zip: "a.zip"},
		{Number: 1, Zip: "../a.zip"}, {Number: 1, Zip: "a.dmg"},
		{Number: 1}} {
		_, err := u.Sign(strings.NewReader(""), key, Release)
		if err == nil {
			t.Errorf("%+v is signed", u)
		}
	}
	u := Update{Number: 1, Zip: "a.zip"}
	if _, err := u.Sign(strings.NewReader(""), key, "all"); err == nil {
		t.Error("signed for a channel that is not there")
	}
}

func TestUpdateBundle(t *testing.T) {
	plist, err := os.ReadFile("../../packaging/Info.plist")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plist), "<key>CFBundleIdentifier</key>\n"+
		"\t<string>"+UpdateBundle+"</string>") {
		t.Error("Info.plist has another name than ", UpdateBundle)
	}
}
