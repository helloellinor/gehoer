//go:build android

package main

/*
#include <android_native_app_glue.h>
#include <jni.h>
#include <stdlib.h>
#include <string.h>
extern struct android_app* GetAndroidApp();

// call calls one of the activity's methods that takes up to two texts and
// gives one, for the caller to free; NULL when it gave null or failed. The
// net's threads call it too. They are joined to Java for the call only: one
// that ended while joined would end the app.
static char *call(const char *method, const char *sig, const char *a,
	const char *b) {
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return NULL;
	JavaVM *vm = app->activity->vm;
	JNIEnv *env;
	int joined = 0;
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK)
			return NULL;
		joined = 1;
	}
	char *out = NULL;
	if ((*env)->PushLocalFrame(env, 8) == 0) {
		jobject act = app->activity->clazz;
		jmethodID m = (*env)->GetMethodID(env,
			(*env)->GetObjectClass(env, act), method, sig);
		jstring s = NULL;
		if (m != NULL) {
			jstring x = a ? (*env)->NewStringUTF(env, a) : NULL;
			jstring y = b ? (*env)->NewStringUTF(env, b) : NULL;
			s = (*env)->CallObjectMethod(env, act, m, x, y);
		}
		if ((*env)->ExceptionCheck(env)) {
			(*env)->ExceptionClear(env);
			s = NULL;
		}
		if (s != NULL) {
			const char *c = (*env)->GetStringUTFChars(env, s, NULL);
			if (c) out = strdup(c);
			if (c) (*env)->ReleaseStringUTFChars(env, s, c);
		}
		(*env)->PopLocalFrame(env, NULL);
	} else {
		(*env)->ExceptionClear(env);
	}
	if (joined) (*vm)->DetachCurrentThread(vm);
	return out;
}
*/
import "C"

import (
	"errors"
	"net/url"
	"unsafe"

	"gehoer/internal/drill"
	"gehoer/internal/game"
)

const text = "Ljava/lang/String;"

// callActivity calls a method of GehoerActivity's that takes these texts,
// two at most, and gives a text. ok is false when it gave null or failed.
func callActivity(method string, with ...string) (answer string, ok bool) {
	sig := "("
	var args [2]*C.char
	for i, a := range with {
		sig += text
		args[i] = C.CString(a)
		defer C.free(unsafe.Pointer(args[i]))
	}
	m, g := C.CString(method), C.CString(sig+")"+text)
	defer C.free(unsafe.Pointer(m))
	defer C.free(unsafe.Pointer(g))
	out := C.call(m, g, args[0], args[1])
	if out == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out), true
}

// giveAccounts lets the player sign in, in an app built with a server's
// address. The browser comes back by a link (AndroidManifest.xml), and the
// app may have been ended meanwhile: what was asked is among the secrets.
func giveAccounts(p *game.Platform) {
	if accountServer == "" {
		return
	}
	s := &signIn{server: accountServer, app: "android",
		secrets: keystore{},
		device: func() string {
			name, _ := callActivity("deviceName")
			return name
		},
		open: func(address string) error {
			if _, ok := callActivity("browse", address); !ok {
				return errors.New("no browser opened")
			}
			return nil
		}}
	giveSignIn(p, s)
	// asked every frame, so what the browser came back with is seen as
	// the player is back
	p.Account = func() drill.Account {
		if back, ok := callActivity("takeSignedIn"); ok {
			go func() { tellSignIn(s.cameBack(back)) }()
		}
		return s.account()
	}
}

func (s *signIn) cameBack(link string) error {
	u, err := url.Parse(link)
	if err != nil {
		return errNotAsked // and not err, which has the link in it
	}
	return s.finish(u.Query())
}

// keystore is GehoerActivity's secrets, encrypted with a key that never
// leaves the Android Keystore.
type keystore struct{}

func (keystore) read(name string) (string, error) {
	value, ok := callActivity("readSecret", name)
	if !ok {
		return "", errors.New("the keystore can't read")
	}
	return value, nil
}

func (keystore) write(name, value string) error {
	if _, ok := callActivity("writeSecret", name, value); !ok {
		return errors.New("the keystore can't write")
	}
	return nil
}

// tookSecrets is the Mac's (handover_mac.go): an update keeps the Keystore.
func tookSecrets([]string) (bool, error) { return false, nil }
