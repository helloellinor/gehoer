#!/bin/sh
# Byggjer Gehør som APK for Android (arm64) og installerer på telefonen via adb.
set -e
cd "$(dirname "$0")"
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
NDK=$(ls -d "$SDK"/ndk/* | sort -V | tail -1)
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
PLATFORM=$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)
OUT=build/android
rm -rf "$OUT" && mkdir -p "$OUT/lib/arm64-v8a" "$OUT/res/mipmap"

# main_android.go reads the window through raylib's android_native_app_glue.h
RAYLIB=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
CGO_CFLAGS="-I$RAYLIB/external/android/native_app_glue" \
CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
CC="$NDK/toolchains/llvm/prebuilt/darwin-x86_64/bin/aarch64-linux-android30-clang" \
	go build -buildmode=c-shared -ldflags="-s -w -extldflags=-Wl,-soname,libgehoer.so" \
	-o "$OUT/lib/arm64-v8a/libgehoer.so" .
rm -f "$OUT/lib/arm64-v8a/libgehoer.h"

cp android/res/mipmap/icon.png "$OUT/res/mipmap/icon.png"
"$BT/aapt2" compile -o "$OUT/res.zip" "$OUT/res/mipmap/icon.png"
# the small Java activity (immersive mode), compiled to classes.dex
mkdir -p "$OUT/classes"
javac -source 11 -target 11 -nowarn -cp "$PLATFORM/android.jar" -d "$OUT/classes" android/java/no/gehoer/*.java
"$BT/d8" --min-api 30 --lib "$PLATFORM/android.jar" --output "$OUT" $(find "$OUT/classes" -name '*.class')
"$BT/aapt2" link -o "$OUT/base.apk" -I "$PLATFORM/android.jar" \
	--manifest android/AndroidManifest.xml "$OUT/res.zip"
(cd "$OUT" && zip -qr base.apk lib classes.dex)
"$BT/zipalign" -f -P 16 4 "$OUT/base.apk" "$OUT/aligned.apk"
"$BT/apksigner" sign --ks "$HOME/.android/debug.keystore" --ks-pass pass:android \
	--out build/Gehoer.apk "$OUT/aligned.apk"
"$SDK/platform-tools/adb" install -r build/Gehoer.apk
