//go:build audiodebug

package main

/*
#include <jni.h>
#include <stdlib.h>
#include <sys/system_properties.h>
#include <android/window.h>
#include <android_native_app_glue.h>
extern struct android_app *GetAndroidApp();

extern long long gehoerTapAt, gehoerResumedAt; // main_android.go

// keepAwake keeps the screen from going dark in the middle of a test.
static void keepAwake(void) {
	ANativeActivity_setWindowFlags(GetAndroidApp()->activity,
		AWINDOW_FLAG_KEEP_SCREEN_ON, 0);
}

// outputType asks the activity for the type of the output with this id
// (GehoerActivity.outputType); 0 when there is no such output.
static int outputType(int id) {
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return 0;
	JavaVM *vm = app->activity->vm;
	jobject act = app->activity->clazz;
	JNIEnv *env;
	// the game's thread stays joined to Java (java, main_android.go)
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
	"unsafe"

	"gehoer/internal/game"
	"gehoer/internal/sound"
)

// What the audio debug build asks the phone (internal/game/audiodebug.go).
func init() {
	sound.OutputType = func(id int) int {
		return int(C.outputType(C.int(id)))
	}
	sound.TapAt = func() int64 { return int64(C.gehoerTapAt) }
	sound.ResumedAt = func() int64 { return int64(C.gehoerResumedAt) }
	game.AudioDebug.Setting = setting
	game.AudioDebug.KeepAwake = func() { C.keepAwake() }
}

// setting reads a setting of the phone's that adb can set, and any app
// can read: adb shell setprop debug.gehoer.<name> <value>. It is kept
// till the phone starts anew. "" when it is not set.
func setting(name string) string {
	key := C.CString("debug.gehoer." + name)
	defer C.free(unsafe.Pointer(key))
	var value [C.PROP_VALUE_MAX]C.char
	C.__system_property_get(key, &value[0])
	return C.GoString(&value[0])
}
