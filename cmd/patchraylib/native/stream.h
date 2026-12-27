// gehoer: what the changes in raudio.c and miniaudio.h call
// (cmd/patchraylib/changes.go). Built into raudio.c alone.
//
// GEHOER_AUDIO_DEBUG is set by scripts/raylib-android.sh for the audio
// debug build. The first half here is in every build, the second in that
// one alone.

#ifndef GEHOER_STREAM_H
#define GEHOER_STREAM_H

// why the stream now open was opened
enum { GEHOER_STARTED, GEHOER_REROUTED, GEHOER_RESUMED };

#include <pthread.h>
#include <stdatomic.h>

// gehoer_lock is held while the stream is closed and opened again, and
// while the readout reads it. The audio callback never takes it: AAudio
// waits for the callback when it closes a stream, and the two would wait
// for each other.
static pthread_mutex_t gehoer_lock = PTHREAD_MUTEX_INITIALIZER;
static int gehoer_reason = GEHOER_STARTED; // guarded by gehoer_lock

static atomic_int gehoer_opens;    // streams opened since the start
static atomic_int gehoer_beats;    // callbacks since the start
static atomic_int gehoer_closed;   // the game is ending: open no more
static _Atomic(void *) gehoer_failed; // the last stream to report a fault

// gehoer_error notes which stream reported a fault, from its callback.
static void gehoer_error(void *stream) {
	atomic_store(&gehoer_failed, stream);
}

// gehoer_begin_reroute takes the lock and gives 1 when miniaudio is to
// open the stream again after a fault. 0, with nothing held, when that is
// done: the stream there now is another than the one that failed
// (gehoer_watch, resume.h, came first), or the game is ending.
static int gehoer_begin_reroute(void **stream) {
	pthread_mutex_lock(&gehoer_lock); // before *stream is read
	if (atomic_load(&gehoer_closed) || (*stream != NULL &&
		*stream != atomic_load(&gehoer_failed))) {
		pthread_mutex_unlock(&gehoer_lock);
		return 0;
	}
	gehoer_reason = GEHOER_REROUTED;
	return 1;
}

static void gehoer_unlock(void) { pthread_mutex_unlock(&gehoer_lock); }

// gehoer_closing waits for a stream that is being opened again, and lets
// no other be. The next InitAudioDevice opens one, and lifts it.
static void gehoer_closing(void) {
	pthread_mutex_lock(&gehoer_lock);
	atomic_store(&gehoer_closed, 1);
	pthread_mutex_unlock(&gehoer_lock);
}

#ifdef GEHOER_AUDIO_DEBUG

#include <string.h>
#include <sys/system_properties.h>

// gehoer_low_latency tells whether to ask for the performance mode
// LOW_LATENCY; else it is NONE. The debug build can be told which, to
// compare them: adb shell setprop debug.gehoer.mode low_latency. It is
// asked each time a stream is opened.
static int gehoer_low_latency(void) {
	char mode[PROP_VALUE_MAX] = "";
	__system_property_get("debug.gehoer.mode", mode);
	return strcmp(mode, "low_latency") == 0;
}

static atomic_int gehoer_largest; // the most frames a callback asked for

// A frame has three numbers: as raylib mixes it, as it is given to
// Android, and in the stream open now, which counts from its own start.
// Between the first two lies what miniaudio has had mixed ahead.
static atomic_llong gehoer_mixed_frames;
static atomic_llong gehoer_given_frames;
static atomic_llong gehoer_ahead; // given + waiting - mixed
static atomic_llong gehoer_first; // the first frame given to this stream

static void gehoer_mixed(int frames) {
	atomic_fetch_add(&gehoer_mixed_frames, frames);
}

// gehoer_given counts a callback of AAudio's, when it is answered;
// waiting is what miniaudio has mixed and not yet given.
static void gehoer_given(int frames, int waiting) {
	long long given = atomic_fetch_add(&gehoer_given_frames, frames);
	atomic_store(&gehoer_ahead, given + frames + waiting -
		atomic_load(&gehoer_mixed_frames));
	atomic_fetch_add(&gehoer_beats, 1);
	if (frames > atomic_load(&gehoer_largest))
		atomic_store(&gehoer_largest, frames);
}

static void gehoer_opened(void) {
	atomic_store(&gehoer_first, atomic_load(&gehoer_given_frames));
	atomic_store(&gehoer_largest, 0);
	atomic_store(&gehoer_closed, 0);
	atomic_fetch_add(&gehoer_opens, 1);
}

#else

static inline int gehoer_low_latency(void) { return 0; }
static inline void gehoer_mixed(int frames) { (void)frames; }
static inline void gehoer_given(int frames, int waiting) {
	(void)frames; (void)waiting;
	atomic_fetch_add(&gehoer_beats, 1);
}
static inline void gehoer_opened(void) {
	atomic_store(&gehoer_closed, 0);
	atomic_fetch_add(&gehoer_opens, 1);
}

#endif
#endif
