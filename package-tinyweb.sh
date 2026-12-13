#!/bin/sh
# The browser build with TinyGo (Sak 206): Go and raylib in one
# WebAssembly program, no bridge through JavaScript between them. The
# other web build (package-web.sh) is left as it is till this one is
# tried. Out: build/tinyweb-ut/ (index.html, .js, .wasm, .data).
#
# The way: TinyGo writes the game as LLVM bitcode; its data layout and
# target are set to Emscripten's; irfiks (cmd/irfiks) mends its calls
# into C so a struct goes as clang's C does; Emscripten builds raylib
# and binds it all with the start (web/tinyweb/). Needs tinygo, emcc.
set -e
cd "$(dirname "$0")"

B=build/tinyweb
OUT=build/tinyweb-ut
RL=build/raylib-5.5/src
LLVM=$(dirname "$(readlink -f "$(command -v emcc)")")/../libexec/llvm/bin
[ -x "$LLVM/llvm-as" ] || LLVM=$(brew --prefix emscripten)/libexec/llvm/bin
T=$(tinygo env TINYGOROOT)
# TINYWEB_TRAD=1: the sound on a thread of its own (AudioWorklet),
# its start waited for in main (Asyncify, for these functions only)
RLD=rl
TRAD=
if [ -n "$TINYWEB_TRAD" ]; then
	RLD=rl-trad
	OUT=build/tinyweb-trad-ut
	TRAD="-pthread -sWASM_WORKERS -sAUDIO_WORKLET"
	TRAD="$TRAD -DMA_ENABLE_AUDIO_WORKLETS"
	TRAD="$TRAD -DGEHOER_TRAD"
	BIND="-sASYNCIFY -sASYNCIFY_ONLY=@web/tinyweb/ventar.txt"
	BIND="$BIND -sINITIAL_MEMORY=320MB"
fi
# For trying what makes it faster (measured on the phone, Sak 206):
# TINYWEB_FAST_MINNE=<MB>: memory of a set size that never grows. With
#   threads and memory that can grow, the page's own code checks at
#   every reach into memory whether it has grown.
# TINYWEB_LTO=1: raylib and the game optimized as one program (-O3,
#   -flto), so a small raylib function can be laid into its caller.
#   DOES NOT START (tried 2026-12-13): what Go asks of WASI
#   (fd_prestat_get and five more) is then not found by the page, also
#   with each given its true name in the IR.
MINNE=-sALLOW_MEMORY_GROWTH
OPT=-O2
if [ -n "$TINYWEB_FAST_MINNE" ]; then
	MINNE="-sINITIAL_MEMORY=${TINYWEB_FAST_MINNE}MB"
	BIND=$(echo "$BIND" | sed 's/ -sINITIAL_MEMORY=[0-9]*MB//')
fi
if [ -n "$TINYWEB_LTO" ]; then
	OPT="-O3 -flto"
	RLD="$RLD-lto"
fi
# TINYWEB_TOUCH=1: laid out for fingers, as on a phone (the touch tag)
TAGS='tinyweb custommalloc'
# TINYWEB_MAAL=1: the parts of every slow frame are timed and named
# (game/maal_paa.go), and all is sent back to the server (meld.js)
if [ -n "$TINYWEB_MAAL" ]; then
	TAGS="$TAGS maal"
	TINYWEB_FLAGG="$TINYWEB_FLAGG --pre-js web/tinyweb/meld.js"
	TINYWEB_FLAGG="$TINYWEB_FLAGG --profiling-funcs"
fi
if [ -n "$TINYWEB_TOUCH" ]; then
	TAGS="$TAGS touch"
	OUT="$OUT-touch"
fi
mkdir -p "$B/$RLD" "$OUT"
# raylib sizes the canvas to the page's points; one line in
# build/raylib-5.5 is mended by hand so it is the screen's own pixels
# (sharp on a Retina screen and a phone); checked here
if ! grep -q 'the canvas as the page lays it out' \
	"$RL/platforms/rcore_web.c"; then
	echo "rcore_web.c manglar rettinga (lerret i skjermpunkt)" >&2
	exit 1
fi
# miniaudio 0.11.21 (in raylib 5.5) forgets to hand the page its device
# when the sound has a thread of its own, and stops at the first tap:
# the line is mended by hand in build/raylib-5.5; checked here
if [ -n "$TINYWEB_TRAD" ] &&
	! grep -q 'pDevice:  \$1' "$RL/external/miniaudio.h"; then
	echo "miniaudio.h manglar rettinga (pDevice i track_device)" >&2
	exit 1
fi

# raylib for the web, once (its objects are kept)
for f in rcore rshapes rtextures rtext utils rmodels raudio; do
	[ -f "$B/$RLD/$f.o" ] && continue
	emcc -c $OPT $TRAD -DPLATFORM_WEB -DGRAPHICS_API_OPENGL_ES2 \
		-I"$RL" -I"$RL/external/glfw/include" "$RL/$f.c" -o "$B/$RLD/$f.o"
done

# raylib-go as TinyGo can read it: C.bool is a macro to TinyGo, so the
# five places it is used say C._Bool, C's own type
R=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
rm -rf build/tinyrl
cp -R "$R" build/tinyrl
chmod -R u+w build/tinyrl
for f in build/tinyrl/*.go; do
	grep -q 'C\.bool(' "$f" || continue
	sed 's/C\.bool(/C._Bool(/g' "$f" > "$f.ny"
	mv "$f.ny" "$f"
done
cp go.mod build/tiny.mod
cp go.sum build/tiny.sum
printf '\nreplace github.com/gen2brain/raylib-go/raylib => ./build/tinyrl\n' \
	>> build/tiny.mod

# the game as bitcode, set to Emscripten, its calls into C mended.
# custommalloc: TinyGo leaves malloc and free alone, so C's memory
# (raylib, the sound) is Emscripten's and never lies in the Go heap
GOFLAGS=-modfile=build/tiny.mod tinygo build -tags "$TAGS" \
	-target=wasip1 -buildmode=c-shared -scheduler=none -opt=2 \
	-o "$B/gehoer.bc" .
go build -o "$B/irfiks" ./cmd/irfiks
# its Go heap moved to a piece of its own (web/tinyweb/hage.sed): by
# TinyGo's own way the heap runs from the program's end to the end of
# memory, where Emscripten's malloc gives raylib memory too
"$LLVM/llvm-dis" "$B/gehoer.bc" -o - |
	sed -e 's/i128:128-n32/i128:128-f128:64-n32/' \
		-e 's/wasm32-unknown-wasip1/wasm32-unknown-emscripten/' \
		-f web/tinyweb/hage.sed > "$B/gehoer.ll"
grep -q '@gehoer_go_heap_base' "$B/gehoer.ll" || {
	echo "fann ikkje Go-hagen i bitkoden (hage.sed)" >&2
	exit 1
}
# the truth: how clang passes each raylib function the game calls, from
# a file that names them all (raylib.h and rlgl.h)
{
	echo '#include <stdio.h>'
	echo '#include <stdlib.h>'
	echo '#include <string.h>'
	echo '#include "raylib.h"'
	echo '#include "rlgl.h"'
	echo 'void *irfiks_namn[] = {'
	grep -o '^declare [^@]*@[A-Za-z_][A-Za-z0-9_]*(' "$B/gehoer.ll" |
		sed 's/.*@\(.*\)(/\1/' | sort -u |
		while read -r f; do
			if grep -qE "[ *]$f\(" "$RL/raylib.h" "$RL/rlgl.h"; then
				echo "	(void *)$f,"
			fi
		done
	echo '};'
} > "$B/sanning.c"
emcc -S -emit-llvm -O0 -I"$RL" "$B/sanning.c" -o "$B/sanning.ll"
"$B/irfiks" "$B/gehoer.ll" "$B/sanning.ll" "$B/gehoer-fiksa.ll"
"$LLVM/llvm-as" "$B/gehoer-fiksa.ll" -o "$B/gehoer-fiksa.bc"

# The baked pictures: package-web.sh empties assets/bakt and fills it
# again over some minutes, and another session may be at that right
# now. A copy is kept here, taken only when the folder is whole (the
# check file package-web.sh writes last is not known here: a hundred
# pictures or more is taken as whole), and the build uses the copy.
BAKT="$B/bakt"
if [ "$(ls assets/bakt 2>/dev/null | wc -l)" -ge 100 ] &&
	! pgrep -f package-web.sh >/dev/null; then
	rm -rf "$BAKT"
	cp -R assets/bakt "$BAKT"
fi
[ -d "$BAKT" ] || { echo "ingen heil kopi av assets/bakt enno" >&2; exit 1; }

# bound together, the files laid in Emscripten's memory
emcc $OPT $TRAD $BIND -I"$RL" "$B/gehoer-fiksa.bc" \
	web/tinyweb/tinyweb.c "$B/$RLD"/*.o \
	"$T/src/runtime/asm_tinygowasm.S" \
	--js-library web/tinyweb/wasi.js ${TINYWEB_FLAGG} \
	--pre-js web/tinyweb/sida.js \
	--shell-file web/tinyweb/side.html \
	-sUSE_GLFW=3 $MINNE -sSTACK_SIZE=1MB \
	-sEXPORTED_RUNTIME_METHODS=HEAPF32 \
	--preload-file assets/fonts@assets/fonts \
	--preload-file assets/piano@assets/piano \
	--preload-file "$BAKT"@assets/bakt \
	--preload-file assets/lyd.wav@assets/lyd.wav \
	--preload-file assets/stemme@assets/stemme \
	--preload-file external/smufl/metadata@external/smufl/metadata \
	-o "$OUT/index.html"
ls -la "$OUT"
