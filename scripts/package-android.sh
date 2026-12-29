#!/bin/sh
# Builds Gehør as an APK for Android (arm64) and installs it on the phone
# through adb.
set -e
cd "$(dirname "$0")/.."
# the licensed fonts, or stop
. scripts/fetch-fonts.sh
# the baked metal (internal/bake), built into the app with
# the rest of assets/: not in git, made by bake-assets.sh
. scripts/baked.sh
baked_whole || exit 1
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
NDK=$(ls -d "$SDK"/ndk/* | sort -V | tail -1)
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
PLATFORM=$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)
OUT=build/android
rm -rf "$OUT" && mkdir -p "$OUT/lib/arm64-v8a"

# each build a higher version, with the commit beside it. The app asks
# the site for the newest (versjon.txt, publish-test.sh) and offers it;
# the settings show it
. scripts/stamp.sh
# publish-test.sh reads it, to tell when the app is an older one
[ -n "$COMMIT" ] || { echo "No commit here to build from." >&2; exit 1; }

# the app, and in place of it, with GEHOER_AUDIO_DEBUG=1, the audio debug
# build (docs/AUDIO.md): an app of its own beside the player's, with its
# own progress, so that a test never answers in the player's name
APK=build/Gehoer.apk
MANIFEST=android/AndroidManifest.xml
RENAME=
[ -z "$GEHOER_AUDIO_DEBUG" ] || {
	APK=build/Gehoer-audiodebug.apk
	MANIFEST=$OUT/AndroidManifest.xml
	RENAME="--rename-manifest-package no.gehoer.audiodebug"
	# and with a link of its own, or it could take the player's sign-in
	sed -e 's/android:label="[^"]*"/android:label="Audio debug"/' \
		-e 's/android:scheme="no.gehoer"/android:scheme="no.gehoer.audiodebug"/' \
		android/AndroidManifest.xml > "$MANIFEST"
}

# the site the app asks for newer versions: GEHOER_DOMAIN, or else its
# line in .env (untracked; as .env.example). Without it the app
# asks none
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
. scripts/accounts.sh

# raylib-go patched for Android; cmd/gehoer/main_android.go reads the
# window through its android_native_app_glue.h
. scripts/raylib-android.sh
CGO_CFLAGS="$ANDROID_CFLAGS" \
GOFLAGS="$GOFLAGS -buildvcs=false" \
CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
CC="$NDK/toolchains/llvm/prebuilt/darwin-x86_64/bin/aarch64-linux-android30-clang" \
	go build -tags "$ANDROID_TAGS" -buildmode=c-shared \
	-ldflags="-s -w $STAMP -extldflags=-Wl,-soname,libgehoer.so" \
	-o "$OUT/lib/arm64-v8a/libgehoer.so" ./cmd/gehoer
rm -f "$OUT/lib/arm64-v8a/libgehoer.h"
# Go reads the pictures straight from assets/: a bake begun meanwhile
# may have been read half done
[ ! -f "$BAKING" ] || {
	echo "The pictures were baked during the build. When that is done," \
		"run: \"$(pwd -P)/scripts/package-android.sh\"" >&2
	exit 1
}

"$BT/aapt2" compile --dir android/res -o "$OUT/res.zip"
# the small Java activity (immersive mode), compiled to classes.dex
mkdir -p "$OUT/classes" "$OUT/java"
# a trial (GEHOER_TRIAL, set by cmd/try) asks none: what is out there may
# lack what is being tried
[ -z "$GEHOER_TRIAL" ] || GEHOER_DOMAIN=
[ -n "$GEHOER_DOMAIN$GEHOER_TRIAL" ] ||
	echo "No domain (GEHOER_DOMAIN, .env): the app will not ask" \
		"for newer versions." >&2
S=
[ -z "$GEHOER_DOMAIN" ] ||
	S="s|DOMAIN = \".*\";|DOMAIN = \"$GEHOER_DOMAIN\";|"
for f in android/java/no/gehoer/*.java; do
	sed "$S" "$f" > "$OUT/java/$(basename "$f")"
done
javac -source 11 -target 11 -nowarn -cp "$PLATFORM/android.jar" \
	-d "$OUT/classes" "$OUT"/java/*.java
"$BT/d8" --min-api 30 --lib "$PLATFORM/android.jar" --output "$OUT" $(find "$OUT/classes" -name '*.class')
"$BT/aapt2" link -o "$OUT/base.apk" -I "$PLATFORM/android.jar" \
	--version-code "$V" --version-name "1.0.$V" --replace-version \
	$RENAME --manifest "$MANIFEST" "$OUT/res.zip"
(cd "$OUT" && zip -qr base.apk lib classes.dex)
"$BT/zipalign" -f -P 16 4 "$OUT/base.apk" "$OUT/aligned.apk"
"$BT/apksigner" sign --ks "$HOME/.android/debug.keystore" --ks-pass pass:android \
	--out "$APK" "$OUT/aligned.apk"
# GEHOER_NO_INSTALL=1: built only, to be fetched from the site
[ -n "$GEHOER_NO_INSTALL" ] || "$SDK/platform-tools/adb" install -r "$APK"
