// gehoer: the picture. In rcore_android.c, after platform.
//
// To draw, OpenGL ES must be given a surface on the window and a context,
// both of one config: how many bits a colour has, how many samples smooth
// the edges. A phone offers some configs of its own choosing. raylib asked
// once, for four samples, and did not read the answer: where there was no
// such config the game went on with nothing to draw on, and stood black.
//
// Here it is asked first as raylib asks, so a phone that could draw gets
// just what it had. Else less is asked for, a step at a time, until one
// works. If none does, or the picture is lost later, gehoer_fault says
// why, and the game tells the player and closes (cmd/gehoer).

#ifdef __ANDROID__
#include <GLES2/gl2.h>
#endif

typedef struct {
	EGLint samples, color, green, depth;
} gehoer_wish;

// The steps after raylib's own. The game draws the piano, the one thing
// with depth, in a picture of its own, so the screen can do without. The
// last takes any config that OpenGL ES 2 can draw on a window with.
static const gehoer_wish gehoer_wishes[] = {
	{2, 8, 8, 16}, {0, 8, 8, 16}, {0, 8, 8, 0}, {0, 5, 6, 0}, {0, 0, 0, 0},
};
#define GEHOER_STEPS (1 + (int)(sizeof gehoer_wishes/sizeof *gehoer_wishes))
#define GEHOER_ANY 64 // configs tried at the last step

// gehoer_fault is what went wrong when there is no picture: the call, and
// EGL's number for the error. Empty while all is well.
static char gehoer_fault[80];

const char *gehoer_display_fault(void) { return gehoer_fault; }

static void gehoer_failed(const char *call) {
	snprintf(gehoer_fault, sizeof gehoer_fault, "%s 0x%x", call,
		(unsigned)eglGetError());
	TRACELOG(LOG_WARNING, "GEHOER: picture: %s", gehoer_fault);
}

static EGLint gehoer_get(EGLint what) {
	EGLint v = 0;
	eglGetConfigAttrib(platform.device, platform.config, what, &v);
	return v;
}

static void gehoer_let_go(void) {
	eglMakeCurrent(platform.device, EGL_NO_SURFACE, EGL_NO_SURFACE,
		EGL_NO_CONTEXT);
	if (platform.surface != EGL_NO_SURFACE)
		eglDestroySurface(platform.device, platform.surface);
	if (platform.context != EGL_NO_CONTEXT)
		eglDestroyContext(platform.device, platform.context);
	platform.surface = EGL_NO_SURFACE;
	platform.context = EGL_NO_CONTEXT;
}

// gehoer_try takes platform.config in use, in raylib's order.
static bool gehoer_try(const EGLint *context) {
	platform.context = eglCreateContext(platform.device, platform.config,
		EGL_NO_CONTEXT, context);
	if (platform.context == EGL_NO_CONTEXT) {
		gehoer_failed("eglCreateContext");
		return false;
	}
	ANativeWindow_setBuffersGeometry(platform.app->window,
		CORE.Window.render.width, CORE.Window.render.height,
		gehoer_get(EGL_NATIVE_VISUAL_ID));
	platform.surface = eglCreateWindowSurface(platform.device,
		platform.config, platform.app->window, NULL);
	if (platform.surface == EGL_NO_SURFACE)
		gehoer_failed("eglCreateWindowSurface");
	else if (eglMakeCurrent(platform.device, platform.surface,
		platform.surface, platform.context)) return true;
	else gehoer_failed("eglMakeCurrent");
	gehoer_let_go();
	return false;
}

// gehoer_choose asks for the configs of a step; first is raylib's wish.
static EGLint gehoer_choose(int step, const EGLint *first, EGLConfig *found) {
	EGLint n = 0;
	const EGLint *wish = first;
	EGLint less[] = {EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT,
		EGL_RED_SIZE, 0, EGL_GREEN_SIZE, 0, EGL_BLUE_SIZE, 0,
		EGL_DEPTH_SIZE, 0, EGL_SAMPLE_BUFFERS, 0, EGL_SAMPLES, 0,
		EGL_NONE};
	if (step > 0) {
		gehoer_wish w = gehoer_wishes[step - 1];
		less[3] = less[7] = w.color;
		less[5] = w.green;
		less[9] = w.depth;
		less[11] = w.samples > 0;
		less[13] = w.samples;
		wish = less;
	}
	EGLint most = step == GEHOER_STEPS - 1 ? GEHOER_ANY : 1;
	if (!eglChooseConfig(platform.device, wish, found, most, &n)) {
		gehoer_failed("eglChooseConfig");
		return 0;
	}
	if (n == 0) snprintf(gehoer_fault, sizeof gehoer_fault,
		"eglChooseConfig: 0");
	return n;
}

// gehoer_open finds a config that works and leaves it in use, and logs
// which, for whoever is to find out why a phone looks as it does.
static bool gehoer_open(const EGLint *first, const EGLint *context) {
	EGLConfig found[GEHOER_ANY];
	for (int step = 0; step < GEHOER_STEPS; step++) {
		EGLint n = gehoer_choose(step, first, found);
		if (n == 0) TRACELOG(LOG_INFO, "GEHOER: picture: step %d of "
			"%d: no such config", step + 1, GEHOER_STEPS);
		for (EGLint i = 0; i < n; i++) {
			platform.config = found[i];
			if (!gehoer_try(context)) continue;
			gehoer_fault[0] = 0;
			EGLint samples = gehoer_get(EGL_SAMPLES);
			// raylib draws shapes a little otherwise with it
			if (samples < 2)
				CORE.Window.flags &= ~FLAG_MSAA_4X_HINT;
			TRACELOG(LOG_INFO, "GEHOER: picture: step %d of %d: "
				"config %d, colour %d%d%d%d, depth %d, "
				"samples %d", step + 1, GEHOER_STEPS,
				gehoer_get(EGL_CONFIG_ID),
				gehoer_get(EGL_RED_SIZE),
				gehoer_get(EGL_GREEN_SIZE),
				gehoer_get(EGL_BLUE_SIZE),
				gehoer_get(EGL_ALPHA_SIZE),
				gehoer_get(EGL_DEPTH_SIZE), samples);
#ifdef __ANDROID__
			GLint texture = 0;
			glGetIntegerv(GL_MAX_TEXTURE_SIZE, &texture);
			TRACELOG(LOG_INFO, "GEHOER: picture: %s, %s, textures "
				"to %d", glGetString(GL_RENDERER),
				glGetString(GL_VERSION), texture);
#endif
			return true;
		}
	}
	return false;
}

// gehoer_buffer_format is the format the window's buffers are to keep as
// they follow the window's size: 0, the window's own, but for a coarse
// config, whose colours that would not fit.
int gehoer_buffer_format(void) {
	if (gehoer_get(EGL_RED_SIZE) >= 8) return 0;
	return gehoer_get(EGL_NATIVE_VISUAL_ID);
}

// gehoer_no_display ends the try to start without a picture.
static void gehoer_no_display(void) {
	if (!gehoer_fault[0]) gehoer_failed("eglInitialize");
	if (platform.device != EGL_NO_DISPLAY) eglTerminate(platform.device);
	platform.device = EGL_NO_DISPLAY;
}

// gehoer_reopen gives the player who comes back a new surface, for
// Android took the old one. Without it the game ends, by its own loop.
static void gehoer_reopen(void) {
	platform.surface = eglCreateWindowSurface(platform.device,
		platform.config, platform.app->window, NULL);
	if (platform.surface == EGL_NO_SURFACE)
		gehoer_failed("eglCreateWindowSurface");
	else if (!eglMakeCurrent(platform.device, platform.surface,
		platform.surface, platform.context))
		gehoer_failed("eglMakeCurrent");
	if (gehoer_fault[0]) CORE.Window.shouldClose = true;
}

// gehoer_swap shows the frame. The graphics driver may start again, and
// all that was drawn with is then gone, for good. Other faults pass: the
// window may be on its way out.
static void gehoer_swap(void) {
	if (eglSwapBuffers(platform.device, platform.surface)) return;
	if (gehoer_fault[0] || eglGetError() != EGL_CONTEXT_LOST) return;
	snprintf(gehoer_fault, sizeof gehoer_fault, "eglSwapBuffers 0x%x",
		EGL_CONTEXT_LOST);
	TRACELOG(LOG_WARNING, "GEHOER: picture: %s", gehoer_fault);
	CORE.Window.shouldClose = true;
}
