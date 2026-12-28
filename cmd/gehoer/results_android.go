//go:build android

package main

/*
#include <jni.h>
#include <android_native_app_glue.h>
extern struct android_app *GetAndroidApp();

// in raylib's copy for Android (cmd/patchraylib/native/heard.h)
extern int gehoer_audio_output(int *underruns, int *device, int *opened);

// externalFolder is the app's folder that adb can read; NULL when there is
// none.
static const char *externalFolder(void) {
	struct android_app *app = GetAndroidApp();
	return app ? app->activity->externalDataPath : NULL;
}

// outputKindOf asks the activity for the type of the output with this id
// (GehoerActivity.outputType); 0 when it cannot. The thread that asks stays
// joined to Java, so it must always be the same one.
static int outputKindOf(int id) {
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return 0;
	JavaVM *vm = app->activity->vm;
	jobject act = app->activity->clazz;
	JNIEnv *env;
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK &&
		(*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return 0;
	jclass c = (*env)->GetObjectClass(env, act);
	jmethodID m = (*env)->GetMethodID(env, c, "outputType", "(I)I");
	int kind = m ? (*env)->CallIntMethod(env, act, m, (jint)id) : 0;
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		kind = 0;
	}
	(*env)->DeleteLocalRef(env, c);
	return kind;
}
*/
import "C"

import (
	"path/filepath"

	"gehoer/internal/game"
)

// keepResults has the bars struck in Rytme kept in a file on the phone,
// when the app is a trial.
func keepResults(p *game.Platform) {
	folder := C.GoString(C.externalFolder())
	if folder == "" {
		return
	}
	p.KeepResult = keepBars(filepath.Join(folder, "rhythm.json"), playedOn)
}

// playedOn adds to a bar what it was heard on.
func playedOn(k *kept) {
	var underruns, device, opened C.int
	if C.gehoer_audio_output(&underruns, &device, &opened) != 0 {
		k.Underruns, k.Stream = int(underruns), int(opened)
		k.Output = outputKind(int(C.outputKindOf(device)))
	}
}
