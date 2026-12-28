// The browser build with TinyGo (Sak 206): Go and raylib in one
// WebAssembly program, built by Emscripten (build-wasm.sh). This is
// what Emscripten gives that TinyGo looks for, the start, and the saved
// state in localStorage (internal/files/saved_tinyweb.go).

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <dirent.h>
#include <emscripten.h>
#include <emscripten/heap.h>
#include <emscripten/stack.h>
#include "random.h"
#include "raylib.h"
// after raylib.h, which they look for
#include "../../internal/sound/fade.h"
#include "../../internal/sound/track.h"

// The Go heap, a piece of its own (web/wasm/heap.sed moves TinyGo's
// heap here): by TinyGo's own way it ran from the program's end to the
// end of memory, where malloc gives raylib its memory too. It ends on a
// page, as TinyGo reckons the heap's end in pages of 64 KiB.
// The piece is the most the heap can ever be; Go is told of a small
// heap first (GO_START) and given more of the piece when it asks, so it
// collects early and touches no more memory than the game needs. The
// rest of the piece is empty pages the browser has not yet fetched.
#define GO_HEAP (256 << 20)
// GO_START small: told of 128 MB at once Go took 256 MB and the
// first frame was slower (413 ms, not 322 ms): measured 2026-12-13.
#define GO_START (32 << 20)
__attribute__((aligned(65536))) char gehoer_go_heap_base[GO_HEAP];
static int go_pages; // the heap's end as Go knows it, in pages

// page is the page (64 KiB) that lies n bytes into the piece
static int page(uintptr_t n) {
	return (int)(((uintptr_t)gehoer_go_heap_base + n) / 65536);
}

// the heap's end, in pages: where memory.size would have said
int gehoer_go_heap_pages(int memory) {
	if (!go_pages) go_pages = page(GO_START);
	return go_pages;
}

// more heap (memory.grow): pages more, up to the piece's end; the size
// before is given back, or -1 when the piece is full
int gehoer_go_heap_grow(int memory, int pages) {
	int now = gehoer_go_heap_pages(memory);
	int end = page(GO_HEAP);
	if (now >= end) return -1;
	go_pages = now + pages < end ? now + pages : end;
	printf("memory: Go heap %d MB\n", (go_pages - page(0)) / 16);
#ifdef GEHOER_WHO
	// for measuring: who asked for the memory that made it grow
	static char who[3000];
	emscripten_get_callstack(EM_LOG_JS_STACK, who, sizeof who);
	printf("asked by: %s\n", who);
#endif
	return now;
}

// TinyGo built for WASI asks for these; Emscripten has its own
const char *__wasilibc_cwd = "/";
#undef errno
int errno; // WASI's error number, read by Go's os after a call
// WASI's way to close a folder; Go reads folders through C here
// (internal/files/cfs_tinyweb.go), so it is never called
int fdclosedir(void *d) { return 0; }
uint32_t arc4random(void) { return random_bits(); }

// Go, made ready as a library: never ended (-buildmode=c-shared)
void _initialize(void);
void gehoer_start(void); // cmd/gehoer/main_tinyweb.go: the window, the game
void gehoer_running(void);
void gehoer_frame(void); // loop_tinyweb.go: one frame
void gehoer_workers_start(void); // below: the kernels' threads
unsigned gehoer_gc(void); // loop_tinyweb.go: collections so far

extern char __global_base, __heap_base, __stack_low, __stack_high;

// GLFW reckons the pointer as the page's point × its window ÷ the
// canvas on the page. raylib sizes the canvas to the browser window
// but never tells GLFW, which kept 1200 × 800: GLFW's window is set
// to the canvas here, so pointer and finger land where they are.
EM_JS(void, glfw_follow, (int w, int h), {
	if (GLFW.active) {
		GLFW.active.width = w;
		GLFW.active.height = h;
	}
});

// for measuring (report.js): where raylib takes the pointer to be
EMSCRIPTEN_KEEPALIVE void gehoer_pointer_probe(void) {
	printf("pointer now: %d,%d\n", GetMouseX(), GetMouseY());
}

EM_JS(void, gehoer_ready, (void), {
	if (Module.gameReady) Module.gameReady();
});

// an event for the funnel (web/wasm/funnel.js; internal/funnel)
EM_JS(void, gehoer_funnel, (const char *event, int value), {
	if (globalThis.gehoerFunnel)
		globalThis.gehoerFunnel(UTF8ToString(event), value);
});

// frame draws one frame and keeps its time: every 120 frames the mean
// and the worst are written out, for measuring (report.js sends them)
static void frame(void) {
	static double sum, worst;
	static int n;
	double t0 = emscripten_get_now();
	// told only when the size changes: no call to the page per frame
	static int w, h;
	if (w != GetScreenWidth() || h != GetScreenHeight()) {
		w = GetScreenWidth();
		h = GetScreenHeight();
		glfw_follow(w, h);
	}
	gehoer_frame();
	// the first frame is drawn: the page takes its loading picture
	// away (web/wasm/start.js), once
	static int ready;
	if (!ready) {
		ready = 1;
		gehoer_ready();
	}
	double ms = emscripten_get_now() - t0;
	sum += ms;
	if (ms > worst) worst = ms;
	// a slow frame, and whether memory was collected in it
	static unsigned gc;
	unsigned gc_no = gehoer_gc();
	if (ms > 25)
		printf("slow frame: %.0f ms, collections %u\n", ms, gc_no - gc);
	gc = gc_no;
	if (++n == 120) {
		// and how many frames a second there were, by the clock
		static double last;
		double now = emscripten_get_now();
		printf("frames: mean %.1f ms, worst %.1f ms, %.0f a second\n",
			sum / n, worst, last ? n * 1000.0 / (now - last) : 0.0);
		last = now;
		printf("pointer: %.0f,%.0f screen %dx%d drawn %dx%d\n",
			GetMouseX() * 1.0, GetMouseY() * 1.0,
			GetScreenWidth(), GetScreenHeight(),
			GetRenderWidth(), GetRenderHeight());
		sum = worst = 0;
		n = 0;
	}
}

// wipe_stack clears the stack below the caller, all that calls now done
// left there. TinyGo's collector reads the drawing thread's stack as it
// lies, and holds whatever looks like a pointer. A frame's functions do
// not write to every byte of theirs, so a pointer from the loading could
// lie on in such a gap, frame after frame: a table of 512 KB was kept
// for good that way, and read through at every collection, 20 ms each
// on a fast Mac. Which build is hit is chance: it follows from how large
// the functions' frames are.
static void wipe_stack(void) {
	// not the lowest bytes: a debug build keeps its marks there
	char *low = &__stack_low + 64;
	memset(low, 0, (char *)emscripten_stack_get_current() - low);
}

int main(void) {
	// where things lie, for finding faults in the memory
	char *go = gehoer_go_heap_base;
	printf("memory: stack %p-%p globals %p\n",
		&__stack_low, &__stack_high, &__global_base);
	printf("memory: Go %p-%p heap %p all %zu\n",
		go, go + GO_HEAP, &__heap_base, emscripten_get_heap_size());
#ifndef GEHOER_VERBOSE
	// raylib tells of every file and texture: each line a call to
	// the page. Only what is wrong is told.
	SetTraceLogLevel(LOG_WARNING);
#endif
	_initialize();
#ifdef GEHOER_THREADS
	// the sound's own thread is started here, where its start can be
	// waited for (Asyncify); Go finds the sound ready (sound.NewPlayer)
	InitAudioDevice();
#endif
	gehoer_workers_start(); // before Go: they are ready when it starts
	gehoer_start();
	wipe_stack(); // what the loading left
	gehoer_running();
	// the browser calls a frame when the screen is ready for one
	emscripten_set_main_loop(frame, 0, 0);
	return 0;
}

// how many seconds the player's clock is ahead of UTC at the moment ms
// (milliseconds since 1970): the browser knows the zone, Go does not.
// Asked anew each time, since it changes with summer time and journeys
// while the page stays open. JavaScript gives minutes behind UTC.
EM_JS(int, gehoer_utc_offset, (double ms), {
	return -60 * new Date(ms).getTimezoneOffset();
});

// the language the page starts in until one is chosen (web/language.js),
// into buf, n long; a page without that rule is a test's, in English
EM_JS(void, gehoer_start_language, (char *buf, int n), {
	const name = globalThis.gehoerStartLanguage;
	stringToUTF8(name ? name() : "english", buf, n);
});

// localStorage, a string per key
EM_JS(int, gehoer_storage_has, (const char *key), {
	return localStorage.getItem(UTF8ToString(key)) === null ? 0 : 1;
});

EM_JS(int, gehoer_storage_len, (const char *key), {
	var v = localStorage.getItem(UTF8ToString(key));
	return v === null ? -1 : lengthBytesUTF8(v);
});

EM_JS(void, gehoer_storage_get, (const char *key, char *buf, int n), {
	stringToUTF8(localStorage.getItem(UTF8ToString(key)), buf, n + 1);
});

// 1 when stored, 0 when the browser would not (full, or storage off)
EM_JS(int, gehoer_storage_set, (const char *key, const char *v, int n), {
	try {
		localStorage.setItem(UTF8ToString(key), UTF8ToString(v, n));
	} catch (e) {
		return 0;
	}
	if (Module.saved) Module.saved(UTF8ToString(key)); // platform.js
	return 1;
});

EM_JS(void, gehoer_storage_remove, (const char *key), {
	localStorage.removeItem(UTF8ToString(key));
});

// a save failed: the page tells the player. whole: a file written whole,
// the stars, the cards or the streak; else a line of a log
EM_JS(void, gehoer_storage_failed, (int whole), {
	globalThis.gehoerNotSaved?.(!!whole);
});

// the version of packed logs that the server reads, as the page has it from
// there on this visit (web/account.js); 0, pack nothing, when it has not
EM_JS(int, gehoer_packed_logs, (void), {
	return globalThis.gehoerPackedLogs ?? 0;
});

// the build's name (start.js), its first seven digits as a number; 0 when
// it has none
EM_JS(int, gehoer_build, (void), {
	return globalThis.gehoerBuild ?? 0;
});

// The program's files, for Go (internal/files/cfs_tinyweb.go): built here, with
// Emscripten's own headers.

// the size of a file, -1 when it is not there
long file_size(const char *p) {
	FILE *f = fopen(p, "rb");
	if (!f) return -1;
	fseek(f, 0, SEEK_END);
	long n = ftell(f);
	fclose(f);
	return n;
}

// read a whole file into buf, n long
void file_read(const char *p, char *buf, long n) {
	FILE *f = fopen(p, "rb");
	if (!f) return;
	fread(buf, 1, n, f);
	fclose(f);
}

// the names in a folder, each ended by a nought, into buf, n long; their
// count. When buf is full the rest are left out, and the console says so:
// a name is there whole, its nought with it, or not at all.
int file_names(const char *p, char *buf, int n) {
	DIR *d = opendir(p);
	if (!d) return -1;
	int at = 0, count = 0;
	struct dirent *e;
	while ((e = readdir(d))) {
		if (e->d_name[0] == '.') continue;
		int size = strlen(e->d_name) + 1; // the nought too
		if (size > n - at) {
			fprintf(stderr, "GEHOER: too many names in %s\n", p);
			break;
		}
		memcpy(buf + at, e->d_name, size);
		at += size;
		count++;
	}
	closedir(d);
	return count;
}

// What the page knows, handed over when it happens (web/wasm/platform.js)
// and kept here for Go to read (cmd/gehoer/main_tinyweb.go): no frame asks the page.
void gehoer_tap_now(float x, float y);   // cmd/gehoer/main_tinyweb.go
void gehoer_slide_now(float x, float y); // cmd/gehoer/main_tinyweb.go

#define MAX_TAPS 32
static struct {
	int dark, apple, back, down, n;
	float measures[7]; // insets top, right, bottom, left; screen w, h; ratio
	float taps[2 * MAX_TAPS], fx, fy;
	// when each finger came down, and each key and the mouse button (0),
	// in ms on the page's clock (performance.now)
	double when[MAX_TAPS], pressed[128];
} page_state;
static int running; // the game is up: a tap may sound at once

EMSCRIPTEN_KEEPALIVE void gehoer_state(int dark, float top, float right,
	float bottom, float left, float sw, float sh, float ratio, int apple) {
	float m[7] = {top, right, bottom, left, sw, sh, ratio};
	for (int i = 0; i < 7; i++) page_state.measures[i] = m[i];
	page_state.dark = dark;
	page_state.apple = apple;
}

EMSCRIPTEN_KEEPALIVE void gehoer_tap(float x, float y, int first,
	double when) {
	if (page_state.n < MAX_TAPS) {
		page_state.taps[2 * page_state.n] = x;
		page_state.taps[2 * page_state.n + 1] = y;
		page_state.when[page_state.n] = when;
		page_state.n++;
	}
	if (first) page_state.fx = x, page_state.fy = y, page_state.down = 1;
	// a key sounds the moment the finger comes down, not next frame
	if (running) gehoer_tap_now(x, y);
}

EMSCRIPTEN_KEEPALIVE void gehoer_finger(float x, float y, int down) {
	page_state.down = down;
	if (!down) return;
	page_state.fx = x, page_state.fy = y;
	if (running) gehoer_slide_now(x, y);
}

// a key went down, by raylib's number, or the mouse button, 0
EMSCRIPTEN_KEEPALIVE void gehoer_pressed(int key, double when) {
	if (key >= 0 && key < 128) page_state.pressed[key] = when;
}

// the page's clock, which its events are stamped by. emscripten_get_now
// counts from another moment in a build with threads.
EM_JS(double, page_now, (void), { return performance.now(); });

// how long ago that was, in seconds
double gehoer_pressed_ago(int key) {
	return (page_now() - page_state.pressed[key]) / 1000;
}

EMSCRIPTEN_KEEPALIVE void gehoer_back(void) { page_state.back++; }

void gehoer_running(void) { running = 1; }

// The voice's recordings have come. The page calls gehoer_voice_came
// (platform.js, voice), and that calls gehoer_voice_arrived in Go: the
// game hands them to the thread that unpacks them ahead.
void gehoer_voice_arrived(void); // cmd/gehoer/main_tinyweb.go
EMSCRIPTEN_KEEPALIVE void gehoer_voice_came(void) {
	if (running) gehoer_voice_arrived();
}

// Progress has come from the player's account (web/account.js). The game
// asks for it to be put in place when it rests (gehoer_take_saved).
static int saved_came = 0;
EMSCRIPTEN_KEEPALIVE void gehoer_saved_came(void) { saved_came = 1; }
EM_JS(int, gehoer_place_saved, (void), {
	return globalThis.gehoerPlace?.() ? 1 : 0;
});
int gehoer_take_saved(void) {
	if (!saved_came) return 0;
	saved_came = 0;
	return gehoer_place_saved();
}

int gehoer_dark(void) { return page_state.dark; }
int gehoer_apple(void) { return page_state.apple; }
float gehoer_measure(int i) { return page_state.measures[i]; }
int gehoer_finger_down(void) { return page_state.down; }
float gehoer_finger_x(void) { return page_state.fx; }
float gehoer_finger_y(void) { return page_state.fy; }

// the backs since last asked
int gehoer_take_backs(void) {
	int n = page_state.back;
	page_state.back = 0;
	return n;
}

// the taps since last asked, two numbers each, into out, and into ago how
// long ago each was, in seconds; their count
int gehoer_take_taps(float *out, double *ago) {
	int n = page_state.n;
	double now = n ? page_now() : 0; // asked only when there is a tap
	for (int i = 0; i < 2 * n; i++) out[i] = page_state.taps[i];
	for (int i = 0; i < n; i++)
		ago[i] = (now - page_state.when[i]) / 1000;
	page_state.n = 0;
	return n;
}

EM_JS(void, gehoer_want_back, (int want), {
	Module.wantBack(!!want);
});

EM_JS(void, gehoer_vibrate, (int ms), {
	if (navigator.vibrate) navigator.vibrate(ms);
});

// Recordings unpacked ahead, on a thread of their own
// (internal/sound/ahead_tinyweb.go): the piano's as the game starts, and
// the voice's lines that may be said next. Unpacked when it was to be
// said, each took 5–16 ms of a frame on a phone, and one answer could ask
// for five (60 ms). The file is read here, on the drawing thread, which
// has the files; the other thread unpacks it, from memory. When a recording
// is to be said, Go takes it (gehoer_take_unpacked) if it is ready, and
// unpacks it itself if it is not; one no longer wanted it drops.
#ifdef GEHOER_THREADS
#include <emscripten/threading.h>
#include <math.h>
#include <pthread.h>
#include <stdatomic.h>
#include <string.h>

// Whose a place in the table is: the drawing thread's when it is FREE or
// READY, and the other's when it is WORKING or DROPPED. Only WAITING may
// either take, by changing it to WORKING.
enum { FREE, WAITING, WORKING, READY, DROPPED };
typedef struct {
	char path[112];
	unsigned char *file; // as it is, till unpacked; n bytes
	int n;
	int with_sound; // the sound is made on the thread too
	unsigned turn;  // the lowest is unpacked first
	Wave wave;
	Sound sound; // made of the wave, on the thread too
	atomic_int state;
} recording;
// the piano's 28, and the voice's for one question (some 60)
#define MAX_RECORDINGS 160
static recording recordings[MAX_RECORDINGS];
static _Atomic uint32_t recordings_asked; // how many; wakes the thread

static int became(recording *o, int from, int to) {
	return atomic_compare_exchange_strong(&o->state, &from, to);
}

static void unpack(recording *o) {
	Wave w = LoadWaveFromMemory(".mp3", o->file, o->n);
	UnloadFileData(o->file);
	// 16 bits a sample, half of what the unpacking gives
	if (w.data) WaveFormat(&w, w.sampleRate, 16, w.channels);
	o->wave = w;
	// and, if asked for, the sound made of it, set to the device's
	// rate: on the drawing thread that took 24–30 ms of a frame for each
	// recording, and the next tone came late. (A sound is several times
	// its recording in size, so it is asked for only for the likeliest
	// of the voice's lines.)
	if (w.data && o->with_sound) o->sound = LoadSoundFromWave(w);
	if (w.data && became(o, WORKING, READY)) return;
	// no sound in it, or nobody wants it any more
	if (w.data) {
		if (o->with_sound) UnloadSound(o->sound);
		UnloadWave(w);
	}
	atomic_store(&o->state, FREE);
}

static void *unpacker(void *arg) {
	for (;;) {
		uint32_t asked = atomic_load(&recordings_asked);
		recording *next = NULL;
		for (int i = 0; i < MAX_RECORDINGS; i++) {
			recording *o = &recordings[i];
			if (atomic_load(&o->state) == WAITING &&
				(!next || o->turn < next->turn))
				next = o;
		}
		if (!next)
			emscripten_futex_wait((void *)&recordings_asked, asked,
				INFINITY);
		else if (became(next, WAITING, WORKING))
			unpack(next);
	}
	return NULL;
}

void gehoer_unpack_ahead(const char *path, int with_sound) {
	static int running;
	recording *o = NULL;
	for (int i = 0; i < MAX_RECORDINGS && !o; i++)
		if (atomic_load(&recordings[i].state) == FREE)
			o = &recordings[i];
	if (!o || strlen(path) >= sizeof o->path) return;
	o->file = LoadFileData(path, &o->n);
	if (!o->file) return;
	strcpy(o->path, path);
	o->with_sound = with_sound;
	o->sound = (Sound){0};
	o->turn = atomic_load(&recordings_asked);
	atomic_store(&o->state, WAITING);
	atomic_fetch_add(&recordings_asked, 1);
	emscripten_futex_wake((void *)&recordings_asked, 1);
	if (!running) {
		pthread_t t;
		running = !pthread_create(&t, NULL, unpacker, NULL);
	}
}

// taken gives the recording at path if it is ready, its place no longer in
// use once it is read; NULL if it is not, and the thread lets it be.
static recording *taken(const char *path) {
	for (int i = 0; i < MAX_RECORDINGS; i++) {
		recording *o = &recordings[i];
		int v = atomic_load(&o->state);
		if (v == FREE || v == DROPPED || strcmp(o->path, path)) continue;
		if (became(o, WAITING, WORKING)) {
			UnloadFileData(o->file);
			atomic_store(&o->state, FREE);
			return NULL;
		}
		if (became(o, WORKING, DROPPED)) return NULL;
		// ready, or there was no sound in it
		return atomic_load(&o->state) == READY ? o : NULL;
	}
	return NULL;
}

// Into out go eleven numbers: the wave (frames, rate, bits, channels, data)
// and the sound (buffer, processor, rate, bits, channels, frames).
int gehoer_take_unpacked(const char *path, unsigned *out) {
	recording *o = taken(path);
	if (!o) return 0;
	Wave w = o->wave;
	Sound s = o->sound;
	unsigned v[11] = {w.frameCount, w.sampleRate, w.sampleSize, w.channels,
		(unsigned)(uintptr_t)w.data,
		(unsigned)(uintptr_t)s.stream.buffer,
		(unsigned)(uintptr_t)s.stream.processor, s.stream.sampleRate,
		s.stream.sampleSize, s.stream.channels, s.frameCount};
	memcpy(out, v, sizeof v);
	atomic_store(&o->state, FREE);
	return 1;
}

void gehoer_drop_unpacked(const char *path) {
	recording *o = taken(path);
	if (!o) return;
	if (o->with_sound) UnloadSound(o->sound);
	UnloadWave(o->wave);
	atomic_store(&o->state, FREE);
}
#else
void gehoer_unpack_ahead(const char *path, int with_sound) {}
int gehoer_take_unpacked(const char *path, unsigned *out) { return 0; }
void gehoer_drop_unpacked(const char *path) {}
#endif

// The workers (Sak 235): threads that run the game's kernels, Go
// code that only reckons on memory made before it was called
// (internal/threads, For). A job is cut in pieces; the workers and
// the drawing thread take them one by one till none is left, then the
// drawing thread waits for the last. A worker not started yet takes
// none, so the drawing thread never waits for one that is not there.
#ifdef GEHOER_THREADS
#include <emscripten/threading.h>
#include <limits.h>
#include <math.h>

void gehoer_kernel_run(int k, int lo, int hi); // Go: internal/threads

#ifndef MAX_WORKERS // -DMAX_WORKERS=0: all on the drawing thread
#define MAX_WORKERS 6
#endif
static int workers_n;
// the job: its number and the next piece to take, in one word, so a
// piece is never taken from a job that is already over
static _Atomic uint64_t work_claim;
static _Atomic uint32_t work_wake; // the job's number, waited on
static atomic_int work_n, work_pieces, work_left;

// work_take runs pieces of job g till none is left.
static void work_take(uint32_t g) {
	for (;;) {
		uint64_t c = atomic_load(&work_claim);
		uint32_t k = (uint32_t)c;
		int pieces = atomic_load(&work_pieces);
		long long n = atomic_load(&work_n);
		if ((uint32_t)(c >> 32) != g || k >= (uint32_t)pieces)
			return;
		if (!atomic_compare_exchange_weak(&work_claim, &c, c + 1))
			continue;
		gehoer_kernel_run(k, n * k / pieces, n * (k + 1) / pieces);
		atomic_fetch_sub(&work_left, 1);
	}
}

static void *worker(void *arg) {
	uint32_t seen = 0;
	for (;;) {
		uint32_t g = atomic_load(&work_wake);
		if (g == seen) {
			emscripten_futex_wait((void *)&work_wake, g, INFINITY);
			continue;
		}
		seen = g;
		work_take(g);
	}
	return NULL;
}

// gehoer_workers_start starts a worker a core, less two: one for the
// drawing thread, one for the sound and the unpacking.
void gehoer_workers_start(void) {
	int want = emscripten_num_logical_cores() - 2;
	want = want < 0 ? 0 : want > MAX_WORKERS ? MAX_WORKERS : want;
	for (int i = 0; i < want; i++) {
		pthread_t t;
		if (pthread_create(&t, NULL, worker, NULL)) break;
		workers_n++;
	}
}

int gehoer_workers_count(void) { return workers_n + 1; }

void gehoer_workers_for(int n, int pieces) {
	static uint32_t gen;
	gen++;
	atomic_store(&work_n, n);
	atomic_store(&work_pieces, pieces);
	atomic_store(&work_left, pieces);
	atomic_store(&work_claim, (uint64_t)gen << 32);
	atomic_store(&work_wake, gen);
	emscripten_futex_wake((void *)&work_wake, INT_MAX);
	work_take(gen);
	while (atomic_load(&work_left) > 0)
		; // the last pieces, on the workers
}
#else
void gehoer_workers_start(void) {}
#endif
