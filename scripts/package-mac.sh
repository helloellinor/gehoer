#!/bin/sh
# Builds build/Gehør.app, a double-clickable macOS app.
# With "install" as argument it is also copied to /Applications.
set -e
cd "$(dirname "$0")/.."
# the licensed fonts, or stop
. scripts/fetch-fonts.sh

APP="build/Gehør.app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

# each build a higher version: the minutes since 2025 began, as the
# Android app's. The app asks the site for the newest (versjon-mac.txt,
# publish-test.sh) and offers it; the settings show it
V=$(( ($(date +%s) - 1735689600) / 60 ))
# the site the app asks for newer versions: GEHOER_DOMAIN, or else its
# line in .env (untracked; as .env.example). Without it the app
# asks none
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
[ -n "$GEHOER_DOMAIN" ] ||
	echo "No domain (GEHOER_DOMAIN, .env): the app will not ask" \
		"for newer versions." >&2
D=${GEHOER_DOMAIN:+-X main.domain=$GEHOER_DOMAIN}
go build -ldflags="-X gehoer/internal/game.Version=1.0.$V $D" -o "$APP/Contents/MacOS/gehoer" ./cmd/gehoer
cp packaging/Info.plist "$APP/Contents/Info.plist"
plutil -replace CFBundleVersion -string "$V" "$APP/Contents/Info.plist"
plutil -replace CFBundleShortVersionString -string "1.0.$V" "$APP/Contents/Info.plist"

# The program reads these by relative path; cmd/gehoer/main.go switches to Resources/ at start.
R="$APP/Contents/Resources"
mkdir -p "$R/assets/fonts/Leland" "$R/external/smufl/metadata"
cp assets/fonts/Leland/Leland.otf assets/fonts/Leland/leland_metadata.json assets/fonts/Leland/LICENSE.txt "$R/assets/fonts/Leland/"
cp -R assets/piano "$R/assets/"
cp -R assets/fonts/hus "$R/assets/fonts/"
cp -R assets/stemme "$R/assets/"
# the baked metal (internal/look/baked.go): without them the Mac worked
# each out in mid-game, and the game froze as a combo came near
# (Sak 200)
[ -n "$(ls assets/baked 2>/dev/null)" ] || {
	echo "no baked pictures in assets/baked: run scripts/bake-assets.sh" >&2
	exit 1
}
cp -R assets/baked "$R/assets/"
cp external/smufl/metadata/glyphnames.json external/smufl/metadata/ranges.json external/smufl/metadata/classes.json "$R/external/smufl/metadata/"

# Icon: one 1024 px drawing, scaled to every size macOS asks for.
ICONSET="build/Gehoer.iconset"
rm -rf "$ICONSET"
mkdir -p "$ICONSET"
go run ./cmd/icon build/icon-1024.png # the clef of the name, puffed, on a staff (internal/game/icon.go)
for size in 16 32 128 256 512; do
	sips -z $size $size build/icon-1024.png --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
	sips -z $((size * 2)) $((size * 2)) build/icon-1024.png --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$R/Gehoer.icns"

codesign --force --deep --sign - "$APP"
echo "Built $APP"

if [ "$1" = "install" ]; then
	rm -rf "/Applications/Gehør.app"
	cp -R "$APP" /Applications/
	echo "Installed /Applications/Gehør.app"
fi
