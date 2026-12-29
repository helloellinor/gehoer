//go:build android

package main

/*
#include <android/native_window.h>
#include <android_native_app_glue.h>
#include <sys/system_properties.h>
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
#include <stdlib.h>
#include <string.h>

// insets reads from the phone, in pixels: the radius of the screen's rounded
// corners, how far up from the bottom edge a swipe goes home (the mandatory
// system gesture area), and where the camera hole is (left, top, right,
// bottom). It returns 0 while the window has nothing to tell yet; what the
// phone does not have, or is too old to tell, is 0 too.
static int insets(int *corner, int *gesture, int *cut) {
	*corner = 0; *gesture = 0; cut[0] = cut[1] = cut[2] = cut[3] = 0;
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return 0;
	ANativeActivity *a = app->activity;
	JNIEnv *env;
	int attached = 0;
	if ((*a->vm)->GetEnv(a->vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		if ((*a->vm)->AttachCurrentThread(a->vm, &env, NULL) != JNI_OK)
			return 0;
		attached = 1;
	}
	// what is fetched below is let go again by PopLocalFrame: a thread
	// that stays joined to Java (java, below) would else keep it all
	if ((*env)->PushLocalFrame(env, 32) != 0) {
		(*env)->ExceptionClear(env);
		if (attached) (*a->vm)->DetachCurrentThread(a->vm);
		return 0;
	}
	jobject win = (*env)->CallObjectMethod(env, a->clazz,
		(*env)->GetMethodID(env,
			(*env)->GetObjectClass(env, a->clazz),
			"getWindow", "()Landroid/view/Window;"));
	jobject decor = win ? (*env)->CallObjectMethod(env, win,
		(*env)->GetMethodID(env,
			(*env)->GetObjectClass(env, win),
			"getDecorView", "()Landroid/view/View;")) : NULL;
	jobject ins = decor ? (*env)->CallObjectMethod(env, decor,
		(*env)->GetMethodID(env,
			(*env)->GetObjectClass(env, decor),
			"getRootWindowInsets",
			"()Landroid/view/WindowInsets;")) : NULL;
	if (ins) {
		jclass ic = (*env)->GetObjectClass(env, ins);
		// from Android 12: Android 11, the oldest we take, has no such
		// method, and to call one that is not there ends the app
		jobject rc = NULL;
		jmethodID gc = (*env)->GetMethodID(env, ic,
			"getRoundedCorner", "(I)Landroid/view/RoundedCorner;");
		if ((*env)->ExceptionCheck(env)) {
			(*env)->ExceptionClear(env);
			gc = NULL;
		}
		const int bottomLeft = 3; // as RoundedCorner has it
		if (gc) rc = (*env)->CallObjectMethod(env, ins, gc,
			bottomLeft);
		if (rc) *corner = (*env)->CallIntMethod(env, rc,
			(*env)->GetMethodID(env,
				(*env)->GetObjectClass(env, rc),
				"getRadius", "()I"));
		jclass tc = (*env)->FindClass(env,
			"android/view/WindowInsets$Type");
		jint type = tc ? (*env)->CallStaticIntMethod(env, tc,
			(*env)->GetStaticMethodID(env, tc,
				"mandatorySystemGestures", "()I")) : 0;
		jobject in = type ? (*env)->CallObjectMethod(env, ins,
			(*env)->GetMethodID(env, ic,
				"getInsets", "(I)Landroid/graphics/Insets;"),
			type) : NULL;
		if (in) *gesture = (*env)->GetIntField(env, in,
			(*env)->GetFieldID(env,
				(*env)->GetObjectClass(env, in),
				"bottom", "I"));
		// the camera hole: the bounds of the cutout's own shape. The bounding
		// rectangles are not to be trusted: a Nothing phone gives the left
		// half of its round hole (454-540 for a hole round 540).
		jobject dc = (*env)->CallObjectMethod(env, ins,
			(*env)->GetMethodID(env, ic, "getDisplayCutout",
				"()Landroid/view/DisplayCutout;"));
		jobject path = NULL;
		if (dc) {
			jmethodID gp = (*env)->GetMethodID(env,
				(*env)->GetObjectClass(env, dc),
				"getCutoutPath", "()Landroid/graphics/Path;");
			if ((*env)->ExceptionCheck(env)) {
				(*env)->ExceptionClear(env);
				gp = NULL;
			}
			if (gp) path = (*env)->CallObjectMethod(env, dc, gp);
		}
		if (path) {
			jclass rfc = (*env)->FindClass(env,
				"android/graphics/RectF");
			jobject rf = (*env)->NewObject(env, rfc,
				(*env)->GetMethodID(env, rfc, "<init>", "()V"));
			(*env)->CallVoidMethod(env, path,
				(*env)->GetMethodID(env,
					(*env)->GetObjectClass(env, path),
					"computeBounds",
					"(Landroid/graphics/RectF;Z)V"),
				rf, JNI_TRUE);
			const char *f[4] = {"left", "top", "right", "bottom"};
			for (int i = 0; i < 4; i++)
				cut[i] = (int)((*env)->GetFloatField(env, rf,
					(*env)->GetFieldID(env, rfc, f[i],
						"F")) + 0.5f);
		}
		jobject list = (dc && !path) ? (*env)->CallObjectMethod(env, dc,
			(*env)->GetMethodID(env,
				(*env)->GetObjectClass(env, dc),
				"getBoundingRects",
				"()Ljava/util/List;")) : NULL;
		if (list) {
			jclass lc = (*env)->GetObjectClass(env, list);
			jint n = (*env)->CallIntMethod(env, list,
				(*env)->GetMethodID(env, lc, "size", "()I"));
			if (n > 0) {
				jobject r = (*env)->CallObjectMethod(env, list,
					(*env)->GetMethodID(env, lc, "get",
						"(I)Ljava/lang/Object;"), 0);
				jclass rc = (*env)->GetObjectClass(env, r);
				const char *f[4] = {
					"left", "top", "right", "bottom"};
				for (int i = 0; i < 4; i++)
					cut[i] = (*env)->GetIntField(env, r,
						(*env)->GetFieldID(env, rc,
							f[i], "I"));
			}
		}
	}
	if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionClear(env); }
	int read = ins != NULL;
	(*env)->PopLocalFrame(env, NULL);
	if (attached) (*a->vm)->DetachCurrentThread(a->vm);
	return read;
}

// The calls into GehoerActivity all go the same way: java gives the way
// in, method finds the method once, failed forgets what a call threw.

// java gives the game thread's way into Java, and the activity. The thread
// is joined to Java the first time and stays joined: the game asks every
// frame.
static JNIEnv *java(jobject *activity) {
	struct android_app *app = GetAndroidApp();
	if (app == NULL) return NULL;
	JavaVM *vm = app->activity->vm;
	JNIEnv *env;
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		// not joined yet
		if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) {
			return NULL;
		}
	}
	*activity = app->activity->clazz;
	return env;
}

// failed tells whether the last call threw, and forgets what it threw.
static int failed(JNIEnv *env) {
	if (!(*env)->ExceptionCheck(env)) return 0;
	(*env)->ExceptionClear(env);
	return 1;
}

// method finds one of the activity's methods; *slot keeps it, so it is
// looked up once.
static jmethodID method(JNIEnv *env, jobject activity, jmethodID *slot,
	const char *name, const char *sig) {
	if (*slot == NULL) {
		jclass c = (*env)->GetObjectClass(env, activity);
		*slot = (*env)->GetMethodID(env, c, name, sig);
		failed(env);
		(*env)->DeleteLocalRef(env, c);
	}
	return *slot;
}

// callInt asks the activity's method name, which takes nothing, for a
// number; 0 when it cannot be asked.
static int callInt(jmethodID *slot, const char *name) {
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, slot, name, "()I")) return 0;
	jint n = (*env)->CallIntMethod(env, act, *slot);
	return failed(env) ? 0 : n;
}

// callBool is the same for a yes or no.
static int callBool(jmethodID *slot, const char *name) {
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, slot, name, "()Z")) return 0;
	jboolean b = (*env)->CallBooleanMethod(env, act, *slot);
	return failed(env) ? 0 : b;
}

// isDark tells whether the phone is set to its dark theme now
// (GehoerActivity.isDark). app->config does not know: when the setting
// changes, the glue reads it again from the asset manager the activity
// began with, and Android has made a new one, so the old theme stays.
static int isDark(void) {
	static jmethodID m;
	return callBool(&m, "isDark");
}

// languages are the phone's, «fr-CA,en-US» (GehoerActivity.languages), for
// the caller to free; NULL when it cannot be asked.
static char *languages(void) {
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "languages",
		"()Ljava/lang/String;")) return NULL;
	jstring s = (*env)->CallObjectMethod(env, act, m);
	if (failed(env) || s == NULL) return NULL;
	const char *chars = (*env)->GetStringUTFChars(env, s, NULL);
	char *all = chars ? strdup(chars) : NULL;
	if (chars) (*env)->ReleaseStringUTFChars(env, s, chars);
	(*env)->DeleteLocalRef(env, s);
	return all;
}

// haptic asks the activity for a short buzz of the given kind.
static void haptic(int kind) {
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "haptic", "(I)V")) return;
	(*env)->CallVoidMethod(env, act, m, (jint)kind);
	failed(env);
}

// remind asks the activity to set the reminder for gjentaking at a time in
// ms since 1970, or to take it away when the time is 0.
static void remind(long long at, const char *title, const char *text) {
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "remind",
		"(JLjava/lang/String;Ljava/lang/String;)V")) return;
	jstring t = (*env)->NewStringUTF(env, title);
	jstring x = (*env)->NewStringUTF(env, text);
	(*env)->CallVoidMethod(env, act, m, (jlong)at, t, x);
	failed(env);
	(*env)->DeleteLocalRef(env, t);
	(*env)->DeleteLocalRef(env, x);
}

// takeBacks is how many backs came since it was last asked
// (GehoerActivity.wantBack and takeBacks).
static int takeBacks(void) {
	static jmethodID m;
	return callInt(&m, "takeBacks");
}

// backWanted is whether the game has a screen to go back from, as
// wantBack was last told.
static int backWanted = 0;

// wantBack tells the activity whether the game has a screen to go back from.
static void wantBack(int want) {
	backWanted = want;
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "wantBack", "(Z)V")) return;
	(*env)->CallVoidMethod(env, act, m, (jboolean)want);
	failed(env);
}

// hasNewer tells whether the site has a newer version of the app
// (GehoerActivity.askForNewer).
static int hasNewer(void) {
	static jmethodID m;
	return callBool(&m, "hasNewer");
}

// fetchNewer opens the newer version in the browser.
static void fetchNewer(void) {
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "fetchNewer", "()V")) return;
	(*env)->CallVoidMethod(env, act, m);
	failed(env);
}

// takeReview tells whether the reminder's notification asked for
// gjentaking since it was last asked.
static int takeReview(void) {
	static jmethodID m;
	return callBool(&m, "takeReview");
}

// what is wrong with the picture, "" when nothing is, and the format of
// the window's buffers: in raylib's copy for Android
// (cmd/patchraylib/native/display.h)
extern const char *gehoer_display_fault(void);
extern int gehoer_buffer_format(void);

// tellAndClose has the activity tell the player why there is no game to see
// (GehoerActivity.tellAndClose), and waits till the app is gone. Android's
// events must be seen to meanwhile, or the phone says that the app hangs;
// but nobody does anything with them, for raylib's part is over.
static void tellAndClose(const char *text, const char *button) {
	struct android_app *app = GetAndroidApp();
	app->onAppCmd = NULL;
	app->onInputEvent = NULL;
	static jmethodID m;
	jobject act;
	JNIEnv *env = java(&act);
	if (env == NULL || !method(env, act, &m, "tellAndClose",
		"(Ljava/lang/String;Ljava/lang/String;)V")) return;
	jstring t = (*env)->NewStringUTF(env, text);
	jstring b = (*env)->NewStringUTF(env, button);
	(*env)->CallVoidMethod(env, act, m, t, b);
	if (failed(env)) return; // the app closes without a word
	while (!app->destroyRequested) {
		int events;
		struct android_poll_source *source = NULL;
		int got = ALooper_pollOnce(-1, NULL, &events,
			(void **)&source);
		if (got >= 0 && source) source->process(app, source);
	}
}

// followWindow lets the drawing buffers take the window size again (raylib
// fixes them to the size at start), so the picture follows a turned phone.
static void followWindow() {
	struct android_app *app = GetAndroidApp();
	if (app == NULL || app->window == NULL) return;
	ANativeWindow_setBuffersGeometry(app->window, 0, 0,
		gehoer_buffer_format());
}
// Every finger that comes down is kept here until the game reads it.
// raylib only looks at whether a finger is down once a frame, so a quick
// tap between two frames, or a second finger, would be lost.
#define MAX_TAPS 32
static float tapX[MAX_TAPS], tapY[MAX_TAPS];
static int64_t tapAt[MAX_TAPS]; // when, in ns on CLOCK_MONOTONIC
static int tapN = 0;
static int32_t (*raylibInput)(struct android_app *, AInputEvent *) = NULL;

// isBack tells whether e is the back key, going down or coming up.
static int isBack(AInputEvent *e) {
	return AInputEvent_getType(e) == AINPUT_EVENT_TYPE_KEY &&
		AKeyEvent_getKeyCode(e) == AKEYCODE_BACK;
}

// callbackBack tells whether e is a back that Android gives to the
// activity's callback besides (GehoerActivity.wantBack), as it does with
// the key since Android 13. The callback counts it when the key comes up.
// Taken here too, as the key went down, one press was two backs: the game
// went home and let the callback go, and then the key came up, with none
// to take it, and left the app.
static int callbackBack(struct android_app *app, AInputEvent *e) {
	return app->activity->sdkVersion >= 33 && isBack(e);
}

// leavingBack tells whether e is a back on the home screen, before Android
// 13. There every back is a key, the gesture's too, and there is no
// callback. raylib says of every key that it is seen to, and then Android
// does nothing: a back on home did not leave the app. One that is not
// seen to goes on to the activity, which leaves.
//
// The key going down settles it, and the key coming up follows: by then a
// back from a page has brought the game home, and must not leave as well.
static int leavingBack(struct android_app *app, AInputEvent *e) {
	static int leaving = 0;
	if (app->activity->sdkVersion >= 33 || !isBack(e)) return 0;
	if (AKeyEvent_getAction(e) == AKEY_EVENT_ACTION_DOWN &&
		AKeyEvent_getRepeatCount(e) == 0) leaving = !backWanted;
	return leaving;
}

#ifdef GEHOER_AUDIO_DEBUG
// for the audio debug build, which times the sound from them
// (audiodebug_android.go): when a finger last came down, and when the
// player last came back, in ns on CLOCK_MONOTONIC
long long gehoerTapAt = 0, gehoerResumedAt = 0;
#endif

static int32_t onInput(struct android_app *app, AInputEvent *e) {
	if (callbackBack(app, e)) return 1; // seen to
	if (leavingBack(app, e)) return 0;  // Android's own
	if (AInputEvent_getType(e) == AINPUT_EVENT_TYPE_MOTION) {
		int32_t a = AMotionEvent_getAction(e);
		int32_t kind = a & AMOTION_EVENT_ACTION_MASK;
		if ((kind == AMOTION_EVENT_ACTION_DOWN ||
			kind == AMOTION_EVENT_ACTION_POINTER_DOWN) &&
			tapN < MAX_TAPS) {
			size_t i =
				(a & AMOTION_EVENT_ACTION_POINTER_INDEX_MASK) >>
				AMOTION_EVENT_ACTION_POINTER_INDEX_SHIFT;
			tapX[tapN] = AMotionEvent_getX(e, i);
			tapY[tapN] = AMotionEvent_getY(e, i);
			tapAt[tapN] = AMotionEvent_getEventTime(e);
			tapN++;
#ifdef GEHOER_AUDIO_DEBUG
			gehoerTapAt = AMotionEvent_getEventTime(e);
#endif
		}
	}
	return raylibInput ? raylibInput(app, e) : 0;
}

static void catchTaps() {
	struct android_app *app = GetAndroidApp();
	if (app == NULL || app->onInputEvent == onInput) return;
	raylibInput = app->onInputEvent;
	app->onInputEvent = onInput;
}

#include <time.h>
#include <unistd.h>
extern void SetMasterVolume(float volume); // raylib's
// in raylib's copy for Android (cmd/patchraylib/native/resume.h)
extern void gehoer_audio_paused(void);
extern void gehoer_audio_resumed(void);

extern void gehoerLeaving(void); // leave_android.go

static void (*raylibCommand)(struct android_app *, int32_t) = NULL;

// onCommand takes the sound away while the game is not in front. raylib
// mixes the sound on a thread of its own, and never stops it. The game's
// own loop stands still meanwhile, so nothing there could stop a tone, and
// one that was struck rang out over whatever the player had gone to.
//
// It goes down over a tenth of a second, one of the sound's periods (20
// ms) at a time, as cut off at once it would click. A tone runs on without
// being heard, and is over when the player comes back, or nearly.
//
// The shade with the notifications only takes the focus, and the game is
// still seen behind it: there the tone rings out.
//
// Back in the game, the sound is made sure to run: Android may have taken
// its output away while the app was frozen.
static void onCommand(struct android_app *app, int32_t cmd) {
	if (cmd == APP_CMD_PAUSE) {
		gehoerLeaving(); // first: the sound takes a tenth of a second
		gehoer_audio_paused();
		for (int i = 4; i >= 0; i--) {
			SetMasterVolume(i / 5.0f);
			usleep(20 * 1000);
		}
	}
	if (cmd == APP_CMD_RESUME) {
		SetMasterVolume(1);
		gehoer_audio_resumed();
	}
#ifdef GEHOER_AUDIO_DEBUG
	static int away = 0; // the first resume is the app starting
	if (cmd == APP_CMD_PAUSE) away = 1;
	if (cmd == APP_CMD_RESUME && away) {
		struct timespec t;
		clock_gettime(CLOCK_MONOTONIC, &t);
		gehoerResumedAt = t.tv_sec*1000000000LL + t.tv_nsec;
	}
#endif
	if (raylibCommand) raylibCommand(app, cmd);
}

// catchCommands puts onCommand before raylib's own, which raylib sets as
// the window is opened.
static void catchCommands() {
	struct android_app *app = GetAndroidApp();
	if (app == NULL || app->onAppCmd == onCommand) return;
	raylibCommand = app->onAppCmd;
	app->onAppCmd = onCommand;
}

// takeTaps copies the taps since last time into x, y, with how long ago each
// was, in seconds, and forgets them.
static int takeTaps(float *x, float *y, double *ago) {
	int n = tapN;
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	long long now = t.tv_sec*1000000000LL + t.tv_nsec;
	for (int i = 0; i < n; i++) {
		x[i] = tapX[i];
		y[i] = tapY[i];
		ago[i] = (now - tapAt[i])/1e9;
	}
	tapN = 0;
	return n;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"gehoer"
	"gehoer/internal/control"
	"gehoer/internal/game"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// the game's files, built into the program (files_android.go at the top)
var builtIn = gehoer.Files

func init() {
	rl.SetCallbackFunc(main)
}

// prepare makes the app's own storage ready and ties the game to the
// phone. The window fills the screen.
func prepare() (width, height int32, p game.Platform) {
	home := rl.HomeDir()
	os.Setenv("XDG_CONFIG_HOME", home)

	workFrom(home)
	keepCrashes(home)
	askPhone(&p)
	p.FormerLanguage = func(tags []string) *localization.Language {
		return formerOnPhone(home, tags)
	}
	p.RestoreWish = restoreWish
	keepResults(&p)
	return 0, 0, p
}

// pictureLost tells whether the picture went away while the game was open.
func pictureLost() bool { return *C.gehoer_display_fault() != 0 }

// noPicture tells the player that there is nothing to draw on, and closes
// the app.
func noPicture(p game.Platform, lost bool) {
	text, button := game.NoPicture(p, lost)
	tellAndClose(text, button, C.GoString(C.gehoer_display_fault()))
}

// languages are the phone's, in the person's own order.
func languages() []string {
	all := C.languages()
	if all == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(all))
	return strings.Split(C.GoString(all), ",")
}

// restoreWish is made with adb (cmd/try). Only adb may set such a setting,
// so no other app can put a player's older progress back.
func restoreWish() string {
	key := C.CString("debug.gehoer.restore")
	defer C.free(unsafe.Pointer(key))
	var value [C.PROP_VALUE_MAX]C.char
	C.__system_property_get(key, &value[0])
	return C.GoString(&value[0])
}

// workFrom has the game's files lie whole in home, and works from there,
// since the game reads them as plain files (gamefiles.go). What goes wrong
// is logged, and the game starts with what there is, unless it could not
// play with that: see noFiles.
func workFrom(home string) {
	began := time.Now()
	files, err := newGameFiles(builtIn, home)
	var written int64
	var names []string
	if err == nil {
		names = files.toWrite()
	}
	if len(names) > 0 {
		if written, err = files.write(names); err == nil {
			go func() {
				if err := files.whole(); err != nil {
					logFiles(err)
				}
			}()
		}
	}
	if err != nil {
		logFiles(err)
	}
	rl.TraceLog(rl.LogInfo, "%s", fmt.Sprintf("GEHOER: the game's files: "+
		"%d to write, %d bytes written, in %d ms", len(names), written,
		time.Since(began).Milliseconds()))
	switch {
	case errors.Is(err, syscall.ENOSPC):
		filesFault, filesMissing = err, files.missing()
	case len(names) > 0 && !files.readable():
		if filesFault = err; err == nil {
			filesFault = errors.New(musicFont[0])
		}
	}
	if err := os.Chdir(home); err != nil {
		logFiles(err)
	}
}

func logFiles(err error) {
	rl.TraceLog(rl.LogWarning, "%s",
		fmt.Errorf("GEHOER: the game's files: %w", err).Error())
}

// filesFault is why the game's files cannot be used, nil when they can;
// filesMissing is how many bytes there was no room for.
var (
	filesFault   error
	filesMissing int64
)

// noFiles tells whether the game cannot start for want of its files. The
// player is then told, and the app closed. On a full phone it is closed
// even if the game could do without what is missing: what is played could
// not be saved either.
func noFiles(p game.Platform) bool {
	if filesFault == nil {
		return false
	}
	text, button := game.NoFiles(p)
	if errors.Is(filesFault, syscall.ENOSPC) {
		// and some room for what the player does
		const spare = 5
		text, button = game.NoRoom(p, int(filesMissing/1e6)+1+spare)
	}
	tellAndClose(text, button, filesFault.Error())
	return true
}

// tellAndClose shows text, and closes the app when it is read. What went
// wrong is written under it, so that a picture of the screen tells it to
// whoever is asked for help.
func tellAndClose(text, button, fault string) {
	t, b := C.CString(text+"\n\n("+fault+")"), C.CString(button)
	defer C.free(unsafe.Pointer(t))
	defer C.free(unsafe.Pointer(b))
	C.tellAndClose(t, b)
}

// keepCrashes has a crash write its reason to crash.txt in home, and logs
// the reason of the last one.
func keepCrashes(home string) {
	crash := filepath.Join(home, "crash.txt")
	if data, err := os.ReadFile(crash); err == nil && len(data) > 0 {
		rl.TraceLog(rl.LogWarning, "GEHOER CRASH: %s", string(data))
		os.Rename(crash, filepath.Join(home, "crash-last.txt"))
	}
	if f, err := os.Create(crash); err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
	}
}

// askPhone sets the hooks that ask the phone, or tell it something.
func askPhone(p *game.Platform) {
	p.Intro = true // the loading picture, as on the web page
	p.WindowSize = windowSize
	p.DarkMode = func() bool { return C.isDark() != 0 }
	p.Languages = languages
	p.UTCOffset = utcOffset
	// windowSize is in the phone's pixels
	p.DrawScale = func() float32 { return 1 }
	p.Haptic = func(kind int) { C.haptic(C.int(kind)) }
	p.Back = func() bool { return C.takeBacks() > 0 }
	p.NewerVersion = func() bool { return C.hasNewer() != 0 }
	p.FetchNewer = func() { C.fetchNewer() }
	p.ReviewAsked = func() bool { return C.takeReview() != 0 }
	p.OnLeave = func(call func()) { leaving = call }
	giveAccounts(p)
	p.WantBack = func(want bool) {
		w := 0
		if want {
			w = 1
		}
		C.wantBack(C.int(w))
	}
	p.Remind = func(at time.Time, title, text string) {
		var ms int64
		if !at.IsZero() {
			ms = at.UnixMilli()
		}
		t, x := C.CString(title), C.CString(text)
		C.remind(C.longlong(ms), t, x)
		C.free(unsafe.Pointer(t))
		C.free(unsafe.Pointer(x))
	}
	p.Taps = func() []control.Tap {
		C.catchTaps()
		var x, y [C.MAX_TAPS]C.float
		var ago [C.MAX_TAPS]C.double
		n := int(C.takeTaps(&x[0], &y[0], &ago[0]))
		now := look.Seconds()
		out := make([]control.Tap, n)
		for i := range out {
			out[i] = control.Tap{
				At:   rl.NewVector2(float32(x[i]), float32(y[i])),
				When: now - float64(ago[i]),
			}
		}
		return out
	}
	p.ScreenCorner = func() float32 { readInsets(); return float32(corner) }
	p.Cutout = func() [4]float32 {
		readInsets()
		return [4]float32{float32(cut[0]), float32(cut[1]),
			float32(cut[2]), float32(cut[3])}
	}
}

var lastW, lastH C.int

// windowSize is the window size; the drawing buffers follow it.
func windowSize() (float32, float32) {
	var w, h C.int
	C.windowSize(&w, &h)
	if w == 0 || h == 0 {
		w, h = lastW, lastH
	}
	// raylib fixes the buffers to the old size when the window comes back
	// (after the screen was locked), so they are let go every frame
	C.followWindow()
	C.catchCommands() // here, for the loading picture has sound as well
	lastW, lastH = w, h
	return float32(w), float32(h)
}

var corner, gesture C.int
var cut [4]C.int       // the camera hole: left, top, right, bottom, in pixels
var insetsFor [2]C.int // the window size the insets were read for
var insetsAt time.Time // when they were read
var insetsRead bool    // the window had them then; else asked every frame

// readInsets reads the corners, the gesture area and the camera hole again
// when the window has changed size, and every second besides: turned upside
// down the window keeps its size, but the hole moves to the other end, and
// read in the middle of a turn it can be where the screen last stood.
//
// Seen 2026-12-08: the hole read at the bottom (camera 519,2302-562,2345) in
// a 1080x2392 window, kept because the size did not change; the header grew
// down to it, the stars' chip filled the screen's height and the home cards
// fell off the bottom.
//
// Cost (not measured): C.insets makes some twenty JNI calls on the drawing
// thread, so once a second is a small stall now and then. If it shows (a
// dropped frame each second), read only when the turn changes instead: let
// GehoerActivity.onConfigurationChanged, or Display.getRotation, raise a
// flag that this checks, and drop the timer.
func readInsets() {
	if insetsRead && insetsFor == [2]C.int{lastW, lastH} &&
		time.Since(insetsAt) < time.Second {
		return
	}
	was := [6]C.int{insetsFor[0], insetsFor[1], corner, gesture, cut[0], cut[1]}
	insetsRead = C.insets(&corner, &gesture, &cut[0]) != 0
	insetsFor, insetsAt = [2]C.int{lastW, lastH}, time.Now()
	if was != [6]C.int{lastW, lastH, corner, gesture, cut[0], cut[1]} {
		rl.TraceLog(rl.LogInfo, "GEHOER: window %dx%d, corner %d, "+
			"gesture strip %d, camera %d,%d-%d,%d",
			int(lastW), int(lastH), int(corner), int(gesture),
			int(cut[0]), int(cut[1]), int(cut[2]), int(cut[3]))
	}
}
