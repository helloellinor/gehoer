//go:build ignore

// certificate makes the certificate the Mac app is signed with, once, on
// the Mac that builds it (docs/ACCOUNTS.md, «The certificate»):
//
//	go run scripts/certificate.go [-keychain path]
//
// The private key is made in memory and goes from there into the keychain.
// It is never in a file, on a command line or in what this prints. In the
// keychain it can't be taken out again, and only codesign may use it. No
// trust settings are changed: the Mac need not trust it, only know it.
//
// It prints the certificate's fingerprint and writes the certificate
// itself, which is no secret, to packaging/.
package main

/*
#cgo CFLAGS: -x objective-c -Wno-deprecated-declarations
#cgo LDFLAGS: -framework Foundation -framework Security
#import <Foundation/Foundation.h>
#import <Security/Security.h>

static SecKeychainRef keychain = NULL;

// openKeychain opens the keychain at path, or the player's own with "".
// It must be open already: nothing here may ask for a password.
static int openKeychain(const char *path) {
	SecKeychainSetUserInteractionAllowed(false);
	int s = *path ? SecKeychainOpen(path, &keychain)
		: SecKeychainCopyDefault(&keychain);
	SecKeychainStatus open = 0;
	if (s == 0) s = SecKeychainGetStatus(keychain, &open);
	if (s == 0 && !(open & kSecUnlockStateStatus))
		s = errSecInteractionNotAllowed;
	return s;
}

// there tells whether the keychain has a certificate by the name.
static int there(const char *name) {
	@autoreleasepool {
		return SecItemCopyMatching((CFDictionaryRef)@{
			(id)kSecClass: (id)kSecClassCertificate,
			(id)kSecAttrLabel: @(name),
			(id)kSecMatchSearchList: @[(id)keychain],
		}, NULL) == 0;
	}
}

// addKey puts the key in the keychain: for codesign only, and never to be
// taken out.
static int addKey(const char *name, void *key, int n) {
	@autoreleasepool {
		SecTrustedApplicationRef codesign = NULL;
		SecAccessRef access = NULL;
		int s = SecTrustedApplicationCreateFromPath("/usr/bin/codesign",
			&codesign);
		if (s) return s;
		s = SecAccessCreate((CFStringRef)@(name),
			(CFArrayRef)@[(id)codesign], &access);
		if (s) return s;
		SecExternalFormat format = kSecFormatOpenSSL;
		SecExternalItemType type = kSecItemTypePrivateKey;
		SecItemImportExportKeyParameters p = {0};
		p.version = SEC_KEY_IMPORT_EXPORT_PARAMS_VERSION;
		p.accessRef = access;
		p.keyUsage = (CFArrayRef)@[(id)kSecAttrCanSign];
		// no kSecAttrIsExtractable among them: it can't come out
		p.keyAttributes = (CFArrayRef)@[(id)kSecAttrIsPermanent,
			(id)kSecAttrIsSensitive];
		CFArrayRef items = NULL;
		NSData *data = [NSData dataWithBytesNoCopy:key length:n
			freeWhenDone:NO];
		s = SecItemImport((CFDataRef)data, NULL, &format, &type, 0, &p,
			keychain, &items);
		if (s) return s;
		SecKeychainAttribute label = {kSecKeyPrintName,
			(UInt32)strlen(name), (void *)name};
		SecKeychainAttributeList all = {1, &label};
		return SecKeychainItemModifyAttributesAndData(
			(SecKeychainItemRef)CFArrayGetValueAtIndex(items, 0),
			&all, 0, NULL);
	}
}

static int addCertificate(void *der, int n) {
	@autoreleasepool {
		SecCertificateRef c = SecCertificateCreateWithData(NULL,
			(CFDataRef)[NSData dataWithBytes:der length:n]);
		return c ? SecCertificateAddToKeychain(c, keychain) : -1;
	}
}
*/
import "C"

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"
	"unsafe"
)

// certificateName is what the keychain, and macOS when it asks, call it.
const certificateName = "Gehør app signing"

func main() {
	log.SetFlags(0)
	path := flag.String("keychain", "", "another keychain, for a trial")
	out := flag.String("out", "packaging", "where the certificate goes")
	flag.Parse()
	name, at := C.CString(certificateName), C.CString(*path)
	must("open the keychain", C.openKeychain(at))
	if C.there(name) != 0 {
		log.Fatalf("%q is in the keychain already. Nothing is changed.",
			certificateName)
	}

	key, err := rsa.GenerateKey(rand.Reader, 3072)
	check(err)
	number, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1),
		120))
	check(err)
	now := time.Now().UTC()
	c := &x509.Certificate{SerialNumber: number,
		Subject:   pkix.Name{CommonName: certificateName},
		NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(20, 0, 0),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},

		BasicConstraintsValid: true} // and it is no authority
	der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey,
		key)
	check(err)
	secret := x509.MarshalPKCS1PrivateKey(key)
	must("keep the key", C.addKey(name, unsafe.Pointer(&secret[0]),
		C.int(len(secret))))
	clear(secret)
	must("keep the certificate", C.addCertificate(unsafe.Pointer(&der[0]),
		C.int(len(der))))

	sum := fmt.Sprintf("%X", sha1.Sum(der))
	check(os.WriteFile(*out+"/certificate.cer", der, 0o644))
	check(os.WriteFile(*out+"/certificate.sha1", []byte(sum+"\n"), 0o644))
	fmt.Printf("%s\n%s\nto %s\n", certificateName, sum,
		c.NotAfter.Format(time.DateOnly))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func must(what string, status C.int) {
	if status != 0 {
		log.Fatalf("could not %s: %d", what, int(status))
	}
}
