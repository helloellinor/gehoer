#!/bin/sh
# Builds build/Gehør.app, a double-clickable macOS app.
# With "install" as argument it is also copied to /Applications.
set -e
cd "$(dirname "$0")/.."
# the licensed fonts, or stop
. scripts/fetch-fonts.sh

# the certificate the app is signed with, or stop
. scripts/certificate.sh

APP="build/Gehør.app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

# each build a higher version, as the Android app's, with the commit
# beside it. The app asks the site for the newest (versjon-mac.txt,
# publish-test.sh) and offers it; the settings show it
. scripts/stamp.sh
# the site the app asks for newer versions: GEHOER_DOMAIN, or else its
# line in .env (untracked; as .env.example). Without it the app
# asks none
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
. scripts/accounts.sh
# a trial (GEHOER_TRIAL, set by cmd/try) asks none: what is out there may
# lack what is being tried
[ -z "$GEHOER_TRIAL" ] || GEHOER_DOMAIN=
[ -n "$GEHOER_DOMAIN$GEHOER_TRIAL" ] ||
	echo "No domain (GEHOER_DOMAIN, .env): the app will not ask" \
		"for newer versions." >&2
D=${GEHOER_DOMAIN:+-X main.domain=$GEHOER_DOMAIN}
go build -buildvcs=false -ldflags="$STAMP $D" \
	-o "$APP/Contents/MacOS/gehoer" ./cmd/gehoer
cp packaging/Info.plist "$APP/Contents/Info.plist"
plutil -replace CFBundleVersion -string "$V" "$APP/Contents/Info.plist"
plutil -replace CFBundleShortVersionString -string "1.0.$V" "$APP/Contents/Info.plist"

# The program reads these by relative path; cmd/gehoer/main.go switches to Resources/ at start.
R="$APP/Contents/Resources"
mkdir -p "$R/assets/fonts/Leland"
cp assets/fonts/Leland/Leland.otf assets/fonts/Leland/leland_metadata.json assets/fonts/Leland/LICENSE.txt "$R/assets/fonts/Leland/"
cp -R assets/piano "$R/assets/"
cp -R assets/fonts/hus "$R/assets/fonts/"
cp -R assets/stemme "$R/assets/"
# the baked metal (internal/bake): without them the Mac worked
# each out in mid-game, and the game froze as a combo came near
# (Sak 200)
. scripts/baked.sh
baked_copy "$R/assets/baked" || exit 1

# Icon: one 1024 px drawing, scaled to every size macOS asks for.
ICONSET="build/Gehoer.iconset"
rm -rf "$ICONSET"
mkdir -p "$ICONSET"
# the clef of the name, puffed, on a staff (internal/dev/icon.go)
go run ./cmd/icon build/icon-1024.png
for size in 16 32 128 256 512; do
	sips -z $size $size build/icon-1024.png --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
	sips -z $((size * 2)) $((size * 2)) build/icon-1024.png --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$R/Gehoer.icns"

# SIGN is from certificate.sh
if [ "$SIGN" = - ]; then
	codesign --force --deep --sign - "$APP"
else
	# the hardened runtime keeps other programs' code out of the app,
	# and so away from its key to the player's account
	codesign --force --deep --options runtime --timestamp=none \
		--sign "$SIGN" "$APP"
	codesign --verify --deep --strict \
		-R="identifier \"local.gehoer\" and certificate leaf = H\"$SIGN\"" \
		"$APP"
fi
echo "Built $APP"

if [ "$1" = "install" ]; then
	rm -rf "/Applications/Gehør.app"
	cp -R "$APP" /Applications/
	echo "Installed /Applications/Gehør.app"
fi
