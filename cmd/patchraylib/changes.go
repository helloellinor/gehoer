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
