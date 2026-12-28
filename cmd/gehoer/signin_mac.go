//go:build darwin && !android && !tinyweb

package main

/*
#cgo CFLAGS: -x objective-c -Wno-deprecated-declarations
#cgo LDFLAGS: -framework Cocoa -framework Security
#cgo LDFLAGS: -framework SystemConfiguration
#import <Cocoa/Cocoa.h>
#import <Security/Security.h>
#import <SystemConfiguration/SystemConfiguration.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

// hardened tells whether the app is signed with the hardened runtime
// (package-mac.sh). Without it any program could start the app with code
// of its own put in, and read the secrets that way.
static int hardened(void) {
	SecCodeRef self = NULL;
	SecStaticCodeRef code = NULL;
	CFDictionaryRef info = NULL;
	int is = 0;
	if (SecCodeCopySelf(kSecCSDefaultFlags, &self) == 0 &&
		SecCodeCopyStaticCode(self, kSecCSDefaultFlags, &code) == 0 &&
		SecCodeCopySigningInformation(code, kSecCSSigningInformation,
			&info) == 0) {
		NSNumber *flags = (id)CFDictionaryGetValue(info,
			kSecCodeInfoFlags);
		is = (flags.unsignedIntValue & kSecCodeSignatureRuntime) != 0;
	}
	if (info) CFRelease(info);
	if (code) CFRelease(code);
	if (self) CFRelease(self);
	return is;
}

// secretQuery names one secret of this app's in the player's keychain.
static NSMutableDictionary *secretQuery(const char *name) {
	NSString *app = NSBundle.mainBundle.bundleIdentifier;
	return [@{
		(id)kSecClass: (id)kSecClassGenericPassword,
		(id)kSecAttrService: app ? app : @"local.gehoer",
		(id)kSecAttrAccount: @(name),
	} mutableCopy];
}

// noDialogs has the keychain answer no where it would ask the player. The
// app reads only what it made itself, so there is nothing to ask of.
static void noDialogs(void) { SecKeychainSetUserInteractionAllowed(false); }

// readSecret gives the secret, for the caller to free; NULL when there is
// none, or on an error, which is then in *status.
static char *readSecret(const char *name, int *status) {
	@autoreleasepool {
		NSMutableDictionary *q = secretQuery(name);
		q[(id)kSecReturnData] = @YES;
		CFTypeRef data = NULL;
		*status = SecItemCopyMatching((CFDictionaryRef)q, &data);
		// not found; or another build's, which was put in place
		// without being handed it (handover_mac.go)
		if (*status == errSecItemNotFound ||
			*status == errSecAuthFailed) *status = 0;
		if (data == NULL) return NULL;
		CFIndex n = CFDataGetLength(data);
		char *text = malloc(n + 1);
		memcpy(text, CFDataGetBytePtr(data), n);
		text[n] = 0;
		CFRelease(data);
		return text;
	}
}

// deleteSecret takes the secret away, another build's too. SecItemDelete
// may not do that.
static int deleteSecret(const char *name) {
	@autoreleasepool {
		NSMutableDictionary *q = secretQuery(name);
		q[(id)kSecReturnRef] = @YES;
		CFTypeRef item = NULL;
		int s = SecItemCopyMatching((CFDictionaryRef)q, &item);
		if (s == errSecItemNotFound) return 0;
		if (s == 0) s = SecKeychainItemDelete((SecKeychainItemRef)item);
		if (item) CFRelease(item);
		return s;
	}
}

// writeSecret keeps the secret, in place of one there is. Another build's
// can't be changed, and is taken away first.
static int writeSecret(const char *name, const char *value) {
	@autoreleasepool {
		NSData *data = [NSData dataWithBytes:value
			length:strlen(value)];
		NSMutableDictionary *q = secretQuery(name);
		int s = SecItemUpdate((CFDictionaryRef)q, (CFDictionaryRef)
			@{(id)kSecValueData: data});
		if (s == 0) return 0;
		if (s != errSecItemNotFound && (s = deleteSecret(name)) != 0)
			return s;
		q[(id)kSecValueData] = data;
		q[(id)kSecAttrLabel] = @"Gehør";
		return SecItemAdd((CFDictionaryRef)q, NULL);
	}
}

static int openPage(const char *address) {
	@autoreleasepool {
		NSURL *url = [NSURL URLWithString:@(address)];
		return url && [NSWorkspace.sharedWorkspace openURL:url];
	}
}

// comeForward puts the game in front again, after the browser.
static void comeForward(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApp activateIgnoringOtherApps:YES];
	});
}

// computerName is what the player calls the Mac, for the caller to free.
static char *computerName(void) {
	CFStringRef name = SCDynamicStoreCopyComputerName(NULL, NULL);
	if (name == NULL) return NULL;
	char text[256] = "";
	CFStringGetCString(name, text, sizeof text, kCFStringEncodingUTF8);
	CFRelease(name);
	return strdup(text);
}

// machineID is the Mac's own number.
static int machineID(unsigned char *id) {
	struct timespec wait = {1, 0};
	return gethostuuid(id, &wait);
}
*/
import "C"

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
	"unsafe"

	"gehoer/internal/game"
)

// giveAccounts lets the player sign in, in an app built with a server's
// address and signed with the hardened runtime.
func giveAccounts(p *game.Platform) {
	if accountServer == "" || C.hardened() == 0 {
		return
	}
	var id [16]C.uchar
	if C.machineID(&id[0]) != 0 {
		return
	}
	h := sha256.Sum256(C.GoBytes(unsafe.Pointer(&id[0]), 16))
	noDialogs()
	s := &signIn{server: accountServer, app: "mac", secrets: keychain{},
		machine: fmt.Sprintf("%x", h[:16]), device: macName,
		open: openPage}
	wait := &awaited{finish: s.finish, done: s.server + "app/done",
		forward: func() { C.comeForward() }}
	s.listen = wait.listen
	giveSignIn(p, s)
}

// noDialogs has the keychain never ask the player anything.
func noDialogs() { C.noDialogs() }

func macName() string {
	name := C.computerName()
	if name == nil {
		return "Mac"
	}
	defer C.free(unsafe.Pointer(name))
	return C.GoString(name)
}

func openPage(address string) error {
	a := C.CString(address)
	defer C.free(unsafe.Pointer(a))
	if C.openPage(a) == 0 {
		return errors.New("no browser opened")
	}
	return nil
}

// keychain is the player's own keychain. What the app puts there, only this
// very build may read; it hands it to the next one (handover_mac.go).
type keychain struct{}

func (keychain) read(name string) (string, error) {
	n := C.CString(name)
	defer C.free(unsafe.Pointer(n))
	var status C.int
	text := C.readSecret(n, &status)
	if text == nil {
		return "", keychainError(status)
	}
	defer C.free(unsafe.Pointer(text))
	return C.GoString(text), nil
}

func (keychain) write(name, value string) error {
	n, v := C.CString(name), C.CString(value)
	defer C.free(unsafe.Pointer(n))
	defer C.free(unsafe.Pointer(v))
	if value == "" {
		return keychainError(C.deleteSecret(n))
	}
	return keychainError(C.writeSecret(n, v))
}

func keychainError(status C.int) error {
	if status == 0 {
		return nil
	}
	return fmt.Errorf("the keychain answered %d", int(status))
}

// awaited is the browser coming back on the Mac: to a port on 127.0.0.1
// that only this Mac reaches, open while a sign-in is under way. A link of
// our own could be claimed by another app; a port the game holds can not.
type awaited struct {
	finish  func(url.Values) error
	done    string // the page to go on to
	forward func()

	mu   sync.Mutex
	stop context.CancelFunc // ends the one before
}

func (a *awaited) listen(language string) (port int, err error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, errors.New("no port to wait on")
	}
	ctx, stop := context.WithTimeout(context.Background(), askingLasts)
	a.mu.Lock()
	if a.stop != nil {
		a.stop()
	}
	a.stop = stop
	a.mu.Unlock()
	server := &http.Server{ReadTimeout: 10 * time.Second,
		IdleTimeout: time.Second, MaxHeaderBytes: 16 << 10,
		Handler: a.handler(l.Addr().String(), language, stop)}
	go func() { _ = server.Serve(l) }() // till it is closed, below
	go func() {
		<-ctx.Done()
		// the browser gets its answer first
		end, cancel := context.WithTimeout(context.Background(),
			5*time.Second)
		defer cancel()
		_ = server.Shutdown(end)
	}()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// handler answers the browser. host is the address it must have asked: a
// page elsewhere, with a name of its own that points here, has another.
func (a *awaited) handler(host, language string, stop func()) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		if r.Method != http.MethodGet || r.Host != host ||
			r.URL.Path != "/signed-in" {
			http.NotFound(w, r)
			return
		}
		err := a.finish(r.URL.Query())
		tellSignIn(err)
		if errors.Is(err, errNotAsked) {
			http.NotFound(w, r) // and it goes on waiting
			return
		}
		// on to a page without the code in its address
		next := a.done
		if err != nil {
			next += "?no"
		}
		next += "#lang=" + url.QueryEscape(language)
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, next, http.StatusSeeOther)
		a.forward()
		stop()
	})
}
