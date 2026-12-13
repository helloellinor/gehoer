#!/bin/sh
# Builds the game's whole web page into build/tinyweb-side: the game
# made with TinyGo and Emscripten (build-wasm.sh, Sak 206) and
# everything round it. publish-test.sh lays it out as spel/.
# Two builds under one address (Sak 217): fingers get the phone's
# layout (finger/), mouse and keys the Mac's (mus/); the page fetches
# the one that fits (web/wasm/start.js). Round them web/index.html
# (by way of cmd/webpage): the way in, the name and the progress kept
# on the server, the loading picture, the home screen, the service
# worker that keeps the game on the device, and the teacher's page
# (teacher.html, Sak 218).
# Needs what bake-assets.sh makes first: the baked pictures
# (assets/baked), the tuned piano (build/piano-stemd), build/icon-1024.png.
set -e
cd "$(dirname "$0")/.."

UT=build/tinyweb-side
rm -rf "$UT"
mkdir -p "$UT/finger" "$UT/mus" "$UT/piano"

TINYWEB_THREADS=1 TINYWEB_TOUCH=1 scripts/build-wasm.sh >/dev/null
F=build/tinyweb-trad-ut-touch
cp "$F/index.js" "$F/index.wasm" "$UT/finger/"
# the fonts, the pictures and the recordings: the same for both, once
cp "$F/index.data" "$UT/"
TINYWEB_THREADS=1 scripts/build-wasm.sh >/dev/null
M=build/tinyweb-trad-ut
cp "$M/index.js" "$M/index.wasm" "$UT/mus/"

# a new name for every build, so a browser never runs an old one
V=$(cat "$UT/finger/index.wasm" "$UT/mus/index.wasm" "$UT/index.data" \
	web/wasm/start.js web/loading.js web/account.js web/index.html \
	web/teacher.html |
	shasum | cut -c1-12)

# the page's own helpers, each asked for by the build's name
sed -e "s|__V__|$V|" -e "s|\"./loading.js\"|\"./loading.js?v=$V\"|" \
	web/wasm/start.js > "$UT/start.js"
sed "s|\"./puff-worker.js\"|\"./puff-worker.js?v=$V\"|" \
	web/loading.js > "$UT/loading.js"
cp web/account.js web/puff-worker.js "$UT/"
# the loading picture draws its staff in Leland, and the name and the
# button in the game's own fonts
cp assets/fonts/Leland/Leland.otf assets/fonts/hus/UnionGothic-Logo.ttf \
	assets/fonts/hus/Ubuntu-M.ttf "$UT/"
# the tones of its scale (web/loading.js, NOTES), tuned by
# bake-assets.sh (build/piano-stemd)
for m in $(grep -o 'midi: [0-9]*' web/loading.js | grep -o '[0-9]*' |
	sort -u); do
	cp "build/piano-stemd/$m.mp3" "$UT/piano/"
done
# the icon, for a phone's home screen
cp web/manifest.json "$UT/"
go run ./cmd/icon -flat build/icon-1024.png "$UT"

go run ./cmd/webpage "$V" < web/index.html > "$UT/index.html"
# the teacher's page (Sak 218), in the way in's own style
go run ./cmd/webpage -laerar "$V" < web/index.html > "$UT/teacher.html"

# the game is kept on the device (web/sw.js) until a new build is out:
# every file of the build, those asked for by name with it
FILER=$(cd "$UT" && find . -type f ! -name index.html | LC_ALL=C sort |
	sed -E "s#^(\./(.*\.js|.*\.wasm|index\.data))\$#\1?v=$V#" |
	sed 's|.*|"&"|' | paste -sd, -)
sed -e "s|__VERSJON__|$V|" -e "s|__FILER__|[$FILER]|" web/sw.js \
	> "$UT/sw.js"
echo "Built $UT"
