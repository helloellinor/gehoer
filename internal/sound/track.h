// The track: short sounds laid in the mix at the very sample. raylib starts
// a sound with the piece it mixes next, whenever the drawing thread asks;
// here the sound is asked for ahead, with the frame it is to begin on.
// Built with Go everywhere but in the browser, where web/wasm/glue.c has
// it.
//
// It hangs on raylib's last processor, which is given all that is mixed,
// just before it goes to the phone or computer. So every frame that is
// heard is counted here, and that count is the clock Rytme goes by. It
// takes no lock and no memory.

#include <math.h>
#include <stdatomic.h>
#include <stdlib.h>
#include "clock.h"

#ifndef RAYLIB_H
void AttachAudioMixedProcessor(void (*f)(void *samples, unsigned frames));
#endif

enum { GEHOER_SAMPLES = 16, GEHOER_SLOTS = 64 };
enum { GEHOER_FREE, GEHOER_READY, GEHOER_PLAYING };

// the sounds, one channel each, at the mixer's rate; never let go
static struct { float *pcm; int frames; } gehoer_samples[GEHOER_SAMPLES];
static int gehoer_samples_n;

// A slot is the drawing thread's while it is free, and the mixer's from
// when the mixer has it playing until it is free again. While it is ready,
// the one who changes its state first has it.
static struct gehoer_slot {
	atomic_int state;
	int sample;
	float gain;
	long long at; // the frame it begins on
} gehoer_slots[GEHOER_SLOTS];

static atomic_llong gehoer_mixed_to; // frames mixed so far
static int gehoer_rate = 48000;      // frames a second

// gehoer_slot_run adds to out, which begins at frame from, what slot s has
// for it.
static void gehoer_slot_run(struct gehoer_slot *s, float *out,
	long long from, int frames) {
	int ready = GEHOER_READY;
	if (atomic_load(&s->state) == GEHOER_READY) {
		if (s->at >= from + frames) return;
		if (!atomic_compare_exchange_strong(&s->state, &ready,
			GEHOER_PLAYING)) return;
		// late: begun at once, and left out when it is long gone
		if (s->at < from - gehoer_rate / 20) {
			atomic_store(&s->state, GEHOER_FREE);
			return;
		}
		if (s->at < from) s->at = from;
	}
	if (atomic_load(&s->state) != GEHOER_PLAYING) return;
	const float *pcm = gehoer_samples[s->sample].pcm;
	int length = gehoer_samples[s->sample].frames;
	int k = s->at > from ? (int)(s->at - from) : 0;
	int i = (int)(from + k - s->at);
	for (; k < frames && i < length; k++, i++) {
		out[2 * k] += s->gain * pcm[i];
		out[2 * k + 1] += s->gain * pcm[i];
	}
	if (i >= length) atomic_store(&s->state, GEHOER_FREE);
}

// gehoer_track_run is the processor: samples has two to a frame.
static void gehoer_track_run(void *samples, unsigned frames) {
	long long from = atomic_load(&gehoer_mixed_to);
	// told before anything is begun: what is asked for after a look at
	// it can then never have been missed
	atomic_store(&gehoer_mixed_to, from + frames);
	gehoer_clock_mixed(from, frames, gehoer_rate);
	for (int i = 0; i < GEHOER_SLOTS; i++)
		gehoer_slot_run(&gehoer_slots[i], samples, from, frames);
}

// gehoer_track_start hangs the track on the mixer, which mixes at rate.
void gehoer_track_start(int rate) {
	gehoer_rate = rate;
	AttachAudioMixedProcessor(gehoer_track_run);
}

long long gehoer_track_mixed(void) { return atomic_load(&gehoer_mixed_to); }

// gehoer_track_sample takes n samples at a rate, and gives the sound's
// number; -1 when there is no room.
int gehoer_track_sample(const short *pcm, int n, int rate) {
	if (gehoer_samples_n == GEHOER_SAMPLES || n < 2) return -1;
	int frames = (int)((long long)n * gehoer_rate / rate);
	float *out = malloc(frames * sizeof *out);
	if (!out) return -1;
	for (int i = 0; i < frames; i++) {
		double at = (double)i * rate / gehoer_rate;
		int k = (int)at;
		if (k > n - 2) k = n - 2;
		out[i] = (float)((pcm[k] + (at - k) * (pcm[k + 1] - pcm[k])) /
			32768);
	}
	gehoer_samples[gehoer_samples_n].pcm = out;
	gehoer_samples[gehoer_samples_n].frames = frames;
	return gehoer_samples_n++;
}

// gehoer_track_put has a sound begin on frame at; 0 when all slots are
// taken.
int gehoer_track_put(int sample, long long at, float gain) {
	for (int i = 0; i < GEHOER_SLOTS; i++) {
		struct gehoer_slot *s = &gehoer_slots[i];
		if (atomic_load(&s->state) != GEHOER_FREE) continue;
		s->sample = sample;
		s->at = at;
		s->gain = gain;
		atomic_store(&s->state, GEHOER_READY); // now the mixer sees it
		return 1;
	}
	return 0;
}

// gehoer_track_cancel takes away all that has not begun.
void gehoer_track_cancel(void) {
	for (int i = 0; i < GEHOER_SLOTS; i++) {
		int ready = GEHOER_READY;
		atomic_compare_exchange_strong(&gehoer_slots[i].state, &ready,
			GEHOER_FREE);
	}
}
