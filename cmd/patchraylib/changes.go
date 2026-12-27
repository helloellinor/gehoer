package main

// change is one changed place: the file in raylib-go, what stands there,
// what the game needs, and why.
type change struct {
	file, from, to, why string
}

const (
	raudio    = "raudio.c"
	miniaudio = "external/miniaudio.h" // 0.11.21
)

// changes are all there are. What a line of from leaves out of a long
// line in the file stands as it is.
var changes = []change{{
	why:  "native/stream.h, which the changes below call",
	file: raudio,
	from: "#define MINIAUDIO_IMPLEMENTATION\n",
	to: "#include \"gehoer_stream.h\" // gehoer\n" +
		"#define MINIAUDIO_IMPLEMENTATION\n",
}, {
	why:  "the readout: which frame raylib has mixed to",
	file: raudio,
	from: `        processor->process(pFramesOut, frameCount);
        processor = processor->next;
    }
`,
	to: `        processor->process(pFramesOut, frameCount);
        processor = processor->next;
    }
    gehoer_mixed(frameCount); // gehoer
`,
}, {
	why:  "the readout itself, which reads raudio.c's own AUDIO",
	file: raudio,
	from: "#endif      // SUPPORT_MODULE_RAUDIO",
	to: "#include \"gehoer_readout.h\" // gehoer\n" +
		"#endif      // SUPPORT_MODULE_RAUDIO",
}, {
	why:  "the readout: each callback, and what is mixed but not given",
	file: miniaudio,
	from: "    ma_device_handle_backend_data_callback" +
		"(pDevice, pAudioData, NULL, frameCount);\n",
	to: "    ma_device_handle_backend_data_callback" +
		"(pDevice, pAudioData, NULL, frameCount);\n" +
		"    gehoer_given(frameCount, " +
		"pDevice->playback.intermediaryBufferLen); /* gehoer */\n",
}, {
	why:  "the readout: each stream opened (the game only plays)",
	file: miniaudio,
	from: `    *ppStream = pStream;

    return MA_SUCCESS;
}

static ma_result ma_device_init__aaudio(`,
	to: `    *ppStream = pStream;
    gehoer_opened(); /* gehoer */

    return MA_SUCCESS;
}

static ma_result ma_device_init__aaudio(`,
}, {
	why: "mixed as Android asks, and no more: with no set callback " +
		"size (below) miniaudio takes the whole buffer for one " +
		"callback, and would mix that much at once, and ahead",
	file: raudio,
	from: "    config.pUserData = NULL;\n",
	to: "    config.pUserData = NULL;\n" +
		"    config.noFixedSizedCallback = true; // gehoer\n",
}, {
	why: "no set callback size: AAudio.h wants one under half the " +
		"buffer's capacity, and ours, 960 frames, was more than all " +
		"of the 512 a phone gave over Bluetooth. Left alone, Android " +
		"asks for what suits the output",
	file: miniaudio,
	from: "((MA_PFN_AAudioStreamBuilder_setFramesPerDataCallback)" +
		"pContext->aaudio." +
		"AAudioStreamBuilder_setFramesPerDataCallback)" +
		"(pBuilder, bufferCapacityInFrames / " +
		"pDescriptor->periodCount);",
	to: "/* gehoer: the frames per callback are Android's to choose */",
}, {
	why: "performance mode NONE: a larger buffer, that is not run dry " +
		"by a thread woken late, for some delay",
	file: miniaudio,
	from: "(pConfig->performanceProfile == " +
		"ma_performance_profile_low_latency) ? " +
		"MA_AAUDIO_PERFORMANCE_MODE_LOW_LATENCY",
	to: "gehoer_low_latency() /* gehoer */ ? " +
		"MA_AAUDIO_PERFORMANCE_MODE_LOW_LATENCY",
}, {
	why: "opened again, the stream asks for as much buffer as it did " +
		"at first: three periods, and not one",
	file: miniaudio,
	from: "        deviceConfig.periods                        = 1;\n",
	to: "        deviceConfig.periods                        = " +
		"MA_DEFAULT_PERIODS; /* gehoer */\n",
}, {
	why: "and of the same length: the period the last output came to " +
		"have is not the next one's",
	file: miniaudio,
	from: "deviceConfig.periodSizeInFrames = " +
		"pDevice->playback.internalPeriodSizeInFrames;",
	to: "deviceConfig.periodSizeInFrames = 0; " +
		"/* gehoer: the default, as at the start */",
}, {
	why:  "that default is looked for here, which was left unset",
	file: miniaudio,
	from: "            descriptorPlayback.periodSizeInFrames = " +
		"deviceConfig.periodSizeInFrames;\n",
	to: "            descriptorPlayback.periodSizeInFrames = " +
		"deviceConfig.periodSizeInFrames;\n" +
		"            descriptorPlayback.periodSizeInMilliseconds = " +
		"0; /* gehoer */\n",
}, {
	why:  "a stream is not read while it is closed and opened again",
	file: miniaudio,
	from: "    return ma_device_reinit__aaudio(pDevice, " +
		"(ma_device_type)" +
		"pJob->data.device.aaudio.reroute.deviceType);\n",
	to: `    /* gehoer */
    gehoer_begin_reopen(GEHOER_REROUTED);
    ma_result result = ma_device_reinit__aaudio(pDevice, ` +
		`(ma_device_type)` +
		`pJob->data.device.aaudio.reroute.deviceType);
    gehoer_end_reopen();
    return result;
`,
}}
