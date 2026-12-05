//go:build android

package main

/*
#include <android/native_window.h>
#include <android_native_app_glue.h>
extern struct android_app* GetAndroidApp();

// windowSize gives the size of the app window in pixels, 0 when there is none.
static void windowSize(int *w, int *h) {
	struct android_app *app = GetAndroidApp();
	*w = 0; *h = 0;
	if (app == NULL || app->window == NULL) return;
	*w = ANativeWindow_getWidth(app->window);
	*h = ANativeWindow_getHeight(app->window);
}

#include <jni.h>

// insets reads from the phone, in pixels: the radius of the screen's rounded
// corners, and how far up from the bottom edge a swipe goes home (the
// mandatory system gesture area), which taps must keep clear of.
static void insets(int *corner, int *gesture, int *cut) {
	*corner = 0; *gesture = 0; cut[0] = cut[1] = cut[2] = cut[3] = 0;
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return;
	ANativeActivity *a = app->activity;
	JNIEnv *env;
	int attached = 0;
	if ((*a->vm)->GetEnv(a->vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		if ((*a->vm)->AttachCurrentThread(a->vm, &env, NULL) != JNI_OK) return;
		attached = 1;
	}
	jobject win = (*env)->CallObjectMethod(env, a->clazz,
		(*env)->GetMethodID(env, (*env)->GetObjectClass(env, a->clazz), "getWindow", "()Landroid/view/Window;"));
	jobject decor = win ? (*env)->CallObjectMethod(env, win,
		(*env)->GetMethodID(env, (*env)->GetObjectClass(env, win), "getDecorView", "()Landroid/view/View;")) : NULL;
	jobject ins = decor ? (*env)->CallObjectMethod(env, decor,
		(*env)->GetMethodID(env, (*env)->GetObjectClass(env, decor), "getRootWindowInsets", "()Landroid/view/WindowInsets;")) : NULL;
	if (ins) {
		jclass ic = (*env)->GetObjectClass(env, ins);
		jobject rc = (*env)->CallObjectMethod(env, ins, (*env)->GetMethodID(env, ic, "getRoundedCorner", "(I)Landroid/view/RoundedCorner;"), 3); // bottom left
		if (rc) *corner = (*env)->CallIntMethod(env, rc, (*env)->GetMethodID(env, (*env)->GetObjectClass(env, rc), "getRadius", "()I"));
		jclass tc = (*env)->FindClass(env, "android/view/WindowInsets$Type");
		jint type = tc ? (*env)->CallStaticIntMethod(env, tc, (*env)->GetStaticMethodID(env, tc, "mandatorySystemGestures", "()I")) : 0;
		jobject in = type ? (*env)->CallObjectMethod(env, ins, (*env)->GetMethodID(env, ic, "getInsets", "(I)Landroid/graphics/Insets;"), type) : NULL;
		if (in) *gesture = (*env)->GetIntField(env, in, (*env)->GetFieldID(env, (*env)->GetObjectClass(env, in), "bottom", "I"));
		// the camera hole: the first bounding rectangle of the display cutout
		jobject dc = (*env)->CallObjectMethod(env, ins, (*env)->GetMethodID(env, ic, "getDisplayCutout", "()Landroid/view/DisplayCutout;"));
		jobject list = dc ? (*env)->CallObjectMethod(env, dc, (*env)->GetMethodID(env, (*env)->GetObjectClass(env, dc), "getBoundingRects", "()Ljava/util/List;")) : NULL;
		if (list) {
			jclass lc = (*env)->GetObjectClass(env, list);
			jint n = (*env)->CallIntMethod(env, list, (*env)->GetMethodID(env, lc, "size", "()I"));
			if (n > 0) {
				jobject r = (*env)->CallObjectMethod(env, list, (*env)->GetMethodID(env, lc, "get", "(I)Ljava/lang/Object;"), 0);
				jclass rc = (*env)->GetObjectClass(env, r);
				const char *f[4] = {"left", "top", "right", "bottom"};
				for (int i = 0; i < 4; i++) cut[i] = (*env)->GetIntField(env, r, (*env)->GetFieldID(env, rc, f[i], "I"));
			}
		}
	}
	if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionClear(env); }
	if (attached) (*a->vm)->DetachCurrentThread(a->vm);
}

// followWindow lets the drawing buffers take the window size again (raylib
// fixes them to the size at start), so the picture follows a turned phone.
static void followWindow() {
	struct android_app *app = GetAndroidApp();
	if (app == NULL || app->window == NULL) return;
	ANativeWindow_setBuffersGeometry(app->window, 0, 0, 0);
}
*/
import "C"

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"

	"gehoer/game"
	"gehoer/settings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets external/smufl/metadata
var files embed.FS

func init() {
	rl.SetCallbackFunc(main)
}

// prepare writes the game files to the app's own storage and works from
// there, since the game reads them as plain files. The window fills the screen.
func prepare() (width, height int32) {
	home := rl.HomeDir()
	os.Setenv("XDG_CONFIG_HOME", home)
	fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		data, _ := files.ReadFile(path)
		target := filepath.Join(home, path)
		os.MkdirAll(filepath.Dir(target), 0o755)
		os.WriteFile(target, data, 0o644)
		return nil
	})
	for _, f := range []string{"/system/fonts/RobotoStatic-Regular.ttf", "/system/fonts/Roboto-Regular.ttf"} {
		if data, err := os.ReadFile(f); err == nil {
			os.WriteFile(filepath.Join(home, "text.ttf"), data, 0o644)
			break
		}
	}
	os.Chdir(home)
	settings.TextFontPath = "text.ttf"
	game.WindowSize = windowSize
	game.ScreenCorner = func() float32 { readInsets(); return float32(corner) }
	game.Cutout = func() [4]float32 {
		readInsets()
		return [4]float32{float32(cut[0]), float32(cut[1]), float32(cut[2]), float32(cut[3])}
	}
	return 0, 0
}

var lastW, lastH C.int

// windowSize is the window size; when it changes (the phone turned) the
// drawing buffers are let go to the new size.
func windowSize() (float32, float32) {
	var w, h C.int
	C.windowSize(&w, &h)
	if w == 0 || h == 0 {
		w, h = lastW, lastH
	}
	if (w != lastW || h != lastH) && lastW != 0 {
		C.followWindow()
	}
	lastW, lastH = w, h
	return float32(w), float32(h)
}

var corner, gesture C.int
var cut [4]C.int       // the camera hole: left, top, right, bottom, in pixels
var insetsFor [2]C.int // the window size the insets were read for

// readInsets reads the corners and the gesture area again when the window
// has changed size; they are not known until the window is shown.
func readInsets() {
	if insetsFor == [2]C.int{lastW, lastH} && corner > 0 {
		return
	}
	C.insets(&corner, &gesture, &cut[0])
	insetsFor = [2]C.int{lastW, lastH}
	rl.TraceLog(rl.LogInfo, "GEHOER: window %dx%d, corner %d, gesture strip %d, camera %d,%d-%d,%d", int(lastW), int(lastH), int(corner), int(gesture), int(cut[0]), int(cut[1]), int(cut[2]), int(cut[3]))
}
