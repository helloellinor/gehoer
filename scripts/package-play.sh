#!/bin/sh
# Builds Gehør as an Android App Bundle (AAB) for the Play Store, signed
# with the upload key.
# Raise versionCode in android/AndroidManifest.xml before each release.
set -e
cd "$(dirname "$0")/.."
# the licensed fonts, or stop
. scripts/fetch-fonts.sh
# the baked pictures (internal/bake), built into the app with the rest of
# assets/: not in git, made by bake-assets.sh
. scripts/baked.sh
baked_whole || exit 1
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
NDK=$(ls -d "$SDK"/ndk/* | sort -V | tail -1)
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
PLATFORM=$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)
KEY=${GEHOER_KEY:-$HOME/.gehoer-release}
OUT=build/play
rm -rf "$OUT" && mkdir -p "$OUT/lib/arm64-v8a"

RAYLIB=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
CGO_CFLAGS="-I$RAYLIB/external/android/native_app_glue -DMA_DEFAULT_PERIOD_SIZE_IN_MILLISECONDS_LOW_LATENCY=20" \
CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
CC="$NDK/toolchains/llvm/prebuilt/darwin-x86_64/bin/aarch64-linux-android30-clang" \
	go build -buildmode=c-shared -ldflags="-s -w -extldflags=-Wl,-soname,libgehoer.so,-z,max-page-size=16384" \
	-o "$OUT/lib/arm64-v8a/libgehoer.so" ./cmd/gehoer
rm -f "$OUT/lib/arm64-v8a/libgehoer.h"
# Go reads the pictures straight from assets/: a bake begun meanwhile
# may have been read half done
[ ! -f "$BAKING" ] || {
	echo "The pictures were baked during the build. When that is done," \
		"run: \"$(pwd -P)/scripts/package-play.sh\"" >&2
	exit 1
}

"$BT/aapt2" compile --dir android/res -o "$OUT/res.zip"
mkdir -p "$OUT/classes"
javac -source 11 -target 11 -nowarn -cp "$PLATFORM/android.jar" -d "$OUT/classes" android/java/no/gehoer/*.java
"$BT/d8" --release --min-api 30 --lib "$PLATFORM/android.jar" --output "$OUT" $(find "$OUT/classes" -name '*.class')
"$BT/aapt2" link --proto-format -o "$OUT/proto.zip" -I "$PLATFORM/android.jar" \
	--manifest android/AndroidManifest.xml "$OUT/res.zip"

# the module layout bundletool wants
M="$OUT/base"
mkdir -p "$M/manifest" "$M/dex"
(cd "$M" && unzip -q ../proto.zip && mv AndroidManifest.xml manifest/)
cp "$OUT/classes.dex" "$M/dex/"
cp -R "$OUT/lib" "$M/"
(cd "$M" && zip -qr ../base.zip .)
bundletool build-bundle --modules="$OUT/base.zip" --output="$OUT/unsigned.aab"

P=$(cat "$KEY/passord")
jarsigner -keystore "$KEY/upload.jks" -storepass "$P" -keypass "$P" \
	-signedjar build/Gehoer.aab "$OUT/unsigned.aab" gehoer >/dev/null
echo "build/Gehoer.aab"
