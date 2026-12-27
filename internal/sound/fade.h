// The fades of a sound being stopped, sample by sample in raylib's mixer.
// The game asks for one from the drawing thread (fade.go); the mixer runs
// it on the thread of the sound. Built with Go everywhere but in the
// browser, where web/wasm/glue.c has it.
//
// It hangs on raylib's processors: a function the mixer gives each piece
// of one sound, to change as it likes. The function is told nothing of
// which sound it is, so there is one function for each of the fades that
// can go on at once. It takes no lock and no memory.

#include <stdatomic.h>

#ifndef RAYLIB_H
// what is needed of raylib.h, which a package beside raylib-go's cannot
// include
typedef struct AudioStream {
	void *buffer, *processor;
	unsigned int sampleRate, sampleSize, channels;
} AudioStream;
typedef void (*AudioCallback)(void *samples, unsigned int frames);
void AttachAudioStreamProcessor(AudioStream s, AudioCallback f);
void DetachAudioStreamProcessor(AudioStream s, AudioCallback f);
#endif

enum { GEHOER_FADES = 64 };

static struct gehoer_fade {
	void *buffer;     // of the sound that fades; NULL when free
	int length, left; // in frames; left is the mixer's while it fades
	atomic_int done;  // faded out: all that follows is silence
} gehoer_fades[GEHOER_FADES];

// gehoer_fade_run lets the samples (two to a frame) down in a straight
// line, on from where the last piece ended.
static void gehoer_fade_run(int i, float *samples, unsigned int frames) {
	struct gehoer_fade *f = &gehoer_fades[i];
	for (unsigned int k = 0; k < frames; k++) {
		if (f->left > 0) f->left--;
		float gain = (float)f->left / f->length;
		samples[2 * k] *= gain;
		samples[2 * k + 1] *= gain;
	}
	if (f->left == 0) atomic_store(&f->done, 1);
}

// the functions, 8 times 8, and the list of them
#define GEHOER_EIGHT(X, a) \
	X(a, 0) X(a, 1) X(a, 2) X(a, 3) X(a, 4) X(a, 5) X(a, 6) X(a, 7)
#define GEHOER_ALL(X) \
	GEHOER_EIGHT(X, 0) GEHOER_EIGHT(X, 1) GEHOER_EIGHT(X, 2) \
	GEHOER_EIGHT(X, 3) GEHOER_EIGHT(X, 4) GEHOER_EIGHT(X, 5) \
	GEHOER_EIGHT(X, 6) GEHOER_EIGHT(X, 7)
#define GEHOER_FUNCTION(a, b) \
	static void gehoer_fade_##a##b(void *samples, unsigned int frames) { \
		gehoer_fade_run(8 * a + b, samples, frames); \
	}
#define GEHOER_NAME(a, b) gehoer_fade_##a##b,
GEHOER_ALL(GEHOER_FUNCTION)
static const AudioCallback gehoer_fade_functions[GEHOER_FADES] = {
	GEHOER_ALL(GEHOER_NAME)
};

// gehoer_fade_start fades out the sound with this buffer in so many
// frames, one at least. It gives the fade's number, or -1 when all are
// taken.
int gehoer_fade_start(void *buffer, int frames) {
	for (int i = 0; i < GEHOER_FADES; i++) {
		struct gehoer_fade *f = &gehoer_fades[i];
		if (f->buffer) continue;
		f->buffer = buffer;
		f->length = f->left = frames;
		atomic_store(&f->done, 0);
		AudioStream s = {0};
		s.buffer = buffer;
		// raylib's lock in here shows the mixer all that is set above
		AttachAudioStreamProcessor(s, gehoer_fade_functions[i]);
		return i;
	}
	return -1;
}

int gehoer_fade_done(int i) { return atomic_load(&gehoer_fades[i].done); }

// gehoer_fade_end takes the fade off its sound, which must be stopped: a
// sound still going would be back at its full strength.
void gehoer_fade_end(int i) {
	AudioStream s = {0};
	s.buffer = gehoer_fades[i].buffer;
	DetachAudioStreamProcessor(s, gehoer_fade_functions[i]);
	gehoer_fades[i].buffer = 0;
}
