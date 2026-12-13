// The browser build with TinyGo (Sak 206): Go and raylib in one
// WebAssembly program, built by Emscripten (build-wasm.sh). This is
// what Emscripten gives that TinyGo looks for, the start, and the saved
// state in localStorage (internal/files/saved_tinyweb.go).

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <dirent.h>
#include <emscripten.h>
#include <emscripten/heap.h>
#include "raylib.h"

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
	printf("minne: go-hagen %d MB\n", (go_pages - page(0)) / 16);
#ifdef GEHOER_KVEN
	// for measuring: who asked for the memory that made it grow
	static char kven[3000];
	emscripten_get_callstack(EM_LOG_JS_STACK, kven, sizeof kven);
	printf("kven: %s\n", kven);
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
uint32_t arc4random(void) {
	return (uint32_t)(emscripten_random() * 4294967295.0);
}

// Go, made ready as a library: never ended (-buildmode=c-shared)
void _initialize(void);
void gehoer_start(void); // cmd/gehoer/main_tinyweb.go: the window, the game
void gehoer_i_gang(void);
void gehoer_frame(void); // loop_tinyweb.go: one frame
unsigned gehoer_gc(void); // loop_tinyweb.go: collections so far

extern char __global_base, __heap_base, __stack_low, __stack_high;

// GLFW reckons the pointer as the page's point × its window ÷ the
// canvas on the page. raylib sizes the canvas to the browser window
// but never tells GLFW, which kept 1200 × 800: GLFW's window is set
// to the canvas here, so pointer and finger land where they are.
EM_JS(void, glfw_fylg, (int w, int h), {
	if (GLFW.active) {
		GLFW.active.width = w;
		GLFW.active.height = h;
	}
});

// for measuring (report.js): where raylib takes the pointer to be
EMSCRIPTEN_KEEPALIVE void gehoer_mus(void) {
	printf("mus no: %d,%d\n", GetMouseX(), GetMouseY());
}

EM_JS(void, gehoer_klar, (void), {
	if (Module.gehoerKlar) Module.gehoerKlar();
});

// ramme draws one frame and keeps its time: every 120 frames the mean
// and the worst are written out, for measuring (report.js sends them)
static void ramme(void) {
	static double sum, worst;
	static int n;
	double t0 = emscripten_get_now();
	// told only when the size changes: no call to the page per frame
	static int w, h;
	if (w != GetScreenWidth() || h != GetScreenHeight()) {
		w = GetScreenWidth();
		h = GetScreenHeight();
		glfw_fylg(w, h);
	}
	gehoer_frame();
	// the first frame is drawn: the page takes its loading picture
	// away (web/wasm/start.js), once
	static int klar;
	if (!klar) {
		klar = 1;
		gehoer_klar();
	}
	double ms = emscripten_get_now() - t0;
	sum += ms;
	if (ms > worst) worst = ms;
	// a slow frame, and whether memory was collected in it
	static unsigned gc;
	unsigned gc_no = gehoer_gc();
	if (ms > 25)
		printf("sein ramme: %.0f ms, samla %u\n", ms, gc_no - gc);
	gc = gc_no;
	if (++n == 120) {
		// and how many frames a second there were, by the clock
		static double sist;
		double no = emscripten_get_now();
		printf("ramme: snitt %.1f ms, verst %.1f ms, %.0f i sekundet\n",
			sum / n, worst, sist ? n * 1000.0 / (no - sist) : 0.0);
		sist = no;
		printf("mus: %.0f,%.0f skjerm %dx%d teikn %dx%d\n",
			GetMouseX() * 1.0, GetMouseY() * 1.0,
			GetScreenWidth(), GetScreenHeight(),
			GetRenderWidth(), GetRenderHeight());
		sum = worst = 0;
		n = 0;
	}
}

int main(void) {
	// where things lie, for finding faults in the memory
	char *go = gehoer_go_heap_base;
	printf("minne: stabel %p-%p globale %p\n",
		&__stack_low, &__stack_high, &__global_base);
	printf("minne: go %p-%p heap %p heile %zu\n",
		go, go + GO_HEAP, &__heap_base, emscripten_get_heap_size());
#ifndef GEHOER_ALT
	// raylib tells of every file and texture: each line a call to
	// the page. Only what is wrong is told.
	SetTraceLogLevel(LOG_WARNING);
#endif
	_initialize();
#ifdef GEHOER_TRAD
	// the sound's own thread is started here, where its start can be
	// waited for (Asyncify); Go finds the sound ready (sound.NewPlayer)
	InitAudioDevice();
#endif
	gehoer_start();
	gehoer_i_gang();
	// the browser calls a frame when the screen is ready for one
	emscripten_set_main_loop(ramme, 0, 0);
	return 0;
}

// localStorage, a string per key, as the other web build keeps it
EM_JS(int, gehoer_lager_len, (const char *key), {
	var v = localStorage.getItem(UTF8ToString(key));
	return v === null ? -1 : lengthBytesUTF8(v);
});

EM_JS(void, gehoer_lager_les, (const char *key, char *buf, int n), {
	stringToUTF8(localStorage.getItem(UTF8ToString(key)), buf, n + 1);
});

EM_JS(void, gehoer_lager_set, (const char *key, const char *v, int n), {
	localStorage.setItem(UTF8ToString(key), UTF8ToString(v, n));
});

// The program's files, for Go (internal/files/cfs_tinyweb.go): built here, with
// Emscripten's own headers.

// the size of a file, -1 when it is not there
long fil_storleik(const char *p) {
	FILE *f = fopen(p, "rb");
	if (!f) return -1;
	fseek(f, 0, SEEK_END);
	long n = ftell(f);
	fclose(f);
	return n;
}

// read a whole file into buf, n long
void fil_les(const char *p, char *buf, long n) {
	FILE *f = fopen(p, "rb");
	if (!f) return;
	fread(buf, 1, n, f);
	fclose(f);
}

// the names in a folder, each ended by a nought, into buf; their count
int fil_namn(const char *p, char *buf, int n) {
	DIR *d = opendir(p);
	if (!d) return -1;
	int at = 0, count = 0;
	struct dirent *e;
	while ((e = readdir(d))) {
		if (e->d_name[0] == '.') continue;
		int i = 0;
		while (e->d_name[i] && at < n - 1) buf[at++] = e->d_name[i++];
		buf[at++] = 0;
		count++;
	}
	closedir(d);
	return count;
}

// What the page knows, handed over when it happens (web/wasm/platform.js)
// and kept here for Go to read (cmd/gehoer/main_tinyweb.go): no frame asks the page.
void gehoer_tap_now(float x, float y);   // cmd/gehoer/main_tinyweb.go
void gehoer_slide_now(float x, float y); // cmd/gehoer/main_tinyweb.go

#define MAX_TRYKK 32
static struct {
	int dark, apple, lang, back, down, n;
	float maal[7]; // insets top, right, bottom, left; screen w, h; ratio
	float trykk[2 * MAX_TRYKK], fx, fy;
} sida;
static int i_gang; // the game is up: a tap may sound at once

EMSCRIPTEN_KEEPALIVE void gehoer_stode(int dark, float top, float right,
	float bottom, float left, float sw, float sh, float ratio, int apple,
	int lang) {
	float m[7] = {top, right, bottom, left, sw, sh, ratio};
	for (int i = 0; i < 7; i++) sida.maal[i] = m[i];
	sida.dark = dark;
	sida.apple = apple;
	sida.lang = lang;
}

EMSCRIPTEN_KEEPALIVE void gehoer_trykk(float x, float y, int first) {
	if (sida.n < MAX_TRYKK) {
		sida.trykk[2 * sida.n] = x;
		sida.trykk[2 * sida.n + 1] = y;
		sida.n++;
	}
	if (first) sida.fx = x, sida.fy = y, sida.down = 1;
	// a key sounds the moment the finger comes down, not next frame
	if (i_gang) gehoer_tap_now(x, y);
}

EMSCRIPTEN_KEEPALIVE void gehoer_finger(float x, float y, int down) {
	sida.down = down;
	if (!down) return;
	sida.fx = x, sida.fy = y;
	if (i_gang) gehoer_slide_now(x, y);
}

EMSCRIPTEN_KEEPALIVE void gehoer_tilbake(void) { sida.back++; }

void gehoer_i_gang(void) { i_gang = 1; }
int gehoer_dark(void) { return sida.dark; }
int gehoer_apple(void) { return sida.apple; }
int gehoer_lang(void) { return sida.lang; }
float gehoer_maal(int i) { return sida.maal[i]; }
int gehoer_finger_nede(void) { return sida.down; }
float gehoer_finger_x(void) { return sida.fx; }
float gehoer_finger_y(void) { return sida.fy; }

// the backs since last asked
int gehoer_ta_tilbake(void) {
	int n = sida.back;
	sida.back = 0;
	return n;
}

// the taps since last asked, two numbers each, into out; their count
int gehoer_ta_trykk(float *out) {
	int n = sida.n;
	for (int i = 0; i < 2 * n; i++) out[i] = sida.trykk[i];
	sida.n = 0;
	return n;
}

EM_JS(void, gehoer_vil_tilbake, (int want), {
	Module.gehoerVilTilbake(!!want);
});

EM_JS(void, gehoer_dirr, (int ms), {
	if (navigator.vibrate) navigator.vibrate(ms);
});

// The voice's recordings unpacked ahead, on a thread of their own
// (internal/sound/ahead_tinyweb.go). Unpacked when it was to be said, each took
// 5–16 ms of a frame on a phone, and one answer could ask for five
// (60 ms). Go names them all at the start (gehoer_pakk_ut): the file
// is read here, on the drawing thread, which has the files; the other
// thread unpacks them one by one, from memory. When a recording is to
// be said, Go takes it (gehoer_pakka) if it is ready, and unpacks it
// itself if it is not.
#ifdef GEHOER_TRAD
#include <pthread.h>
#include <stdatomic.h>
#include <string.h>
#include <unistd.h>

enum { VENTAR, ARBEIDER, FERDIG, TEKEN };
typedef struct {
	char path[112];
	unsigned char *fil; // the file as it is, till unpacked
	int n;
	int med_ljod; // the sound is made on the thread too
	Wave wave;
	Sound sound; // made of the wave, on the thread too
	atomic_int stode;
} opptak;
#define MAX_OPPTAK 560
static opptak opptaka[MAX_OPPTAK];
static atomic_int opptak_n;

static void *pakkar(void *arg) {
	for (int i = 0;;) {
		if (i >= atomic_load(&opptak_n)) {
			usleep(30000);
			continue;
		}
		opptak *o = &opptaka[i++];
		int v = VENTAR;
		if (!atomic_compare_exchange_strong(&o->stode, &v, ARBEIDER))
			continue; // taken by Go already
		Wave w = LoadWaveFromMemory(".mp3", o->fil, o->n);
		UnloadFileData(o->fil);
		// 16 bits a sample, half of what the unpacking gives
		if (w.data) WaveFormat(&w, w.sampleRate, 16, w.channels);
		o->wave = w;
		// and, for the piano, the sound made of it, set to the
		// device's rate: on the drawing thread that took 24–30 ms
		// of a frame for each recording, and the next tone came
		// late. (A sound is several times its recording in size:
		// the voice's 200 are made when they are said.)
		if (w.data && o->med_ljod) o->sound = LoadSoundFromWave(w);
		v = ARBEIDER;
		if (w.data &&
			atomic_compare_exchange_strong(&o->stode, &v, FERDIG))
			continue;
		// no sound in it, or Go went on without it meanwhile
		if (w.data) {
			if (o->med_ljod) UnloadSound(o->sound);
			UnloadWave(w);
		}
		atomic_store(&o->stode, TEKEN);
	}
	return NULL;
}

void gehoer_pakk_ut(const char *path, int med_ljod) {
	static int i_gang;
	int n = atomic_load(&opptak_n);
	if (n >= MAX_OPPTAK || strlen(path) >= sizeof opptaka[0].path) return;
	opptak *o = &opptaka[n];
	o->fil = LoadFileData(path, &o->n);
	if (!o->fil) return;
	strcpy(o->path, path);
	o->med_ljod = med_ljod;
	o->sound = (Sound){0};
	atomic_store(&o->stode, VENTAR);
	atomic_store(&opptak_n, n + 1);
	if (!i_gang) {
		pthread_t t;
		i_gang = !pthread_create(&t, NULL, pakkar, NULL);
	}
}

// ut: the wave (frames, rate, bits, channels, data) and the sound
// (buffer, processor, rate, bits, channels, frames), eleven numbers
int gehoer_pakka(const char *path, unsigned *ut) {
	int n = atomic_load(&opptak_n);
	for (int i = 0; i < n; i++) {
		opptak *o = &opptaka[i];
		if (strcmp(o->path, path)) continue;
		int v = FERDIG;
		if (atomic_compare_exchange_strong(&o->stode, &v, TEKEN)) {
			Wave w = o->wave;
			Sound s = o->sound;
			unsigned v[11] = {w.frameCount, w.sampleRate, w.sampleSize,
				w.channels, (unsigned)(uintptr_t)w.data,
				(unsigned)(uintptr_t)s.stream.buffer,
				(unsigned)(uintptr_t)s.stream.processor,
				s.stream.sampleRate, s.stream.sampleSize,
				s.stream.channels, s.frameCount};
			memcpy(ut, v, sizeof v);
			return 1;
		}
		// not ready: Go unpacks it itself, and the thread lets it be
		v = VENTAR;
		if (atomic_compare_exchange_strong(&o->stode, &v, TEKEN))
			UnloadFileData(o->fil);
		v = ARBEIDER;
		atomic_compare_exchange_strong(&o->stode, &v, TEKEN);
		return 0;
	}
	return 0;
}
#else
void gehoer_pakk_ut(const char *path, int med_ljod) {}
int gehoer_pakka(const char *path, unsigned *ut) { return 0; }
#endif
