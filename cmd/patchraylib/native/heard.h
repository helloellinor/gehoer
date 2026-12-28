// gehoer: which frame of raylib's is heard, and when. At the end of
// raudio.c, for only there can AUDIO be reached; before gehoer_readout.h.
//
// AAudio tells when a frame it was given a while ago reached the output,
// the phone's whole delay with it. Over Bluetooth the last part, inside the
// headphones, is what they have told the phone.

#include <dlfcn.h>
#include <math.h>

// gehoer_ask asks AAudio for one number of the stream. miniaudio has not
// looked up all that is asked for here.
static int gehoer_ask(const char *name, ma_AAudioStream *stream) {
	int32_t (*get)(ma_AAudioStream *) = (int32_t (*)(ma_AAudioStream *))
		dlsym(AUDIO.System.context.aaudio.hAAudio, name);
	return get == NULL ? -1 : get(stream);
}

// gehoer_hold gives the stream now open, and keeps it open until
// gehoer_unlock. NULL, with nothing held, when there is none, or it
// is just being opened again: the drawing thread asks, and never waits.
static ma_AAudioStream *gehoer_hold(void) {
	if (!AUDIO.System.isReady ||
		AUDIO.System.context.backend != ma_backend_aaudio) return NULL;
	if (pthread_mutex_trylock(&gehoer_lock) != 0) return NULL;
	ma_AAudioStream *stream =
		(ma_AAudioStream *)AUDIO.System.device.aaudio.pStreamPlayback;
	if (stream == NULL) gehoer_unlock();
	return stream;
}

long long gehoer_audio_now(void) { return gehoer_now(); }
long long gehoer_audio_mixed(void) {
	return atomic_load(&gehoer_mixed_frames);
}

// gehoer_audio_heard gives a frame, as raylib counts them, and the moment
// it was heard, or will be, on gehoer_audio_now's clock. It gives 0 when
// AAudio cannot tell, as just after a stream is opened.
int gehoer_audio_heard(double *frame, long long *when) {
	ma_AAudioStream *s = gehoer_hold();
	if (s == NULL) return 0;
	int32_t (*heard)(ma_AAudioStream *, clockid_t, int64_t *, int64_t *) =
		(int32_t (*)(ma_AAudioStream *, clockid_t, int64_t *,
			int64_t *))dlsym(AUDIO.System.context.aaudio.hAAudio,
			"AAudioStream_getTimestamp");
	int64_t at = 0, ns = 0;
	int ok = heard != NULL && atomic_load(&gehoer_stream_given) > 0 &&
		heard(s, CLOCK_MONOTONIC, &at, &ns) == 0;
	if (ok) {
		// the stream's frames and raylib's are not the same when the
		// output has another rate than the game was started on
		double rate = AUDIO.System.device.sampleRate;
		double out = AUDIO.System.device.playback.internalSampleRate;
		*frame = (at/out + atomic_load(&gehoer_lead)/1e9)*rate;
		*when = ns;
	}
	gehoer_unlock();
	return ok;
}

// gehoer_audio_output tells of the stream open now: how many times it has
// run dry, which output it plays on (the id AudioDeviceInfo has), and how
// many streams have been opened. It gives 0 when there is none.
int gehoer_audio_output(int *underruns, int *device, int *opened) {
	ma_AAudioStream *s = gehoer_hold();
	if (s == NULL) return 0;
	*underruns = gehoer_ask("AAudioStream_getXRunCount", s);
	*device = gehoer_ask("AAudioStream_getDeviceId", s);
	*opened = atomic_load(&gehoer_opens);
	gehoer_unlock();
	return 1;
}
