package main

// change is one changed place: the file in raylib-go, what stands there,
// what the game needs, and why.
type change struct {
	file, from, to, why string
}

const (
	raudio    = "raudio.c"
	miniaudio = "external/miniaudio.h" // 0.11.21
	android   = "platforms/rcore_android.c"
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
	why:  "which frame raylib has mixed to, for heard.h",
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
	why: "the watch when the player comes back, when a frame is " +
		"heard, and the readout: all need raudio.c's own AUDIO",
	file: raudio,
	from: "#endif      // SUPPORT_MODULE_RAUDIO",
	to: "#include \"gehoer_resume.h\" // gehoer\n" +
		"#include \"gehoer_heard.h\" // gehoer\n" +
		"#include \"gehoer_readout.h\" // gehoer\n" +
		"#endif      // SUPPORT_MODULE_RAUDIO",
}, {
	why: "the sound is not closed while a stream is being opened " +
		"again, on another thread",
	file: raudio,
	from: "        ma_mutex_uninit(&AUDIO.System.lock);\n" +
		"        ma_device_uninit(&AUDIO.System.device);\n",
	to: "        gehoer_closing(); // gehoer\n" +
		"        ma_mutex_uninit(&AUDIO.System.lock);\n" +
		"        ma_device_uninit(&AUDIO.System.device);\n",
}, {
	why: "each callback is counted, to know that the sound runs; and " +
		"for heard.h, how far the mixing is ahead of the stream",
	file: miniaudio,
	from: "    ma_device_handle_backend_data_callback" +
		"(pDevice, pAudioData, NULL, frameCount);\n",
	to: "    ma_device_handle_backend_data_callback" +
		"(pDevice, pAudioData, NULL, frameCount);\n" +
		"    gehoer_given(frameCount, " +
		"pDevice->playback.intermediaryBufferLen, " +
		"pDevice->sampleRate, " +
		"pDevice->playback.internalSampleRate); /* gehoer */\n",
}, {
	why:  "each stream opened is counted (the game only plays)",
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
	why:  "which stream failed, for the change below",
	file: miniaudio,
	from: "    job = ma_job_init(MA_JOB_TYPE_DEVICE_AAUDIO_REROUTE);\n",
	to: "    gehoer_error(pStream); /* gehoer */\n" +
		"    job = ma_job_init(MA_JOB_TYPE_DEVICE_AAUDIO_REROUTE);\n",
}, {
	why: "one thread at a time closes the stream and opens it again, " +
		"and one that has been opened since it failed is left alone",
	file: miniaudio,
	from: "    return ma_device_reinit__aaudio(pDevice, " +
		"(ma_device_type)" +
		"pJob->data.device.aaudio.reroute.deviceType);\n",
	to: `    /* gehoer */
    if (!gehoer_begin_reroute(&pDevice->aaudio.pStreamPlayback))
        return MA_SUCCESS;
    ma_result result = ma_device_reinit__aaudio(pDevice, ` +
		`(ma_device_type)` +
		`pJob->data.device.aaudio.reroute.deviceType);
    gehoer_unlock();
    return result;
`,
}, {
	why:  "native/display.h, which the changes below call",
	file: android,
	from: "static PlatformData platform = { 0 };   " +
		"// Platform specific data\n",
	to: "static PlatformData platform = { 0 };   " +
		"// Platform specific data\n" +
		"#include \"gehoer_display.h\" // gehoer\n",
}, {
	why: "raylib asked once for a config, with four samples, and did " +
		"not read the answer: gehoer_open asks, and for less where " +
		"there is none",
	file: android,
	from: "    eglChooseConfig(platform.device, framebufferAttribs, " +
		"&platform.config, 1, &numConfigs);\n",
	to: "    (void)numConfigs; // gehoer: gehoer_open, below\n",
}, {
	why:  "gehoer_open makes the context, for each config it tries",
	file: android,
	from: "    platform.context = eglCreateContext(platform.device, " +
		"platform.config, EGL_NO_CONTEXT, contextAttribs);\n" +
		`    if (platform.context == EGL_NO_CONTEXT)
    {
        TRACELOG(LOG_WARNING, "DISPLAY: Failed to create EGL context");
        return -1;
    }
`,
	to: "    // gehoer: gehoer_open, below\n",
}, {
	why:  "and has the window's buffers fit the config",
	file: android,
	from: "    ANativeWindow_setBuffersGeometry(platform.app->window, " +
		"CORE.Window.render.width, CORE.Window.render.height, " +
		"displayFormat);\n",
	to: "    (void)displayFormat; // gehoer: gehoer_open, below\n",
}, {
	why:  "this asked of a config that is not chosen yet",
	file: android,
	from: "    EGLint displayFormat = 0;\n\n" +
		"    // EGL_NATIVE_VISUAL_ID is an attribute of the EGLConfig " +
		"that is guaranteed to be accepted by " +
		"ANativeWindow_setBuffersGeometry()\n" +
		"    // As soon as we picked a EGLConfig, we can safely " +
		"reconfigure the ANativeWindow buffers to match, using " +
		"EGL_NATIVE_VISUAL_ID\n" +
		"    eglGetConfigAttrib(platform.device, platform.config, " +
		"EGL_NATIVE_VISUAL_ID, &displayFormat);\n",
	to: "    EGLint displayFormat = 0; // gehoer: gehoer_open, below\n",
}, {
	why:  "and the surface, and takes both in use",
	file: android,
	from: "    platform.surface = eglCreateWindowSurface(" +
		"platform.device, platform.config, " +
		"platform.app->window, NULL);\n",
	to: "    // gehoer: gehoer_open, below\n",
}, {
	why:  "here",
	file: android,
	from: "    if (eglMakeCurrent(platform.device, platform.surface, " +
		"platform.surface, platform.context) == EGL_FALSE)\n",
	to: "    if (!gehoer_open(framebufferAttribs, contextAttribs)) " +
		"// gehoer\n",
}, {
	why: "without a picture raylib went on to use OpenGL all the same, " +
		"and waited for ever for a window that was ready",
	file: android,
	from: "                    InitGraphicsDevice();\n",
	to: `                    // gehoer
                    if (gehoer_fault[0]) break;
                    if (InitGraphicsDevice() != 0)
                    {
                        gehoer_no_display();
                        break;
                    }
`,
}, {
	why:  "the wait ends when there is none to wait for",
	file: android,
	from: "    while (!CORE.Window.ready)\n",
	to: "    while (!CORE.Window.ready && !gehoer_fault[0]) " +
		"// gehoer\n",
}, {
	why:  "and InitWindow is told",
	file: android,
	from: "CORE.Window.shouldClose = true;\n" +
		"        }\n    }\n\n    return 0;\n",
	to: "CORE.Window.shouldClose = true;\n" +
		"        }\n    }\n\n" +
		"    return CORE.Window.ready ? 0 : -1; // gehoer\n",
}, {
	why:  "so that it does not go on to load what is drawn with",
	file: "rcore.c",
	from: "    InitPlatform();\n",
	to:   "    if (InitPlatform() != 0) return; // gehoer\n",
}, {
	why:  "back in the game, a surface that cannot be had is noticed",
	file: android,
	from: "                    platform.surface = " +
		"eglCreateWindowSurface(platform.device, platform.config, " +
		"app->window, NULL);\n" +
		"                    eglMakeCurrent(platform.device, " +
		"platform.surface, platform.surface, platform.context);\n",
	to: "                    gehoer_reopen(); // gehoer\n",
}, {
	why:  "and so is a graphics driver that has started again",
	file: android,
	from: "    eglSwapBuffers(platform.device, platform.surface);\n",
	to:   "    gehoer_swap(); // gehoer\n",
}}
