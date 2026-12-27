// When what is mixed is heard: what each platform tells of it, for the
// track (track.h) and the clock (clock.go).
//
// gehoer_clock_mixed is told by the mixer of every piece it is about to
// mix. gehoer_clock_zero gives when the track's frame 0 was heard, or would
// have been, in seconds from now: nearly always a time gone by. It gives 0
// when the platform cannot tell.

#include <stdatomic.h>

#if defined(__ANDROID__)

// in raylib's copy for Android (cmd/patchraylib/native/heard.h)
extern int gehoer_audio_heard(double *frame, long long *when);
extern long long gehoer_audio_now(void);
extern long long gehoer_audio_mixed(void);

// raylib's copy counts from when the sound was opened, and the track from
// when it was hung on: so far apart are the two
static atomic_llong gehoer_before_track;

static void gehoer_clock_mixed(long long from, int frames, int rate) {
	(void)frames; (void)rate;
	atomic_store(&gehoer_before_track, gehoer_audio_mixed() - from);
}

int gehoer_clock_zero(int rate, double *since) {
	double frame;
	long long when;
	if (!gehoer_audio_heard(&frame, &when)) return 0;
	frame -= atomic_load(&gehoer_before_track);
	*since = (when - gehoer_audio_now())/1e9 - frame/rate;
	return 1;
}

#elif defined(__APPLE__)

#include <CoreAudio/CoreAudio.h>
#include <time.h>

// when frame 0 was mixed, or would have been, in ns: the callback that
// mixes a frame comes a set time before the frame is heard
static atomic_llong gehoer_mix_zero;

static void gehoer_clock_mixed(long long from, int frames, int rate) {
	static long long last; // the mixer's alone
	long long now = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
	long long piece = frames*1000000000LL/rate;
	// one callback may be mixed in several pieces, one after the other
	// at once: the first of them has the time
	if (now - last > piece/4)
		atomic_store(&gehoer_mix_zero, now - from*1000000000LL/rate);
	last = now;
}

static unsigned gehoer_core(AudioObjectID of, unsigned what, unsigned where) {
	AudioObjectPropertyAddress a = {what, where, 0};
	UInt32 v = 0, n = sizeof v;
	return AudioObjectGetPropertyData(of, &a, 0, NULL, &n, &v) ? 0 : v;
}

// gehoer_core_delay is how long the output now chosen on the Mac takes from
// the callback till the frame is heard, in seconds, as CoreAudio tells it;
// 0 when there is none.
static double gehoer_core_delay(void) {
	const unsigned all = kAudioObjectPropertyScopeGlobal;
	const unsigned out = kAudioObjectPropertyScopeOutput;
	AudioObjectID d = gehoer_core(kAudioObjectSystemObject,
		kAudioHardwarePropertyDefaultOutputDevice, all);
	if (!d) return 0;
	unsigned frames = gehoer_core(d, kAudioDevicePropertyLatency, out) +
		gehoer_core(d, kAudioDevicePropertySafetyOffset, out) +
		gehoer_core(d, kAudioDevicePropertyBufferFrameSize, out);
	AudioObjectPropertyAddress a = {kAudioDevicePropertyStreams, out, 0};
	AudioObjectID streams[8];
	UInt32 n = sizeof streams;
	if (!AudioObjectGetPropertyData(d, &a, 0, NULL, &n, streams) &&
		n >= sizeof streams[0])
		frames += gehoer_core(streams[0], kAudioStreamPropertyLatency,
			all);
	a = (AudioObjectPropertyAddress){
		kAudioDevicePropertyNominalSampleRate, all, 0};
	Float64 rate = 0;
	n = sizeof rate;
	if (AudioObjectGetPropertyData(d, &a, 0, NULL, &n, &rate) ||
		rate <= 0) return 0;
	return frames/rate;
}

int gehoer_clock_zero(int rate, double *since) {
	(void)rate;
	long long zero = atomic_load(&gehoer_mix_zero);
	double delay = zero ? gehoer_core_delay() : 0;
	if (delay == 0) return 0;
	long long now = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
	*since = (zero - now)/1e9 + delay;
	return 1;
}

#elif defined(__EMSCRIPTEN__)

#include <emscripten.h>

// The browser counts its own seconds of sound (currentTime), on the thread
// of the sound as in the page. How far they are ahead of the track's:
static _Atomic double gehoer_before_track;

EM_JS(double, gehoer_context_time, (void), {
	if (typeof currentTime === 'number') return currentTime;
	const d = globalThis.miniaudio?.get_device_by_index(0);
	return d ? d.webaudio.currentTime : -1;
});

static void gehoer_clock_mixed(long long from, int frames, int rate) {
	(void)frames;
	double t = gehoer_context_time();
	if (t >= 0) atomic_store(&gehoer_before_track, t - (double)from/rate);
}

// gehoer_context_zero is when the browser's second 0 of sound was heard, in
// seconds from now; NaN when it cannot tell. There are two ways to ask.
// getOutputTimestamp is the smoother, but only Chrome has the output's
// delay in it; outputLatency is that delay, and Safari has it from 18.4.
// Where the two agree the first is taken, else the second. An older Safari
// has only the first, and the delay of its headphones is not known.
EM_JS(double, gehoer_context_zero, (void), {
	const c = globalThis.miniaudio?.get_device_by_index(0)?.webaudio;
	if (!c || c.state !== 'running') return NaN;
	const now = performance.now()/1000;
	const s = c.getOutputTimestamp?.();
	const stamp = s && s.performanceTime > 0 ?
		s.performanceTime/1000 - s.contextTime - now : NaN;
	const late = c.outputLatency > 0 ?
		c.outputLatency - c.currentTime : NaN;
	if (isNaN(late)) return stamp;
	return Math.abs(stamp - late) < 0.012 ? stamp : late;
});

int gehoer_clock_zero(int rate, double *since) {
	(void)rate;
	double zero = gehoer_context_zero();
	if (zero != zero) return 0;
	*since = zero + atomic_load(&gehoer_before_track);
	return 1;
}

#else

static void gehoer_clock_mixed(long long from, int frames, int rate) {
	(void)from; (void)frames; (void)rate;
}
int gehoer_clock_zero(int rate, double *since) {
	(void)rate; (void)since;
	return 0;
}

#endif
