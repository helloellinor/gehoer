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
# the licensed fonts, or stop
. scripts/fetch-fonts.sh

OUT=build/tinyweb-side
rm -rf "$OUT"
mkdir -p "$OUT/finger" "$OUT/mus" "$OUT/piano"

TINYWEB_THREADS=1 TINYWEB_TOUCH=1 scripts/build-wasm.sh >/dev/null
F=build/tinyweb-trad-ut-touch
cp "$F/index.js" "$F/index.wasm" "$OUT/finger/"
# the fonts and the pictures: the same for both, once; the voice beside
# them, fetched after the game has started (web/wasm/platform.js)
cp "$F/index.data" "$OUT/"
cp -R "$F/stemme" "$OUT/stemme"
TINYWEB_THREADS=1 scripts/build-wasm.sh >/dev/null
M=build/tinyweb-trad-ut
cp "$M/index.js" "$M/index.wasm" "$OUT/mus/"

# a new name for every build, so a browser never runs an old one: a sum
# of all that the page is made of. What is laid in $OUT below must be
# here too, or a change in that alone never reaches a browser that has
# the game already (web/sw.js)
V=$(cat "$OUT"/finger/* "$OUT"/mus/* "$OUT/index.data" "$OUT"/stemme/* \
	web/*.js web/*.html web/manifest.json cmd/webpage/*.go \
	web/wasm/start.js web/wasm/funnel.js internal/splash/tempo.go \
	assets/fonts/Leland/Leland.otf assets/fonts/hus/* \
	build/piano-stemd/*.mp3 build/icon-1024.png |
	shasum | cut -c1-12)

# how large each part of the game is, for the scale (start.js): what a
# server sends may be packed, and then its length tells nothing
SIZES=$(cd "$OUT" && wc -c finger/index.wasm mus/index.wasm index.data |
	awk '$2 != "total" { printf "%s\"%s\": %d", s, $2, $1; s = ", " }')

# the page's own helpers, each asked for by the build's name
sed -e "s|__V__|$V|" -e "s|__SIZES__|{ $SIZES }|" -e "s|\"./loading.js\"|\"./loading.js?v=$V\"|" \
	-e "s|\"./funnel.js\"|\"./funnel.js?v=$V\"|" \
	web/wasm/start.js > "$OUT/start.js"
cp web/wasm/funnel.js "$OUT/"
# how fast its scale runs to the top, from the one place it is set
STEP=$(sed -n "s/^const RunStep = \([0-9.]*\)$/\1/p" internal/splash/tempo.go)
[ -n "$STEP" ] || { echo "no RunStep in internal/splash/tempo.go" >&2; exit 1; }
sed -e "s|\"./puff-worker.js\"|\"./puff-worker.js?v=$V\"|" \
	-e "s|__RUN_STEP__|$STEP|" web/loading.js > "$OUT/loading.js"
cp web/account.js web/puff-worker.js "$OUT/"
# the loading picture draws its staff in Leland, and the name and the
# button in the game's own fonts; the name in Ubuntu when Union Gothic,
# which is licensed, is missing
cp assets/fonts/Leland/Leland.otf assets/fonts/hus/Ubuntu-M.ttf "$OUT/"
[ ! -f assets/fonts/hus/UnionGothic-Logo.ttf ] ||
	cp assets/fonts/hus/UnionGothic-Logo.ttf "$OUT/"
# the way in (web/index.html) reads in Garamond and Crimson Pro
cp assets/fonts/hus/garamond.woff2 assets/fonts/hus/crimson-pro.woff2 \
	"$OUT/"
# the tones of its scale (web/loading.js, NOTES), tuned by
# bake-assets.sh (build/piano-stemd)
for m in $(grep -o 'midi: [0-9]*' web/loading.js | grep -o '[0-9]*' |
	sort -u); do
	cp "build/piano-stemd/$m.mp3" "$OUT/piano/"
done
# the icon, for a phone's home screen
cp web/manifest.json "$OUT/"
go run ./cmd/icon -flat build/icon-1024.png "$OUT"

go run ./cmd/webpage "$V" < web/index.html > "$OUT/index.html"
# the teacher's page (Sak 218), in the way in's own style
go run ./cmd/webpage -teacher "$V" < web/index.html > "$OUT/teacher.html"

# the game is kept on the device until a new build is out: every file of
# the build, those asked for by name with it, and the start of its sum.
# The page keeps the voice of the language in use only (web/keep.js)
FILES=$(cd "$OUT" && find . -type f ! -name index.html | LC_ALL=C sort |
	xargs shasum -a 256 | awk -v v="$V" '
	$2 ~ /\.(js|wasm)$/ || $2 == "./index.data" { $2 = $2 "?v=" v }
	{ printf "%s\"%s\":\"%s\"", s, $2, substr($1, 1, 16); s = "," }')
sed -e "s|__V__|$V|" -e "s|__FILES__|{$FILES}|" web/keep.js \
	> "$OUT/keep.js"
sed "s|__VERSION__|$V|" web/sw.js > "$OUT/sw.js"

# Packed copies beside the files, for a server that sends those
# (docs/SERVING.md). Not of the pages: publish-test.sh still changes them.
find "$OUT" -type f \( -name "*.js" -o -name "*.wasm" -o -name "*.data" \
	-o -name "*.otf" -o -name "*.ttf" -o -name "*.json" \) |
	while read -r f; do
		gzip -9 -n -k "$f"
		! command -v brotli >/dev/null || brotli -q 11 -k "$f"
	done
# The build's name as a file: the server lets a file asked for with ?v= be
# kept for long only while that build is the one laid out
mkdir "$OUT/v"
echo "$V" > "$OUT/v/$V"
echo "Built $OUT"
