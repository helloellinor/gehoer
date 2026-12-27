// gehoer: the audio debug build's readout of AAudio, for the game
// (internal/sound/readout_android.go). At the end of raudio.c, for only
// there can AUDIO be reached. None of it is built into the app players
// get.

#ifdef GEHOER_AUDIO_DEBUG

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
	gehoer_unlock();
	return 1;
}

// gehoer_audio_due is when the frame raylib mixes next will be heard, on
// gehoer_audio_now's clock; 0 when it is not known. AAudio tells when an
// earlier frame was heard (heard.h), and the rest is counted on.
long long gehoer_audio_due(void) {
	double frame = 0;
	long long when = 0;
	if (!gehoer_audio_heard(&frame, &when)) return 0;
	return when + (long long)((gehoer_audio_mixed() - frame)*1e9/
		AUDIO.System.device.sampleRate);
}

int gehoer_audio_opens(void) { return atomic_load(&gehoer_opens); }
int gehoer_audio_beats(void) { return atomic_load(&gehoer_beats); }

#endif
