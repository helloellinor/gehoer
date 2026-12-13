#!/bin/sh
# Builds an unsigned APK of Gehør from the source code, for F-Droid.
# Needs: Go, Android SDK (ANDROID_HOME), NDK (ANDROID_NDK_HOME), javac, zip.
set -e
cd "$(dirname "$0")/.."
SDK=${ANDROID_HOME:?}
NDK=${ANDROID_NDK_HOME:-$(ls -d "$SDK"/ndk/* | sort -V | tail -1)}
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
PLATFORM=$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)
HOST=$(ls "$NDK/toolchains/llvm/prebuilt" | head -1)
OUT=build/fdroid
rm -rf "$OUT" && mkdir -p "$OUT/lib/arm64-v8a"

RAYLIB=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
CGO_CFLAGS="-I$RAYLIB/external/android/native_app_glue -DMA_DEFAULT_PERIOD_SIZE_IN_MILLISECONDS_LOW_LATENCY=20" \
CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
CC="$NDK/toolchains/llvm/prebuilt/$HOST/bin/aarch64-linux-android30-clang" \
	go build -trimpath -buildvcs=false -buildmode=c-shared \
	-ldflags="-s -w -buildid= -extldflags=-Wl,-soname,libgehoer.so,-z,max-page-size=16384,--build-id=none" \
	-o "$OUT/lib/arm64-v8a/libgehoer.so" ./cmd/gehoer
rm -f "$OUT/lib/arm64-v8a/libgehoer.h"

"$BT/aapt2" compile --dir android/res -o "$OUT/res.zip"
mkdir -p "$OUT/classes"
javac -source 11 -target 11 -nowarn -cp "$PLATFORM/android.jar" -d "$OUT/classes" android/java/no/gehoer/*.java
"$BT/d8" --release --min-api 30 --lib "$PLATFORM/android.jar" --output "$OUT" $(find "$OUT/classes" -name '*.class')
"$BT/aapt2" link -o "$OUT/base.apk" -I "$PLATFORM/android.jar" \
	--manifest android/AndroidManifest.xml "$OUT/res.zip"
(cd "$OUT" && zip -qr -X base.apk lib classes.dex)
"$BT/zipalign" -f -P 16 4 "$OUT/base.apk" build/Gehoer-unsigned.apk
echo build/Gehoer-unsigned.apk
