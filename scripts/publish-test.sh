#!/bin/sh
# Builds the web version and the Mac app, and puts them on
# heim.bitraf.no/ellinorlinnea/gehoer/ with the Android app and a page that
# links all three. The Android app is the one last built (build/Gehoer.apk).
#
#   scripts/publish-test.sh      build and publish the test version
#   scripts/publish-test.sh -n   tell what it would do, and do nothing
set -e
cd "$(dirname "$0")/.."

# anything but -n stops it, so a mistyped switch never publishes
DRY=
for a; do
	case "$a" in
	-n) DRY=1 ;;
	*)
		echo "usage: scripts/publish-test.sh [-n]" >&2
		exit 2
		;;
	esac
done

# the site: GEHOER_DOMAIN, or else its line in .env (untracked; as
# .env.example). The Mac app built here asks it for newer versions
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
[ -n "$GEHOER_DOMAIN" ] || {
	echo "No domain: set GEHOER_DOMAIN, or write it in .env" \
		"(as .env.example)." >&2
	exit 1
}
export GEHOER_DOMAIN
D=$GEHOER_DOMAIN

# the test place, …/gehoer/prøv/, which only the tester uses. A sak's
# worktree (branch sak/26) has its own place, prøv/26/, so two
# sessions never lay over each other; main keeps prøv/ and leaves the
# numbered places be.
BRANCH=$(git branch --show-current)
case "$BRANCH" in
sak/[0-9]*) PLACE="prøv/${BRANCH#sak/}" ;;
*) PLACE="prøv" ;;
esac

# the Android app given out is the one last built: it must ask this
# site for newer versions (package-android.sh bakes the domain in)
apk_asks_site() {
	unzip -p build/Gehoer.apk classes.dex 2>/dev/null |
		grep -qaF "https://$D/"
}

# -n: what it would do, and nothing done
if [ -n "$DRY" ]; then
	echo "Domain: $D"
	if apk_asks_site; then
		echo "build/Gehoer.apk asks https://$D/: yes"
	else
		echo "build/Gehoer.apk asks https://$D/: no (would stop)"
	fi
	echo "Would build: go run ./cmd/texts -apply, bake-assets.sh," \
		"package-web.sh, package-mac.sh (GEHOER_DOMAIN=$D)"
	echo "Would lay out build/side/ and run:"
	echo "  ssh heim \"mkdir -p 'www/gehoer/$PLACE'\""
	echo "  rsync -a --delete --exclude='/[0-9]*/' build/side/" \
		"\"heim:www/gehoer/$PLACE/\""
	echo "Would be at: https://$D/ellinorlinnea/gehoer/$PLACE/"
	exit 0
fi
apk_asks_site || {
	echo "build/Gehoer.apk does not ask https://$D/ for newer" \
		"versions: build it again with" \
		"GEHOER_NO_INSTALL=1 scripts/package-android.sh" >&2
	exit 1
}

# one publish at a time: two at once removed build/side under the other's
# rsync (Sak 33). The lock holds the pid; a lock left by a dead run is taken.
LOCK="build/.publish-lock"
mkdir -p build
if ! mkdir "$LOCK" 2>/dev/null; then
	P=$(cat "$LOCK/pid" 2>/dev/null || true)
	if [ -n "$P" ] && kill -0 "$P" 2>/dev/null; then
		echo "publish-test.sh is already running (pid $P); try again when it is done." >&2
		exit 1
	fi
	echo "Taking an old lock left by pid ${P:-?}, which no longer runs." >&2
fi
echo $$ > "$LOCK/pid"
trap 'rm -rf "$LOCK"' EXIT
trap 'exit 1' INT TERM

# the texts, as localization.txt has them now, into the game and the pages
go run ./cmd/texts -apply

scripts/bake-assets.sh
# the game friends play in a browser is the one built with TinyGo and
# Emscripten, with its whole page round it (package-web.sh), from the
# pictures, the piano and the icon bake-assets.sh makes
scripts/package-web.sh
scripts/package-mac.sh

OUT="build/side"
rm -rf "$OUT"
mkdir -p "$OUT"
cp -R build/tinyweb-side "$OUT/spel"
cp build/Gehoer.apk "$OUT/Gehoer.apk"
# the number of the Android app given out: the app asks for it and, when
# it is higher than its own, offers the new one (GehoerActivity.askForNewer)
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
# and under a name of its own, by its version, so each download is told
# apart on the phone: versjon.txt gives the number, then that name. The
# plain Gehoer.apk stays for the apps that ask for it by that name.
N=$("$BT/aapt2" dump badging build/Gehoer.apk | sed -n "s/.*versionCode='\([0-9]*\)'.*/\1/p")
APK="Gehoer-1.0.$N.apk"
cp build/Gehoer.apk "$OUT/$APK"
printf '%s\n%s\n' "$N" "$APK" > "$OUT/versjon.txt"
# the page's own manifest: added to a home screen from it, the game opens
cp web/manifest-heim.json "$OUT/manifest.json"
# keeps the top page on the device, so the shared link opens without net
# (the game page registers it; Sak 34)
cp web/sw-topp.js "$OUT/sw-topp.js"
ditto -c -k --keepParent "build/Gehør.app" "$OUT/Gehoer-mac.zip"
# the Mac app likewise: under a name by its version too, and its number and
# that name in versjon-mac.txt, which the app asks for (cmd/gehoer/newversion_mac.go)
M=$(plutil -extract CFBundleVersion raw "build/Gehør.app/Contents/Info.plist")
MACZIP="Gehoer-mac-1.0.$M.zip"
cp "$OUT/Gehoer-mac.zip" "$OUT/$MACZIP"
printf '%s\n%s\n' "$M" "$MACZIP" > "$OUT/versjon-mac.txt"

mb() { echo "$(( ($(stat -f %z "$1") + 524288) / 1048576 )) MB"; }
# the game's link carries the build's version: a browser that kept an old
# game page (index.html itself has no version) fetches the new one
V=$(grep -o 'start.js?v=[a-f0-9]*' "$OUT/spel/index.html" | cut -d= -f2)
# the way in is the game's own page (web/index.html): the sizes of the
# downloads into it; the top only sends on to it, so the link people share,
# old bookmarks and games already on a home screen all come there
sed -i '' -e "s/__APK__/$(mb "$OUT/Gehoer.apk")/" -e "s|\.\./Gehoer\.apk|../$APK|" -e "s|\.\./Gehoer-mac\.zip|../$MACZIP|" -e "s/__MAC__/$(mb "$OUT/Gehoer-mac.zip")/" "$OUT/spel/index.html"
# and the site heim's plain-http address sends on to (web/index.html)
sed -i '' -e "s|__DOMAIN__|$D|" "$OUT/spel/index.html"
cat > "$OUT/index.html" <<HTML
<!doctype html>
<html lang="nn"><head><meta charset="utf-8">
<meta http-equiv="refresh" content="0; url=spel/?side=$V">
<link rel="manifest" href="manifest.json">
<title>Gehør</title>
<script>location.replace((location.protocol === "http:" &&
  location.hostname === "heim.bitraf.no" ? "https://$D" + location.pathname
  : "") + "spel/?side=$V" + location.hash)</script>
</head><body></body></html>
HTML

# which code this is, for release.sh to mark when it is let out
git rev-parse HEAD > "$OUT/utgaave.txt"

# to the test place ($PLACE, above). The game friends have
# (…/gehoer/spel/, and …/gehoer/ that sends on to it) is changed by
# release.sh alone, when this has been tested.
# heim that does not answer fails at once, no hour-long hang (Sak 201)
ssh -o ConnectTimeout=15 heim "mkdir -p 'www/gehoer/$PLACE'"
rsync -a --delete --exclude='/[0-9]*/' -e 'ssh -o ConnectTimeout=15' \
	"$OUT/" "heim:www/gehoer/$PLACE/"
# heim's nginx has no TLS; Tailscale Funnel on heim (the node «matrix»)
# puts HTTPS in front of it, with a Let's Encrypt certificate:
#   tailscale funnel --bg --https=443 http://127.0.0.1:8736  (snoggvev/framfor → nginx :80)
echo "https://$D/ellinorlinnea/gehoer/$PLACE/"
