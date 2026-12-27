# raylib-go as the Android builds have it, for the scripts that build for
# Android (`. scripts/raylib-android.sh`, from the repository's root,
# before GOOS is set). It makes the patched copy (cmd/patchraylib), and
# sets what go build is to be given besides:
#
#	RAYLIB		the copy's folder
#	ANDROID_CFLAGS	for CGO_CFLAGS
#	ANDROID_TAGS	for -tags
#	GOFLAGS		has go build take the copy
#
# GEHOER_AUDIO_DEBUG=1: the audio debug build, with the readout of
# underruns and the scripted test (docs/AUDIO.md). Never for players.
go run ./cmd/patchraylib
RAYLIB=$PWD/build/raylib-android
ANDROID_CFLAGS="-I$RAYLIB/external/android/native_app_glue"
# a larger audio period: with the 10 ms default the phone runs dry and
# tones go missing
PERIOD=MA_DEFAULT_PERIOD_SIZE_IN_MILLISECONDS_LOW_LATENCY
ANDROID_CFLAGS="$ANDROID_CFLAGS -D$PERIOD=20"
ANDROID_TAGS=
if [ -n "$GEHOER_AUDIO_DEBUG" ]; then
	ANDROID_CFLAGS="$ANDROID_CFLAGS -DGEHOER_AUDIO_DEBUG"
	ANDROID_TAGS=audiodebug
fi
export GOFLAGS="$GOFLAGS -modfile=build/android.mod"
