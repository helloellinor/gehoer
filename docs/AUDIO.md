# Sound on Android: finding what crackles

The game's sound goes from raylib's mixer through miniaudio to AAudio,
Android's own. AAudio asks for more sound a little at a time, in a
callback. When the answer comes too late the stream runs dry, an
**underrun**, and there is a gap in the sound. AAudio counts them.

## The audio debug build

    GEHOER_AUDIO_DEBUG=1 GEHOER_NO_INSTALL=1 scripts/package-android.sh

makes `build/Gehoer-audiodebug.apk`. It is an app of its own, «Audio
debug» (`no.gehoer.audiodebug`), beside the player's Gehør and with its
own progress. Everything told of here is built into it alone.

It writes to the phone's log, one line of JSON for each event:

    adb logcat -v epoch -s GehoerAudio

- `stream_opened`: a stream was opened, at the start (`"opened":"start"`)
  or by miniaudio when the output changed (`"reroute"`).
- `correction_start` and `correction_end`: the difference played after a
  wrong answer begins, and has rung out. `whole` is false when it was cut
  short.

Each has what AAudio says of the stream just then:

    underruns         getXRunCount, counted anew for each stream
    buffer            frames kept filled
    capacity          the most frames there is room for
    callback          frames each callback was set to ask for; 0: free
    largest_callback  the most frames one has asked for
    burst             frames the phone takes at a time
    mode              low_latency, none or power_saving
    output            speaker, wired, usb or bluetooth
    beats             callbacks since the start
