package main

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"testing"
)

// Not every passkey is ES256: Windows makes RS256, and some keys on a ring
// EdDSA. An account made with one of them must open again, here and at the
// studio's reader.
func TestOtherKindsOfPasskey(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []struct {
		name string
		alg  int
		key  crypto.Signer
		sign func(signed []byte) ([]byte, error)
	}{
		{"RS256", -257, rsaKey, func(b []byte) ([]byte, error) {
			h := sha256.Sum256(b)
			return rsaKey.Sign(rand.Reader, h[:], crypto.SHA256)
		}},
		{"EdDSA", -8, edKey, func(b []byte) ([]byte, error) {
			return ed25519.Sign(edKey, b), nil // of all, unhashed
		}},
	} {
		t.Run(kind.name, func(t *testing.T) {
			x := newTester(t)
			p := newTestPasskey(t) // for the names in it
			made := p.registration(t, x.challenge())
			spki, err := x509.MarshalPKIXPublicKey(kind.key.Public())
			if err != nil {
				t.Fatal(err)
			}
			made["key"], made["alg"] = b64(spki), kind.alg
			x.wantSession("registrer", x.do("POST",
				"/gehoer-lagring/registrer", "", made))

			signed := func() map[string]any {
				ad := authData(testDomain)
				cd := clientData("webauthn.get", x.challenge(),
					"https://"+testDomain)
				h := sha256.Sum256(cd)
				sig, err := kind.sign(append(ad, h[:]...))
				if err != nil {
					t.Fatal(err)
				}
				return map[string]any{"konto": p.account, "id": p.id,
					"clientDataJSON": b64(cd), "signature": b64(sig),
					"authenticatorData": b64(authData(testDomain))}
			}
			x.wantSession("logg-inn", x.do("POST",
				"/gehoer-lagring/logg-inn", "", signed()))
			if w := x.do("POST", root+"app/proof", "",
				signed()); w.Code != 200 {
				t.Errorf("app/proof: %d %s", w.Code, w.Body)
			}
			// a signature that no key has made
			wrong := signed()
			wrong["signature"] = b64(make([]byte, 64))
			x.wantStatus("a wrong signature", x.do("POST",
				"/gehoer-lagring/logg-inn", "", wrong), 401)
		})
	}
}
