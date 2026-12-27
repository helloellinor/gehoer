// Tries fade.h without raylib and without sound (fade_test.go builds and
// runs it). The two functions of raylib's it calls are stood in for here,
// and the mixer is this file: it gives the fade pieces of a sound that is
// 1 all through, so what comes back is the fade itself.

#include <math.h>
#include <stdio.h>
#include "../fade.h"

static AudioCallback attached;
static void *attached_to;

void AttachAudioStreamProcessor(AudioStream s, AudioCallback f) {
	attached = f;
	attached_to = s.buffer;
}
void DetachAudioStreamProcessor(AudioStream s, AudioCallback f) {
	if (attached == f && attached_to == s.buffer) attached = 0;
}

#define CHECK(ok) \
	if (!(ok)) return printf("line %d: " #ok "\n", __LINE__), 1

// one fade of so many frames, given in pieces of so many
static int fades(int frames, int piece) {
	char sound;
	int i = gehoer_fade_start(&sound, frames);
	CHECK(i == 0 && attached && attached_to == &sound);
	CHECK(!gehoer_fade_done(i));
	float before = 1;
	int at = 0;
	while (at < frames + 2 * piece) {
		float s[2 * 1024];
		for (int k = 0; k < 2 * piece; k++) s[k] = 1;
		attached(s, piece);
		for (int k = 0; k < piece; k++, at++) {
			CHECK(s[2 * k] == s[2 * k + 1]);
			// never up, and never down by more than one step,
			// also from the last of one piece to the next
			CHECK(s[2 * k] <= before);
			CHECK(before - s[2 * k] <= 1.0f / frames + 1e-6f);
			before = s[2 * k];
			CHECK((before == 0) == (at >= frames - 1));
		}
		CHECK(gehoer_fade_done(i) == (at >= frames));
	}
	gehoer_fade_end(i);
	CHECK(!attached);
	return 0;
}

int main(void) {
	int frames[] = {1, 240, 2646, 2880}; // hushTime and fadeTime, and 1
	int pieces[] = {1, 96, 441, 512, 960};
	for (int a = 0; a < 4; a++)
		for (int b = 0; b < 5; b++)
			if (fades(frames[a], pieces[b])) return 1;

	// each of the fades has a function of its own, then there are no more
	char sounds[GEHOER_FADES + 1];
	for (int i = 0; i < GEHOER_FADES; i++) {
		CHECK(gehoer_fade_start(&sounds[i], 10 + i) == i);
		float s[2] = {1, 1};
		attached(s, 1);
		CHECK(gehoer_fades[i].left == 9 + i);
	}
	CHECK(gehoer_fade_start(&sounds[GEHOER_FADES], 10) == -1);
	gehoer_fade_end(7);
	CHECK(gehoer_fade_start(&sounds[GEHOER_FADES], 10) == 7);
	return 0;
}
