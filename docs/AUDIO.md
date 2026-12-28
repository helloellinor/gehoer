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

- `stream_opened`: a stream was opened, at the start (`"opened":"start"`),
  by miniaudio when the output changed (`"reroute"`), or since there was
  no sound when the player came back (`"resume"`).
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
- `sound`: a tone, a word or a click was started. `output_ms` is from
  then till it is heard, as AAudio reckons it; `tap_ms` from the finger
  touching the glass, for the first sound after a tap. The headphones'
  own delay is in them only when they tell the phone of it, so compare
  two builds on the same output, and not one output with another.
- `resume`: three seconds after the player came back to the game: whether
  the sound runs again.

## How the stream is set up

`cmd/patchraylib/changes.go` has each change to raylib-go and why:

- The performance mode is NONE. LOW_LATENCY gives a small buffer, and
  over Bluetooth it was run dry some nine times a minute (2cc50c7).
- Android chooses how much a callback asks for, and the game mixes just
  that. miniaudio had set 960 frames, and mixed the next 960 ahead.
- Opened again when the output changes, the stream asks for the same
  buffer as at the start: 60 ms (three periods of 20).

The debug build can ask for the other mode, with all else as it is:

    scripts/audio-test.sh corrections <name> low_latency

What comes of the wish is Android's to say: `mode`, `buffer` and
`capacity` in the log are what it gave.

## The clock Rytme goes by

Rytme has one clock: the seconds of sound mixed. `internal/sound/track.h`
hangs on the end of raylib's mixer and counts every frame that goes by. The
clicks, the drums and the claps are asked for a while ahead, each with the
frame it is to begin on, so neither the picture's frames nor the mixer's
pieces can move them.

What is mixed is heard later, by the output's delay. The platform tells how
much (`internal/sound/clock.h`), five times a second, and the middle one of
nine answers is taken (`clock.go`):

- **Android**: `AAudioStream_getTimestamp`, the whole way to the output.
- **Mac**: CoreAudio's latency of the device and of the stream, its safety
  offset and its buffer.
- **The browser**: `getOutputTimestamp` or `outputLatency`. Safari has the
  second from 18.4; before that the headphones' delay is not known.
- Elsewhere, and till the platform answers: a guess, 50 ms.

A stroke is judged by when the finger or key went down
(`control.Tap.When`, `control.DownAt`), against when the beat was heard.
The picture is drawn by what is heard too. When the output changes in the
middle of a bar, the bar is begun again and not counted as wrong.

The player's own stroke claps only where that is heard within 80 ms. On a
slower output it would come as a beat of its own and pull the hand early,
so there the phone gives a tick instead (`strokeSounds` in
`internal/rhythm/time.go`).

After each bar the log says how the two agree, in every build:

    adb logcat -d | grep "GEHOER: rhythm"
    strokes +6 ms off, 6 of them, output 174 ms late (told)

`guessed` means that the platform did not tell. Strokes that are far to the
same side, bar after bar, on one output and not on another, mean that what
it told is wrong: some Bluetooth headphones keep their own part to
themselves.

The phone's log is soon written over. So the app also keeps the last twenty
bars in a file of its own, which adb can read at any time, with the app
closed too:

    adb shell cat /sdcard/Android/data/no.gehoer/files/rhythm.json

Each has when it was played, on which output, the delay and whether it was
told, how far off each stroke was, and the underruns of the stream since it
was opened (`cmd/gehoer/results.go`). The Mac keeps the same, but for the
underruns, which it does not tell (-1):

    cat ~/Library/Application\ Support/gehoer/measured/rhythm.json

The file is written on a thread of its own, stays where it was written, and
is no part of what is saved. Only a trial writes one, a build from another
branch than main.

## Stopping a sound

A sound cut off in the middle of a wave clicks, and a volume turned down
once a frame goes in steps, which a slow frame makes larger. So
`Player.Stop` (60 ms) and the voice's `Hush` (5 ms) let the sound down
sample by sample in raylib's mixer: `internal/sound/fade.h`, on every
platform. The drawing thread only starts the fade, and puts it away when
it is done.

## Coming back to the game

While the player is away Android may freeze the app. If the output is
changed then, the stream can be dead when the player comes back, without
miniaudio being told. So the game listens for the callbacks for a second
after each return (`cmd/patchraylib/native/resume.h`, on a thread of its
own). 300 ms with none, and the stream is closed and opened again, three
times at the most. Only one thread at a time may do that, miniaudio's or
this one, and miniaudio leaves alone a stream opened since the fault it
was told of.

## The tests

They need the audio debug build on the phone, and sound aloud there.

    scripts/audio-test.sh corrections <name>

has the game ask a hundred questions, a chord, an interval and a scale by
turns, answer them wrong and play each correction to its end, with the
voice. The questions are the same each time, and only their roots are
drawn. It takes some 25 minutes. The log is kept in
`build/audio-test/<name>.log`, and `cmd/audioreport` counts the underruns
within the corrections:

    go run ./cmd/audioreport build/audio-test/*.log

Run it with the build as it was before a change, and with the change, on
the same output, at the same volume, with the screen on. **If the build
from before shows no underrun, the test proves nothing.** The aim is none
at all, on the speaker, wired and over Bluetooth. An underrun is a gap for
certain; that the gaps are what is heard as crackle, only an ear can
tell. Note the time when it crackles, and look for it in the log.

    scripts/audio-test.sh taps <name> <x> <y>

taps the same place fifty times, a key of the piano or the rhythm's pad,
and gives the time from tap to sound.

    scripts/audio-test.sh resume <name> <from> <to>

starts with the sound on one output, leaves the game till Android freezes
it, has you change the output, and comes back. A tone must be heard
within a second, on the new output, from one stream. The changes to try:

    bluetooth speaker      speaker bluetooth
    wired speaker          speaker wired
    usb speaker            speaker usb
    speaker speaker        bluetooth bluetooth

CI plays the hundred corrections too, on a clock of its own and with no
sound, so that the test is known to reach its end
(`TestHundredCorrections`). What only a phone has, AAudio, it cannot
test.
