#!/bin/sh
# Builds Gehør for the web browser into build/nett/, using Raylib-Go-Wasm
# (github.com/BrownNPC/Raylib-Go-Wasm) in place of raylib-go.
# Try it: serve build/nett with any static file server, e.g. Caddy:
# caddy file-server --root build/nett --listen :8000
set -e
cd "$(dirname "$0")/.."

# Union Gothic and Ndot may be used in the game, not handed out, so they
# stay out of the public repo. They live in gehoer-lisens on heim (set
# GEHOER_LISENS to fetch them from elsewhere) and are fetched when missing.
# Without them the game draws its titles and digits in its text font.
LISENS="${GEHOER_LISENS:-heim:gehoer-lisens}"
for f in UnionGothic-Logo.ttf UnionGothic-Vid.ttf Ndot-57.otf; do
	[ -f "assets/fonts/hus/$f" ] && continue
	rsync -a -e 'ssh -o BatchMode=yes -o ConnectTimeout=15' "$LISENS/$f" assets/fonts/hus/ 2>/dev/null ||
		echo "No assets/fonts/hus/$f: the game will use its text font in its place." >&2
done

PORT_REPO=https://github.com/BrownNPC/Raylib-Go-Wasm
PORT_COMMIT=88d6cba0477811f35660882e26f6314b8c4c37f3
P="$PWD/build/raylib-go-wasm"
OUT="build/nett"

if [ ! -d "$P" ]; then
	git clone -q "$PORT_REPO" "$P"
fi
git -C "$P" fetch -q origin "$PORT_COMMIT" 2>/dev/null || true
git -C "$P" checkout -q -f "$PORT_COMMIT"

# Our fixes to the port: the rlgl calls it lacks, and slices it cannot pass.
for f in LoadFontEx LoadWaveFromMemory LoadWaveSamples UnloadWaveSamples GenTextureMipmaps MeasureTextEx DrawTriangleFan GetTime SetShaderValue; do
	sed -i '' "s/^func $f(/func ${f}Port(/" "$P"/raylib/*_wasm.go
done
sed -i '' "s/wasm.Struct(\*collisionPoint)/wasm.StructPort(*collisionPoint)/" "$P/raylib/rcore_wasm.go"
cp web/rlgl_ekstra.go "$P/raylib/"
# Shader as raylib lays it out in its memory: its pointer is four bytes
# there, not Go's eight. Laid out the Go way, raylib read its locations
# from the padding, nothing, and a shader set from Go (internal/game/timeband.go)
# drew with no matrix.
R="$P/raylib/raylib.go"
grep -q '^	// Shader locations array$' "$R" && grep -q '^	Locs \*int32$' "$R" ||
	{ echo "Shader in the port has changed" >&2; exit 1; }
sed -i '' -e 's|^	// Shader locations array$|	// Shader locations array, a pointer in raylib'"'"'s memory|' \
	-e 's|^	Locs \*int32$|	Locs uint32|' \
	-e 's|return Shader{id, locs}|return Shader{ID: id}|' "$R" # a Go pointer means nothing in raylib's memory

# The bridge between Go and raylib (wasm-ffi-go), with faster copies:
# web/ffi_raskare.go takes the place of six of its functions.
F="$PWD/build/wasm-ffi-go"
rm -rf "$F"
cp -R "$(GOOS= GOARCH= go env GOMODCACHE)/github.com/!brown!n!p!c/wasm-ffi-go@v1.3.0" "$F"
chmod -R u+w "$F"
for f in Malloc Free copyToWASM ReadFromWASM ToCharPointer SetMainLoop; do
	sed -i '' "s/^func $f(/func ${f}Port(/" "$F"/*.go
done
# one crossing a call (Call and Struct in web/ffi_raskare.go); the port's own
# Struct stays for the one binding that keeps its address after the call
sed -i '' "s/^func (fn Function) Call(/func (fn Function) callPort(/" "$F/wasm.go"
sed -i '' "s/^func Struct\[/func StructPort[/" "$F/struct.go"
cp web/ffi_raskare.go "$F/"

# A go.mod for the web build only; the ordinary go.mod stays as it is.
cp go.mod build/nett.mod
cp go.sum build/nett.sum
cat >> build/nett.mod <<MOD

replace (
	github.com/gen2brain/raylib-go/raylib => $P/raylib
	github.com/BrownNPC/Raylib-Go-Wasm/wasm-runtime => $P/wasm-runtime
	github.com/BrownNPC/wasm-ffi-go => $F
)
MOD
export GOOS=js GOARCH=wasm GOTOOLCHAIN=go1.26.1+auto
go mod tidy -modfile=build/nett.mod >/dev/null 2>&1 || true

# The game's metal, worked out here and built into the program as
# pictures (internal/game/baked.go): in a browser on a phone each took up to a
# second, the first time a combo came (Sak 135). The game screen is
# drawn once at each step of the combo, as a phone and as a Mac lay it
# out, and every picture it works out is kept.
rm -rf assets/baked
mkdir -p assets/baked
bak() { # bak <screen> <run of right answers> [pressed]
	GEHOER_BAKE=assets/baked LAYOUT_SCREEN=$1 LAYOUT_STREAK=$2 \
		GEHOER_ALL_PRESSED=$3 LAYOUT_PICTURE=build/bak.png \
		env -u GOOS -u GOARCH go run -tags touch ./cmd/layouttool \
		>/dev/null 2>&1
	GEHOER_BAKE=assets/baked LAYOUT_SCREEN=$1 LAYOUT_STREAK=$2 \
		GEHOER_ALL_PRESSED=$3 LAYOUT_PICTURE=build/bak.png \
		env -u GOOS -u GOARCH go run ./cmd/layouttool mac >/dev/null 2>&1
}
for n in 3 6 10 15; do
	bak spel $n
done
# the buttons' light and shade (internal/game/button.go), on every screen the
# preview has, as they stand and pressed
for s in "" spel leksjon samling; do
	bak "$s" 0
	bak "$s" 0 1
done
# and every screen there is a picture of (cmd/preview: all the pages, the
# rhythm, the circle of fifths, the boards), upright, lying and on the
# Mac, light and dark, and pressed: a screen left out here works its
# pictures out on the phone the first time it is shown, and the game
# stops for that moment (Sak 175)
syn() { # syn <upright|lying|mac> [dark] [pressed]
	TAGS=touch
	[ "$1" = mac ] && TAGS=
	GEHOER_BAKE=assets/baked PREVIEW_DARK=$2 GEHOER_ALL_PRESSED=$3 \
		env -u GOOS -u GOARCH go run -tags="$TAGS" ./cmd/preview \
		build/bak-syn "$1" >/dev/null 2>&1
}
for l in upright lying mac; do
	syn $l
	syn $l 1
	syn $l "" 1
done
[ -n "$(ls assets/baked)" ] || { echo "no baked pictures" >&2; exit 1; }
# the check: with those baked, no screen works a picture out
WAITS=$(PREVIEW_WAITS=1 env -u GOOS -u GOARCH go run -tags touch \
	./cmd/preview build/bak-syn upright 2>&1 | grep -c "computed:" || true)
[ "$WAITS" = 0 ] || echo "WARNING: $WAITS pictures are worked out in the game" >&2

rm -rf "$OUT"
mkdir -p "$OUT"
go build -modfile=build/nett.mod -ldflags="-s -w" -o "$OUT/main.wasm" ./cmd/gehoer
# for fingers: the phone's layout and taps, as on Android
go build -modfile=build/nett.mod -tags touch -ldflags="${STRIP--s -w}" -o "$OUT/main-touch.wasm" ./cmd/gehoer
cp -R "$P/index/rl" "$P/index/runtime.js" "$OUT/"
cp web/index.js web/ljod.js web/account.js "$OUT/"
# heim's nginx sends wasm uncompressed; the page unpacks these itself
gzip -9 -n "$OUT/main.wasm" "$OUT/main-touch.wasm" "$OUT/rl/raylib.wasm"
# the voice is fetched after the game has started (web/index.js)
mkdir -p "$OUT/stemme"
cp assets/stemme/*.mp3 "$OUT/stemme/"
# the piano, fetched by the page (web/ljod.js, and the loading picture's
# scale, web/loading.js), not built into the game: a recording for every
# semitone, tuned here, so the browser never tunes one while it sounds
# (that crackled in Firefox). Made once, kept in build/piano-stemd.
S=build/piano-stemd
mkdir -p "$S" "$OUT/piano"
for m in $(seq 23 106); do
	[ -f "$S/$m.mp3" ] && continue
	k=$(( (m + 1) / 3 * 3 )) # the nearest recording, every third
	if [ "$k" -eq "$m" ]; then
		cp "assets/piano/$k.mp3" "$S/"
		continue
	fi
	# a full stop, not the Norwegian comma, which ffmpeg would split at
	r=$(LC_ALL=C awk "BEGIN { printf \"%.9f\", 2 ^ (($m - $k) / 12) }")
	ffmpeg -loglevel error -y -i "assets/piano/$k.mp3" \
		-af "asetrate=44100*$r,aresample=44100" \
		-ac 1 -codec:a libmp3lame -b:a 112k "$S/$m.mp3"
done
cp "$S"/*.mp3 "$OUT/piano/"
# every recording's length, onset and peak, which the game needs before the
# browser has decoded it (cmd/measureaudio, internal/sound/clip_js.go)
env -u GOOS -u GOARCH go run ./cmd/measureaudio "$S" > "$OUT/ljodmaal.json"
# the loading picture (web/loading.js) draws its staff in Leland
cp web/loading.js web/puff-worker.js assets/fonts/Leland/Leland.otf "$OUT/"
# the name's and the button's fonts, the game's own
cp assets/fonts/hus/Ubuntu-M.ttf "$OUT/"
[ ! -f assets/fonts/hus/UnionGothic-Logo.ttf ] ||
	cp assets/fonts/hus/UnionGothic-Logo.ttf "$OUT/"
# the icon, for a phone's home screen
cp web/manifest.json "$OUT/"
env -u GOOS -u GOARCH go run ./cmd/icon build/icon-1024.png # the clef of the name, puffed, on a staff (internal/game/icon.go); for this machine, not the web
# a phone rounds the corners itself and fills see-through ones with black:
# the square without the Mac's margin, on its own paper colour
env -u GOOS -u GOARCH go run ./cmd/icon -flat build/icon-1024.png "$OUT"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$OUT/"
cp web/index.html "$OUT/"
# a new name for every build, so a browser never runs an old one from its cache
V=$(cat "$OUT/main.wasm.gz" "$OUT/main-touch.wasm.gz" | shasum | cut -c1-12)
sed -i '' -e "s|\"./main.wasm.gz\"|\"./main.wasm.gz?v=$V\"|" -e "s|\"./main-touch.wasm.gz\"|\"./main-touch.wasm.gz?v=$V\"|" -e "s|\"./loading.js\"|\"./loading.js?v=$V\"|" "$OUT/index.js"
sed -i '' "s|\"./ljod.js\"|\"./ljod.js?v=$V\"|" "$OUT/index.js"
sed -i '' -e "s|\"./index.js\"|\"./index.js?v=$V\"|" -e "s|\"./loading.js\"|\"./loading.js?v=$V\"|" -e "s|\"./account.js\"|\"./account.js?v=$V\"|" "$OUT/index.html"
sed -i '' "s|\"./puff-worker.js\"|\"./puff-worker.js?v=$V\"|" "$OUT/loading.js"
# the game is kept on the device (web/sw.js) until a new build is out: the
# fingerprint of every file of the build tells them apart
VER=$(cd "$OUT" && find . -type f | LC_ALL=C sort | xargs cat | shasum | cut -c1-12)
# the files the page asks for with ?v= are kept under that address
VERSIONED='(index|loading|account|ljod|puff-worker)\.js'
VERSIONED="$VERSIONED|main(-touch)?\.wasm\.gz"
FILES=$(cd "$OUT" && find . -type f ! -name index.html | LC_ALL=C sort \
	| sed -E "s#^(\./($VERSIONED))\$#\1?v=$V#" \
	| sed 's|.*|"&"|' | paste -sd, -)
sed -e "s|__VERSION__|$VER|" -e "s|__FILES__|[$FILES]|" web/sw.js > "$OUT/sw.js"
sed -i '' "s|<meta charset=\"utf-8\">|<meta charset=\"utf-8\">\\
<meta name=\"gehoer-versjon\" content=\"$VER\">|" "$OUT/index.html"
echo "Built $OUT"
