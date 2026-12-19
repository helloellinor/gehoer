#!/bin/sh
# The browser build with TinyGo (Sak 206): Go and raylib in one
# WebAssembly program, no bridge through JavaScript between them.
# Out: build/tinyweb-ut/ (index.html, .js, .wasm, .data).
#
# The way: TinyGo writes the game as LLVM bitcode; its data layout and
# target are set to Emscripten's; irfix (cmd/irfix) mends its calls
# into C so a struct goes as clang's C does; Emscripten builds raylib
# and binds it all with the start (web/wasm/). Needs tinygo and emcc,
# of the versions in scripts/toolchain.sh.
set -e
cd "$(dirname "$0")/.."

# TinyGo and Emscripten of the versions pinned in scripts/toolchain.sh,
# or stop: another version makes another program than the one tested.
# TINYWEB_ANY_TOOLCHAIN=1 goes on with whatever is installed.
. scripts/toolchain.sh
for tool in tinygo emcc; do
	command -v $tool >/dev/null || {
		echo "build-wasm.sh: $tool is not installed" >&2
		exit 1
	}
done
TINYGO_HAS=$(tinygo version | awk '{print $3}')
# Homebrew's Emscripten says 7.0.5-git, emsdk's 7.0.5: the same release
EMSCRIPTEN_HAS=$(emcc -dumpversion)
EMSCRIPTEN_HAS=${EMSCRIPTEN_HAS%-git}
pinned() { # pinned <name> <installed> <pinned>
	[ "$2" = "$3" ] && return
	if [ -n "$TINYWEB_ANY_TOOLCHAIN" ]; then
		echo "build-wasm.sh: $1 $2, not $3 as pinned" \
			"(TINYWEB_ANY_TOOLCHAIN is set)" >&2
		return
	fi
	echo "build-wasm.sh: $1 $2 is installed; the build is pinned to" \
		"$3 (scripts/toolchain.sh)." >&2
	echo "Install $1 $3, or set TINYWEB_ANY_TOOLCHAIN=1 to try" \
		"this one (never for what is published)." >&2
	exit 1
}
pinned TinyGo "$TINYGO_HAS" "$TINYGO_VERSION"
pinned Emscripten "$EMSCRIPTEN_HAS" "$EMSCRIPTEN_VERSION"

B=build/tinyweb
OUT=build/tinyweb-ut
RL=build/raylib-5.5/src
# llvm-dis and llvm-as, to mend TinyGo's IR as text: Emscripten's own
# (Homebrew's has them, what is published is built with those), or,
# where its LLVM has none (emsdk's), those on the PATH, of an LLVM at
# least as new as TinyGo's (CI)
LLVM=$(em-config LLVM_ROOT)
if [ ! -x "$LLVM/llvm-as" ] || [ ! -x "$LLVM/llvm-dis" ]; then
	command -v llvm-as >/dev/null && command -v llvm-dis >/dev/null || {
		echo "build-wasm.sh: no llvm-as and llvm-dis in $LLVM" \
			"(em-config LLVM_ROOT) nor on the PATH" >&2
		exit 1
	}
	LLVM=$(dirname "$(command -v llvm-as)")
	echo "build-wasm.sh: llvm-as and llvm-dis from $LLVM" >&2
fi
T=$(tinygo env TINYGOROOT)
# TINYWEB_THREADS=1: the sound on a thread of its own (AudioWorklet),
# its start waited for in main (Asyncify, for these functions only)
RLD=rl
THREADS=
if [ -n "$TINYWEB_THREADS" ]; then
	RLD=rl-trad
	OUT=build/tinyweb-trad-ut
	THREADS="-pthread -sWASM_WORKERS -sAUDIO_WORKLET"
	THREADS="$THREADS -DMA_ENABLE_AUDIO_WORKLETS"
	THREADS="$THREADS -DGEHOER_THREADS"
	BIND="-sASYNCIFY -sASYNCIFY_ONLY=@web/wasm/asyncify-only.txt"
	BIND="$BIND -sINITIAL_MEMORY=320MB"
fi
# For trying what makes it faster (measured on the phone, Sak 206):
# TINYWEB_FIXED_MEMORY=<MB>: memory of a set size that never grows. With
#   threads and memory that can grow, the page's own code checks at
#   every reach into memory whether it has grown.
# TINYWEB_LTO=1: raylib and the game optimized as one program (-O3,
#   -flto), so a small raylib function can be laid into its caller.
#   DOES NOT START (tried 2026-12-13): what Go asks of WASI
#   (fd_prestat_get and five more) is then not found by the page, also
#   with each given its true name in the IR.
MEMORY=-sALLOW_MEMORY_GROWTH
OPT=-O2
if [ -n "$TINYWEB_FIXED_MEMORY" ]; then
	MEMORY="-sINITIAL_MEMORY=${TINYWEB_FIXED_MEMORY}MB"
	BIND=$(echo "$BIND" | sed 's/ -sINITIAL_MEMORY=[0-9]*MB//')
fi
if [ -n "$TINYWEB_LTO" ]; then
	OPT="-O3 -flto"
	RLD="$RLD-lto"
fi
# TINYWEB_TOUCH=1: laid out for fingers, as on a phone (the touch tag)
TAGS='tinyweb custommalloc'
# with threads: Go's kernels on C's workers too (Sak 235); the
# threads are made ready before the game starts, so none waits
if [ -n "$TINYWEB_THREADS" ]; then
	TAGS="$TAGS workers"
	THREADS="$THREADS -sPTHREAD_POOL_SIZE=7"
fi
# TINYWEB_MEASURE=1: the parts of every slow frame are timed and named
# (internal/look/measure_on.go), and all is sent back to the server
# (report.js)
if [ -n "$TINYWEB_MEASURE" ]; then
	TAGS="$TAGS measure"
	TINYWEB_FLAGS="$TINYWEB_FLAGS --pre-js web/wasm/report.js"
	TINYWEB_FLAGS="$TINYWEB_FLAGS --profiling-funcs"
fi
if [ -n "$TINYWEB_TOUCH" ]; then
	TAGS="$TAGS touch"
	OUT="$OUT-touch"
fi
mkdir -p "$B/$RLD" "$OUT"
# raylib 5.5's source, fetched when it is not here, with the two lines
# the game needs otherwise (the canvas in the screen's pixels; the
# sound's device handed to the page): cmd/fetchraylib tells of them
go run ./cmd/fetchraylib

# raylib for the web, once (its objects are kept)
for f in rcore rshapes rtextures rtext utils rmodels raudio; do
	[ -f "$B/$RLD/$f.o" ] && continue
	emcc -c $OPT $THREADS -DPLATFORM_WEB -DGRAPHICS_API_OPENGL_ES2 \
		-I"$RL" -I"$RL/external/glfw/include" "$RL/$f.c" -o "$B/$RLD/$f.o"
done

# raylib-go as TinyGo can read it: C.bool is a macro to TinyGo, so the
# five places it is used say C._Bool, C's own type (fetched first: on a
# fresh machine the module is not yet in Go's cache)
go mod download github.com/gen2brain/raylib-go/raylib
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
	-o "$B/gehoer.bc" ./cmd/gehoer
go build -o "$B/irfix" ./cmd/irfix
# its Go heap moved to a piece of its own (web/wasm/heap.sed): by
# TinyGo's own way the heap runs from the program's end to the end of
# memory, where Emscripten's malloc gives raylib memory too
"$LLVM/llvm-dis" "$B/gehoer.bc" -o - |
	sed -e 's/i128:128-n32/i128:128-f128:64-n32/' \
		-e 's/wasm32-unknown-wasip1/wasm32-unknown-emscripten/' \
		-f web/wasm/heap.sed > "$B/gehoer.ll"
grep -q '@gehoer_go_heap_base' "$B/gehoer.ll" || {
	echo "did not find the Go heap in the bitcode (heap.sed)" >&2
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
	echo 'void *irfix_namn[] = {'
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
"$B/irfix" "$B/gehoer.ll" "$B/sanning.ll" "$B/gehoer-fiksa.ll"
"$LLVM/llvm-as" "$B/gehoer-fiksa.ll" -o "$B/gehoer-fiksa.bc"

# The baked pictures: bake-assets.sh empties assets/baked and fills it
# again over some minutes, and another session may be at that right
# now. A copy is kept here, taken only when the folder is whole (the
# check file bake-assets.sh writes last is not known here: a hundred
# pictures or more is taken as whole), and the build uses the copy.
BAKED="$B/bakt"
if [ "$(ls assets/baked 2>/dev/null | wc -l)" -ge 100 ] &&
	! pgrep -f 'bake-assets.sh|package-web.sh' >/dev/null; then
	rm -rf "$BAKED"
	cp -R assets/baked "$BAKED"
fi
[ -d "$BAKED" ] || { echo "no whole copy of assets/baked yet" >&2; exit 1; }

# bound together, the files laid in Emscripten's memory
emcc $OPT $THREADS $BIND -I"$RL" "$B/gehoer-fiksa.bc" \
	web/wasm/glue.c "$B/$RLD"/*.o \
	"$T/src/runtime/asm_tinygowasm.S" \
	--js-library web/wasm/wasi.js ${TINYWEB_FLAGS} \
	--pre-js web/wasm/platform.js \
	--shell-file web/wasm/shell.html \
	-sUSE_GLFW=3 $MEMORY -sSTACK_SIZE=1MB \
	-sEXPORTED_RUNTIME_METHODS=HEAPF32 \
	--preload-file assets/fonts@assets/fonts \
	--preload-file assets/piano@assets/piano \
	--preload-file "$BAKED"@assets/baked \
	--preload-file assets/lyd.wav@assets/lyd.wav \
	--preload-file external/smufl/metadata@external/smufl/metadata \
	-o "$OUT/index.html"
# the voice is fetched after the game has started (web/wasm/platform.js,
# Sak 257), from stemme/ beside the page, by the list in it
rm -rf "$OUT/stemme"
cp -R assets/stemme "$OUT/stemme"
ls assets/stemme > "$OUT/stemme/liste.txt"
ls -la "$OUT"
