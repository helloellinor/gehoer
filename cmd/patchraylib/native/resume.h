// gehoer: the sound looked after when the player comes back to the game.
// At the end of raudio.c, for only there can AUDIO be reached; before
// gehoer_readout.h.
//
// Android freezes an app that has been away for a while. If the output is
// changed meanwhile, the stream may be dead when the app wakes, with no
// word of it to miniaudio, and the game is silent for good. So each time
// the player comes back a thread listens for the callbacks, for a second,
// and opens the stream anew if there are none. The sounds loaded are
// raylib's, and are not touched.

#include <time.h>
#include <unistd.h>

#define GEHOER_MS 1000000LL // in ns
// this long without a callback, and the stream is taken for dead; one
// that runs has them every 5 to 40 ms
#define GEHOER_QUIET (300*GEHOER_MS)
#define GEHOER_WATCHED (1000*GEHOER_MS) // how long it is watched
#define GEHOER_TRIES 3                  // streams opened, at the most

// gehoer_visit goes up each time the player leaves or comes back: a
// watch is over when it is no longer the visit it was begun in.
static atomic_int gehoer_visit;

static long long gehoer_now(void) {
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec*1000000000LL + t.tv_nsec;
}

// gehoer_reopen opens the stream anew, unless something has happened
// since it was found dead: the player has left, it has been opened by
// miniaudio (whom the lock may have waited for), or it runs after all.
static void gehoer_reopen(int visit, int opens, int beats) {
	pthread_mutex_lock(&gehoer_lock);
	if (visit == atomic_load(&gehoer_visit) &&
		opens == atomic_load(&gehoer_opens) &&
		beats == atomic_load(&gehoer_beats) &&
		!atomic_load(&gehoer_closed) && AUDIO.System.isReady &&
		AUDIO.System.context.backend == ma_backend_aaudio) {
		gehoer_reason = GEHOER_RESUMED;
		// a failure shows as no callbacks, and is tried again
		(void)ma_device_reinit__aaudio(&AUDIO.System.device,
			ma_device_type_playback);
	}
	gehoer_unlock();
}

static void *gehoer_watch(void *arg) {
	int visit = (int)(intptr_t)arg;
	int opens = atomic_load(&gehoer_opens);
	int beats = atomic_load(&gehoer_beats);
	long long from = gehoer_now(), last = from;
	for (int tries = 0; tries < GEHOER_TRIES;) {
		usleep(20*1000);
		if (visit != atomic_load(&gehoer_visit)) break;
		long long now = gehoer_now();
		int heard = atomic_load(&gehoer_beats);
		if (heard != beats) {
			beats = heard;
			last = now;
			if (now - from >= GEHOER_WATCHED) break; // it runs
		}
		// a stream just opened by miniaudio gets its time too
		int opened = atomic_load(&gehoer_opens);
		if (opened != opens) {
			opens = opened;
			from = last = now;
		}
		if (now - last < GEHOER_QUIET) continue;
		gehoer_reopen(visit, opens, beats);
		tries++;
		opens = atomic_load(&gehoer_opens);
		beats = atomic_load(&gehoer_beats);
		from = last = gehoer_now();
	}
	return NULL;
}

// gehoer_audio_paused and gehoer_audio_resumed are told when the player
// leaves the game and comes back (cmd/gehoer/main_android.go). They are
// called on the drawing thread, and wait for nothing.
void gehoer_audio_paused(void) { atomic_fetch_add(&gehoer_visit, 1); }

void gehoer_audio_resumed(void) {
	intptr_t visit = atomic_fetch_add(&gehoer_visit, 1) + 1;
	pthread_t thread;
	if (pthread_create(&thread, NULL, gehoer_watch, (void *)visit) == 0)
		pthread_detach(thread);
}
