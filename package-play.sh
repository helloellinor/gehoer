#!/bin/sh
# Byggjer Gehør som Android App Bundle (AAB) for Play Store, signert med opplastingsnøkkelen.
# Auk versionCode i android/AndroidManifest.xml før kvar ny utgåve.
set -e
cd "$(dirname "$0")"
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
NDK=$(ls -d "$SDK"/ndk/* | sort -V | tail -1)
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
PLATFORM=$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)
KEY=${GEHOER_KEY:-$HOME/.gehoer-release}
OUT=build/play
rm -rf "$OUT" && mkdir -p "$OUT/lib/arm64-v8a" "$OUT/res/mipmap"

RAYLIB=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
CGO_CFLAGS="-I$RAYLIB/external/android/native_app_glue" \
CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
CC="$NDK/toolchains/llvm/prebuilt/darwin-x86_64/bin/aarch64-linux-android30-clang" \
	go build -buildmode=c-shared -ldflags="-s -w -extldflags=-Wl,-soname,libgehoer.so,-z,max-page-size=16384" \
	-o "$OUT/lib/arm64-v8a/libgehoer.so" .
rm -f "$OUT/lib/arm64-v8a/libgehoer.h"

cp android/res/mipmap/icon.png "$OUT/res/mipmap/icon.png"
"$BT/aapt2" compile -o "$OUT/res.zip" "$OUT/res/mipmap/icon.png"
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
