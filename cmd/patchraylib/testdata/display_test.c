// Tries native/display.h without Android (display_test.go builds and runs
// it): EGL, raylib and the window are stood in for by the few lines here.

#include <stdbool.h>
#include <stdio.h>
#include <string.h>

typedef int EGLint;
typedef const void *EGLConfig, *EGLSurface, *EGLContext, *EGLDisplay;
#define EGL_NO_DISPLAY NULL
#define EGL_NO_SURFACE NULL
#define EGL_NO_CONTEXT NULL
enum { EGL_NONE = 0x3038, EGL_RED_SIZE = 0x3024, EGL_GREEN_SIZE = 0x3023,
	EGL_BLUE_SIZE = 0x3022, EGL_ALPHA_SIZE = 0x3021,
	EGL_DEPTH_SIZE = 0x3025, EGL_SAMPLES = 0x3031,
	EGL_SAMPLE_BUFFERS = 0x3032, EGL_RENDERABLE_TYPE = 0x3040,
	EGL_NATIVE_VISUAL_ID = 0x302E, EGL_CONFIG_ID = 0x3028,
	EGL_CONTEXT_LOST = 0x300E, EGL_BAD_ALLOC = 0x3003,
	EGL_OPENGL_ES2_BIT = 4, FLAG_MSAA_4X_HINT = 0x20 };
enum { LOG_INFO, LOG_WARNING };
#define TRACELOG(level, ...) ((void)(level), snprintf(logged, \
	sizeof logged, __VA_ARGS__))
static char logged[300];

static struct {
	EGLDisplay device;
	EGLSurface surface;
	EGLContext context;
	EGLConfig config;
	struct { void *window; } *app;
} platform;
static struct {
	struct {
		struct { int width, height; } render;
		unsigned flags;
		bool shouldClose;
	} Window;
} CORE;

// the phone: its configs, those that will not do, and what fails
typedef struct { int color, green, depth, samples; bool bad; } config;
static config phone[4];
static int configs, surfaces, contexts; // offered; not let go
static bool no_surface, no_swap;
static EGLint error, first[] = {EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT,
	EGL_RED_SIZE, 8, EGL_GREEN_SIZE, 8, EGL_BLUE_SIZE, 8,
	EGL_DEPTH_SIZE, 16, EGL_SAMPLE_BUFFERS, 1, EGL_SAMPLES, 4, EGL_NONE};

static EGLint eglGetError(void) { return error; }
static bool eglTerminate(EGLDisplay d) { return d != NULL; }

static bool eglGetConfigAttrib(EGLDisplay d, EGLConfig c, EGLint what,
	EGLint *v) {
	(void)d;
	const config *k = c;
	switch (what) {
	case EGL_RED_SIZE: case EGL_BLUE_SIZE: *v = k->color; break;
	case EGL_GREEN_SIZE: *v = k->green; break;
	case EGL_DEPTH_SIZE: *v = k->depth; break;
	case EGL_SAMPLES: *v = k->samples; break;
	case EGL_SAMPLE_BUFFERS: *v = k->samples > 0; break;
	case EGL_RENDERABLE_TYPE: *v = EGL_OPENGL_ES2_BIT; break;
	case EGL_NATIVE_VISUAL_ID: *v = k->color; break;
	default: *v = 0;
	}
	return true;
}

static bool eglChooseConfig(EGLDisplay d, const EGLint *wish, EGLConfig *c,
	EGLint most, EGLint *n) {
	*n = 0;
	for (int i = 0; i < configs && *n < most; i++) {
		bool fits = true;
		for (const EGLint *w = wish; *w != EGL_NONE; w += 2) {
			EGLint v;
			eglGetConfigAttrib(d, &phone[i], w[0], &v);
			if (v < w[1]) fits = false;
		}
		if (fits) c[(*n)++] = &phone[i];
	}
	return true;
}

static EGLContext eglCreateContext(EGLDisplay d, EGLConfig c, EGLContext s,
	const EGLint *wish) {
	(void)d, (void)s, (void)wish;
	contexts++;
	return c;
}

static EGLSurface eglCreateWindowSurface(EGLDisplay d, EGLConfig c, void *w,
	const EGLint *wish) {
	(void)d, (void)w, (void)wish;
	error = EGL_BAD_ALLOC;
	if (no_surface || ((const config *)c)->bad) return EGL_NO_SURFACE;
	surfaces++;
	return c;
}

static bool eglMakeCurrent(EGLDisplay d, EGLSurface s, EGLSurface r,
	EGLContext c) {
	return (void)d, (void)s, (void)r, (void)c, true;
}
static void eglDestroySurface(EGLDisplay d, EGLSurface s) {
	(void)d, (void)s, surfaces--;
}
static void eglDestroyContext(EGLDisplay d, EGLContext c) {
	(void)d, (void)c, contexts--;
}
static bool eglSwapBuffers(EGLDisplay d, EGLSurface s) {
	return (void)d, (void)s, !no_swap;
}
static void ANativeWindow_setBuffersGeometry(void *w, int x, int y, int f) {
	(void)w, (void)x, (void)y, (void)f;
}

#include "../native/display.h"

#define CHECK(ok) \
	if (!(ok)) return printf("line %d: " #ok " (%s; %s)\n", \
		__LINE__, logged, gehoer_fault), 1

// opens asks a phone with these configs, and tells which it gave, -1 for
// none.
static int opens(int n, const config *c) {
	static __typeof__(*platform.app) app;
	platform.app = &app;
	platform.device = &app;
	platform.surface = platform.context = platform.config = NULL;
	CORE.Window.flags = FLAG_MSAA_4X_HINT;
	CORE.Window.shouldClose = false;
	gehoer_fault[0] = 0;
	surfaces = contexts = 0;
	memcpy(phone, c, n*sizeof *c);
	configs = n;
	if (!gehoer_open(first, NULL)) return -1;
	return (int)((const config *)platform.config - phone);
}

int main(void) {
	const config best = {8, 8, 24, 4, false}, two = {8, 8, 24, 2, false},
		plain = {8, 8, 24, 0, false}, flat = {8, 8, 0, 0, false},
		coarse = {5, 6, 0, 0, false}, odd = {4, 4, 0, 0, false},
		bad = {8, 8, 24, 4, true}, bad_odd = {4, 4, 0, 0, true};

	// the first that fits raylib's wish, as before, and smooth
	CHECK(opens(3, (config[]){plain, best, best}) == 1);
	CHECK(gehoer_buffer_format() == 0);
	CHECK(CORE.Window.flags & FLAG_MSAA_4X_HINT);
	// less, a step at a time
	CHECK(opens(3, (config[]){coarse, plain, two}) == 2);
	CHECK(opens(3, (config[]){coarse, flat, plain}) == 2);
	CHECK(!(CORE.Window.flags & FLAG_MSAA_4X_HINT));
	CHECK(opens(3, (config[]){odd, coarse, flat}) == 2);
	CHECK(opens(2, (config[]){odd, coarse}) == 1);
	CHECK(gehoer_buffer_format() == coarse.color);
	CHECK(opens(1, (config[]){odd}) == 0);
	// one that is offered, but does not work, is let go
	CHECK(opens(2, (config[]){bad, plain}) == 1);
	CHECK(opens(3, (config[]){bad_odd, bad_odd, odd}) == 2);
	CHECK(surfaces == 1 && contexts == 1 && !gehoer_fault[0]);
	// none at all: the fault is told, and nothing is held
	CHECK(opens(0, NULL) == -1);
	CHECK(!strcmp(gehoer_display_fault(), "eglChooseConfig: 0"));
	CHECK(opens(1, (config[]){bad}) == -1);
	CHECK(!strcmp(gehoer_fault, "eglCreateWindowSurface 0x3003"));
	CHECK(surfaces == 0 && contexts == 0);
	gehoer_no_display();
	CHECK(platform.device == EGL_NO_DISPLAY);

	// back in the game, with a surface and without
	CHECK(opens(1, (config[]){best}) == 0);
	gehoer_reopen();
	CHECK(!gehoer_fault[0] && !CORE.Window.shouldClose);
	no_surface = true;
	gehoer_reopen();
	CHECK(gehoer_fault[0] && CORE.Window.shouldClose);
	no_surface = false;

	// a frame not shown is nothing; a context lost is the end
	CHECK(opens(1, (config[]){best}) == 0);
	no_swap = true;
	error = EGL_BAD_ALLOC;
	gehoer_swap();
	CHECK(!gehoer_fault[0] && !CORE.Window.shouldClose);
	error = EGL_CONTEXT_LOST;
	gehoer_swap();
	CHECK(gehoer_fault[0] && CORE.Window.shouldClose);
	return 0;
}
