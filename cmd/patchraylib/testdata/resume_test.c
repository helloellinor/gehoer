// Tries native/stream.h and native/resume.h without Android
// (resume_test.go builds and runs it): AAudio, miniaudio and raylib are
// stood in for by the few lines here. Each case is a process of its own,
// all at the same time, as they wait by the clock.

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/wait.h>
#include <unistd.h>
#include "../native/stream.h"

enum { ma_backend_aaudio = 1, ma_device_type_playback = 1 };
typedef struct { void *stream; } ma_device;
static struct {
	struct {
		int isReady;
		struct { int backend; } context;
		ma_device device;
	} System;
} AUDIO = {{1, {ma_backend_aaudio}, {0}}};

static char streams[16];    // their addresses are the streams
static atomic_int running;  // the stream now open calls back
static int dead;            // so many of the next streams never do
static int reinit_ms = 50;  // how long it takes to open one
static atomic_int busy;     // threads in the reinit now
static atomic_int overlaps; // times there were two
static int reopened;        // by the watch

static void *callbacks(void *arg) {
	for (;;) {
		usleep(20*1000);
		if (atomic_load(&running)) gehoer_given(960, 0, 48000, 48000);
	}
	return arg;
}

static int ma_device_reinit__aaudio(ma_device *d, int type) {
	(void)type;
	if (atomic_fetch_add(&busy, 1)) atomic_fetch_add(&overlaps, 1);
	atomic_store(&running, 0);
	usleep(reinit_ms*1000);
	if (gehoer_reason == GEHOER_RESUMED) reopened++;
	gehoer_opened();
	d->stream = &streams[atomic_load(&gehoer_opens)];
	if (dead > 0) dead--;
	else atomic_store(&running, 1);
	atomic_fetch_sub(&busy, 1);
	return 0;
}

#include "../native/resume.h"

// what the changed miniaudio does with a fault it was told of
static void reroute(void) {
	if (!gehoer_begin_reroute(&AUDIO.System.device.stream)) return;
	ma_device_reinit__aaudio(&AUDIO.System.device, 1);
	gehoer_unlock();
}

static void ms(int n) { usleep(n*1000); }
static int opens(void) { return atomic_load(&gehoer_opens); }

#define CHECK(ok) \
	if (!(ok)) return printf("line %d: " #ok " (%d opened)\n", \
		__LINE__, opens()), 1

// a stream that runs is left alone
static int runs(void) {
	gehoer_audio_paused();
	gehoer_audio_resumed();
	ms(1500);
	CHECK(opens() == 1);
	return 0;
}

// a dead one is opened again, once, and sounds within a second
static int dies_away(void) {
	atomic_store(&running, 0);
	gehoer_audio_resumed();
	ms(200);
	CHECK(opens() == 1); // not at once: it may only be slow
	ms(700);
	CHECK(opens() == 2 && atomic_load(&running) && reopened == 1);
	ms(1000);
	CHECK(opens() == 2);
	return 0;
}

// one that stops a while after the player came back
static int dies_late(void) {
	gehoer_audio_resumed();
	ms(500);
	atomic_store(&running, 0);
	ms(700);
	CHECK(opens() == 2 && atomic_load(&running));
	return 0;
}

// it is tried three times, and then no more
static int gives_up(void) {
	dead = 9;
	atomic_store(&running, 0);
	gehoer_audio_resumed();
	ms(2000);
	CHECK(opens() == 4 && reopened == 3);
	return 0;
}

// the player leaves again: nothing is opened behind their back
static int leaves(void) {
	atomic_store(&running, 0);
	gehoer_audio_resumed();
	ms(150);
	gehoer_audio_paused();
	ms(800);
	CHECK(opens() == 1);
	return 0;
}

// out and in again quickly: one watch alone opens the stream
static int leaves_and_comes(void) {
	atomic_store(&running, 0);
	for (int i = 0; i < 5; i++) {
		gehoer_audio_resumed();
		ms(30);
		gehoer_audio_paused();
	}
	gehoer_audio_resumed();
	ms(1500);
	CHECK(opens() == 2 && !atomic_load(&overlaps));
	return 0;
}

// miniaudio is told, late, of the stream that the watch has replaced
static int told_late(void) {
	atomic_store(&running, 0);
	void *old = AUDIO.System.device.stream;
	gehoer_audio_resumed();
	ms(600);
	CHECK(opens() == 2);
	gehoer_error(old);
	reroute();
	CHECK(opens() == 2);
	gehoer_error(AUDIO.System.device.stream); // but this one is real
	reroute();
	CHECK(opens() == 3);
	return 0;
}

// miniaudio is at it already, and slow: the watch waits, and then lets
// the new stream be
static int waits_for_miniaudio(void) {
	atomic_store(&running, 0);
	reinit_ms = 600;
	gehoer_audio_resumed();
	ms(50);
	gehoer_error(AUDIO.System.device.stream);
	reroute();
	ms(1500);
	CHECK(opens() == 2 && !reopened && !atomic_load(&overlaps));
	return 0;
}

// the game ends: nothing is opened after it
static int ends(void) {
	atomic_store(&running, 0);
	gehoer_audio_resumed();
	ms(100);
	gehoer_closing();
	gehoer_error(AUDIO.System.device.stream);
	reroute();
	ms(700);
	CHECK(opens() == 1);
	return 0;
}

int main(void) {
	int (*cases[])(void) = {runs, dies_away, dies_late, gives_up, leaves,
		leaves_and_comes, told_late, waits_for_miniaudio, ends};
	int n = sizeof cases/sizeof *cases, failed = 0;
	for (int i = 0; i < n; i++) {
		if (fork()) continue;
		pthread_t t;
		gehoer_opened();
		AUDIO.System.device.stream = &streams[1];
		atomic_store(&running, 1);
		pthread_create(&t, NULL, callbacks, NULL);
		ms(100);
		int bad = cases[i]();
		fflush(stdout);
		_exit(bad);
	}
	for (int i = 0; i < n; i++) {
		int status;
		wait(&status);
		if (status) failed = 1;
	}
	return failed;
}
