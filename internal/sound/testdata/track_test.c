// Tries track.h without raylib and without sound (track_test.go builds and
// runs it). The mixer is this file: it asks for pieces of many sizes, and
// what comes back shows on which frame each sound began.

#include <stdio.h>
#include <string.h>
#include "../track.h"

static void (*processor)(void *samples, unsigned frames);
void AttachAudioMixedProcessor(void (*f)(void *samples, unsigned frames)) {
	processor = f;
}

#define CHECK(ok) \
	if (!(ok)) return printf("line %d: " #ok "\n", __LINE__), 1

enum { ALL = 96000 };
static float out[2 * ALL];
static long long start; // the track's frame that out begins on

// mix has the mixer go on by so many frames, in pieces.
static void mix(int frames, int piece) {
	memset(out, 0, sizeof out);
	start = gehoer_track_mixed();
	for (int at = 0; at < frames; at += piece) {
		int n = frames - at < piece ? frames - at : piece;
		processor(out + 2 * at, n);
	}
}

// first is the first frame of out that is not silent, from frame i on.
static int first(int i) {
	while (i < ALL && out[2 * i] == 0) i++;
	return i;
}

int main(void) {
	gehoer_track_start(48000);
	CHECK(processor);
	short knock[441]; // 10 ms at 44 100: 480 frames of the mixer's
	for (int i = 0; i < 441; i++) knock[i] = 16384;
	int k = gehoer_track_sample(knock, 441, 44100);
	CHECK(k == 0);

	// four sounds, each on its own frame, whole, and as strong as asked
	int pieces[] = {1, 128, 441, 480, 1920, 6144};
	int at[] = {0, 1001, 24000, 47999};
	for (int p = 0; p < 6; p++) {
		long long from = gehoer_track_mixed();
		for (int i = 0; i < 4; i++)
			CHECK(gehoer_track_put(k, from + at[i], 0.5f));
		mix(ALL, pieces[p]);
		for (int i = 0, f = 0; i < 4; i++) {
			f = first(f);
			CHECK(f == at[i]);
			for (int j = 0; j < 480; j++, f++) {
				CHECK(out[2 * f] == 0.25f);
				CHECK(out[2 * f + 1] == 0.25f);
			}
			CHECK(out[2 * f] == 0);
		}
		CHECK(first(at[3] + 480) == ALL);
	}

	// two at once add up
	long long from = gehoer_track_mixed();
	gehoer_track_put(k, from + 5, 0.5f);
	gehoer_track_put(k, from + 5, 0.25f);
	mix(1000, 256);
	CHECK(out[10] == 0.375f);

	// a little late begins at once, very late is left out
	gehoer_track_put(k, gehoer_track_mixed() - 100, 1);
	mix(1000, 256);
	CHECK(first(0) == 0 && out[2 * 479] != 0);
	gehoer_track_put(k, gehoer_track_mixed() - 48000, 1);
	mix(1000, 256);
	CHECK(first(0) == ALL);

	// cancelled, what has begun rings out, and the rest never comes
	from = gehoer_track_mixed();
	gehoer_track_put(k, from + 100, 1);
	gehoer_track_put(k, from + 2000, 1);
	mix(256, 256);
	gehoer_track_cancel();
	mix(4000, 256);
	CHECK(first(0) == 0 && first(480 - 156) == ALL);

	// there is an end to the slots, and they come back
	for (int i = 0; i < GEHOER_SLOTS; i++)
		CHECK(gehoer_track_put(k, gehoer_track_mixed(), 1));
	CHECK(!gehoer_track_put(k, 0, 1));
	mix(1000, 256);
	CHECK(gehoer_track_put(k, 0, 1));
	return 0;
}
