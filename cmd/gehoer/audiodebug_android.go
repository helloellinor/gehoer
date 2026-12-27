//go:build audiodebug

package main

/*
#include <jni.h>
#include <android_native_app_glue.h>
extern struct android_app *GetAndroidApp();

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

import "gehoer/internal/sound"

// What the audio debug build asks the phone (internal/game/audiodebug.go).
func init() {
	sound.OutputType = func(id int) int {
		return int(C.outputType(C.int(id)))
	}
}
