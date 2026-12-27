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
	"runtime"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/rhythm"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// keepResults has the bars struck in Rytme kept in a file. The phone is
// asked and the file is written on a thread of its own: the drawing thread
// only hands the bar over, and never waits. When the writing does not keep
// up, the bar is let go.
func keepResults() func(rhythm.Result) {
	folder := C.GoString(C.externalFolder())
	if folder == "" {
		return nil
	}
	path := filepath.Join(folder, "rhythm.json")
	bars := make(chan rhythm.Result, 4)
	go func() {
		runtime.LockOSThread() // joined to Java (outputKindOf)
		for r := range bars {
			if err := keep(path, playedOn(r)); err != nil {
				rl.TraceLog(rl.LogWarning,
					"GEHOER: rhythm.json: %s", err.Error())
			}
		}
	}()
	return func(r rhythm.Result) {
		select {
		case bars <- r:
		default:
		}
	}
}

// playedOn adds to a bar what it was heard on.
func playedOn(r rhythm.Result) kept {
	k := kept{Time: time.Now().UTC().Truncate(time.Second),
		Version: game.Version, Output: "unknown", Underruns: -1,
		Result: r}
	var underruns, device, opened C.int
	if C.gehoer_audio_output(&underruns, &device, &opened) != 0 {
		k.Underruns, k.Stream = int(underruns), int(opened)
		k.Output = outputKind(int(C.outputKindOf(device)))
	}
	return k
}
