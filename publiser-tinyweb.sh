#!/bin/sh
# Lays the browser build made with TinyGo and Emscripten
# (package-tinyweb.sh, Sak 206) out on the test link:
#   …/ellinorlinnea/gehoer/prøv/tinyweb/
# Two builds under one address (Sak 217): fingers get the phone's
# layout (finger/), mouse and keys the Mac's (mus/), as the other web
# build chooses between main-touch.wasm and main.wasm. Round them the
# same page as the other web build has (web/index.html, by way of
# cmd/tinyside): the way in, the name and the progress kept on the
# server, the loading picture, the home screen, and the service worker
# that keeps the game on the device.
# The friends' link is not touched (slepp.sh).
set -e
cd "$(dirname "$0")"

UT=build/tinyweb-side
rm -rf "$UT"
mkdir -p "$UT/finger" "$UT/mus" "$UT/piano"

TINYWEB_TRAD=1 TINYWEB_TOUCH=1 ./package-tinyweb.sh >/dev/null
F=build/tinyweb-trad-ut-touch
cp "$F/index.js" "$F/index.wasm" "$UT/finger/"
# the fonts, the pictures and the recordings: the same for both, once
cp "$F/index.data" "$UT/"
TINYWEB_TRAD=1 ./package-tinyweb.sh >/dev/null
M=build/tinyweb-trad-ut
cp "$M/index.js" "$M/index.wasm" "$UT/mus/"

# a new name for every build, so a browser never runs an old one
V=$(cat "$UT/finger/index.wasm" "$UT/mus/index.wasm" "$UT/index.data" \
	web/tinyweb/start.js web/lasting.js web/lagring.js web/index.html \
	web/laerar.html |
	shasum | cut -c1-12)

# the page's own helpers, each asked for by the build's name
sed -e "s|__V__|$V|" -e "s|\"./lasting.js\"|\"./lasting.js?v=$V\"|" \
	web/tinyweb/start.js > "$UT/start.js"
sed "s|\"./puff-arbeidar.js\"|\"./puff-arbeidar.js?v=$V\"|" \
	web/lasting.js > "$UT/lasting.js"
cp web/lagring.js web/puff-arbeidar.js "$UT/"
# the loading picture draws its staff in Leland, and the name and the
# button in the game's own fonts
cp assets/fonts/Leland/Leland.otf assets/fonts/hus/UnionGothic-Logo.ttf \
	assets/fonts/hus/Ubuntu-M.ttf "$UT/"
# the tones of its scale (web/lasting.js, NOTES), tuned by
# package-web.sh (build/piano-stemd)
for m in $(grep -o 'midi: [0-9]*' web/lasting.js | grep -o '[0-9]*' |
	sort -u); do
	cp "build/piano-stemd/$m.mp3" "$UT/piano/"
done
# the icon, for a phone's home screen
cp web/manifest.json "$UT/"
go run ./cmd/ikon -flat build/icon-1024.png "$UT"

go run ./cmd/tinyside "$V" < web/index.html > "$UT/index.html"
# the teacher's page (Sak 218), in the way in's own style
go run ./cmd/tinyside -laerar "$V" < web/index.html > "$UT/laerar.html"

# the game is kept on the device (web/sw.js) until a new build is out:
# every file of the build, those asked for by name with it
FILER=$(cd "$UT" && find . -type f ! -name index.html | LC_ALL=C sort |
	sed -E "s#^(\./(.*\.js|.*\.wasm|index\.data))\$#\1?v=$V#" |
	sed 's|.*|"&"|' | paste -sd, -)
sed -e "s|__VERSJON__|$V|" -e "s|__FILER__|[$FILER]|" web/sw.js \
	> "$UT/sw.js"

# heim that does not answer fails at once
ssh -o ConnectTimeout=15 heim 'mkdir -p www/gehoer/prøv/tinyweb'
rsync -a --delete -e 'ssh -o ConnectTimeout=15' \
	"$UT/" heim:www/gehoer/prøv/tinyweb/
echo "https://matrix.tail3b07b9.ts.net/ellinorlinnea/gehoer/prøv/tinyweb/"
