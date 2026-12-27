// gehoer: the audio debug build's readout of AAudio, for the game
// (internal/sound/readout_android.go). At the end of raudio.c, for only
// there can AUDIO be reached. None of it is built into the app players
// get.

#ifdef GEHOER_AUDIO_DEBUG

#include <dlfcn.h>
#include <time.h>

// gehoer_ask asks AAudio for one number of the stream. miniaudio has not
// looked up all that is asked for here.
static int gehoer_ask(const char *name, ma_AAudioStream *stream) {
	int32_t (*get)(ma_AAudioStream *) = (int32_t (*)(ma_AAudioStream *))
		dlsym(AUDIO.System.context.aaudio.hAAudio, name);
	return get == NULL ? -1 : get(stream);
}

// gehoer_hold gives the stream now open, and keeps it open until
// gehoer_end_reopen. NULL, with nothing held, when there is none, or it
// is just being opened again: the drawing thread asks, and never waits.
static ma_AAudioStream *gehoer_hold(void) {
	if (!AUDIO.System.isReady ||
		AUDIO.System.context.backend != ma_backend_aaudio) return NULL;
	if (pthread_mutex_trylock(&gehoer_lock) != 0) return NULL;
	ma_AAudioStream *stream =
		(ma_AAudioStream *)AUDIO.System.device.aaudio.pStreamPlayback;
	if (stream == NULL) gehoer_end_reopen();
	return stream;
}

// gehoer_audio_readout fills in out, in the order readAudio
// (readout_android.go) reads it, and gives 1; 0 when no stream is there
// to be read.
int gehoer_audio_readout(int *out) {
	ma_AAudioStream *s = gehoer_hold();
	if (s == NULL) return 0;
	*out++ = atomic_load(&gehoer_opens);
	*out++ = gehoer_reason;
	*out++ = gehoer_ask("AAudioStream_getXRunCount", s);
	*out++ = gehoer_ask("AAudioStream_getBufferSizeInFrames", s);
	*out++ = gehoer_ask("AAudioStream_getBufferCapacityInFrames", s);
	*out++ = gehoer_ask("AAudioStream_getFramesPerDataCallback", s);
	*out++ = atomic_load(&gehoer_largest);
	*out++ = gehoer_ask("AAudioStream_getFramesPerBurst", s);
	*out++ = gehoer_ask("AAudioStream_getPerformanceMode", s);
	*out++ = gehoer_ask("AAudioStream_getSampleRate", s);
	*out++ = gehoer_ask("AAudioStream_getState", s);
	*out++ = gehoer_ask("AAudioStream_getDeviceId", s);
	*out++ = atomic_load(&gehoer_beats);
	gehoer_end_reopen();
	return 1;
}

long long gehoer_audio_now(void) {
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec*1000000000LL + t.tv_nsec;
}

// gehoer_audio_due is when the frame raylib mixes next will be heard, on
// gehoer_audio_now's clock; 0 when it is not known. AAudio tells when an
// earlier frame of the stream was heard, and the rest is counted on.
long long gehoer_audio_due(void) {
	long long frame = atomic_load(&gehoer_mixed_frames) +
		atomic_load(&gehoer_ahead);
	ma_AAudioStream *s = gehoer_hold();
	if (s == NULL) return 0;
	frame -= atomic_load(&gehoer_first);
	int rate = gehoer_ask("AAudioStream_getSampleRate", s);
	int32_t (*heard)(ma_AAudioStream *, clockid_t, int64_t *, int64_t *) =
		(int32_t (*)(ma_AAudioStream *, clockid_t, int64_t *,
			int64_t *))dlsym(AUDIO.System.context.aaudio.hAAudio,
			"AAudioStream_getTimestamp");
	int64_t at = 0, when = 0;
	long long due = 0;
	// resampled, raylib's frames and the stream's are not the same
	if (heard != NULL && rate == (int)AUDIO.System.device.sampleRate &&
		heard(s, CLOCK_MONOTONIC, &at, &when) == 0)
		due = when + (frame - at)*1000000000LL/rate;
	gehoer_end_reopen();
	return due;
}

int gehoer_audio_opens(void) { return atomic_load(&gehoer_opens); }
int gehoer_audio_beats(void) { return atomic_load(&gehoer_beats); }

#endif
