#!/bin/sh
# Shows whether a change that should change nothing, such as comments
# rewritten or lines folded, leaves every program the same: builds them
# with the code of <base> and with the code here, as it stands, committed
# or not, and compares them byte for byte.
#
#	scripts/program-diff.sh <base>      for example origin/main
#
# Compared are every program and every package's tests, for a mouse and
# for fingers; the library for Android; and what TinyGo makes of the game
# for the browser. The last two only where the tools are installed: it
# says so when they are not. Exit 0: all are the same. Exit 1: some
# differ, and are named. Any other exit: the comparison was not made.
#
# Plain builds would differ by where the lines break, so both sides are
# built from copies of the Go files with that evened out (evenout.go
# tells how), without symbols. A new name, or a function moved to
# another place, does make another program: for a move, read
# git diff --color-moved instead.
#
# Only the Go files are taken from <base>. If another file that a build
# may read has changed too, it is named, and must be judged by eye.
set -e
[ $# = 1 ] || {
	echo "usage: scripts/program-diff.sh <base>" >&2
	exit 2
}
cd "$(dirname "$0")/.."
BASE=$(git rev-parse --verify --quiet "$1^{commit}") || {
	echo "program-diff.sh: no commit called $1" >&2
	exit 2
}
TMP=$(mktemp -d "${TMPDIR:-/tmp}/program-diff.XXXXXX")
# COMPARED is set once there is an answer. Before that, a command that
# fails ends this through set -e, often with 1, which would read as
# "some differ": cleanup makes it 2
COMPARED=
cleanup() {
	status=$?
	[ $status != 1 ] || [ -n "$COMPARED" ] || status=2
	trap - EXIT
	rm -rf "$TMP"
	exit $status
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

go build -o "$TMP/evenout" scripts/evenout.go || exit 2

# the tools for Android and the browser, or empty
NDK=$(ls -d "${ANDROID_HOME:-$HOME/Library/Android/sdk}"/ndk/* \
	2>/dev/null | sort -V | tail -1)
[ -n "$NDK" ] || echo "Android is left out: no NDK here"
OPT=
if command -v tinygo >/dev/null && command -v em-config >/dev/null; then
	OPT=$(em-config LLVM_ROOT)/opt
fi
[ -x "$OPT" ] || {
	OPT=
	echo "the browser is left out: no TinyGo and Emscripten here"
}
RAYLIB=$(go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib)
[ -z "$NDK" ] || go run ./cmd/patchraylib || exit 2

# For TinyGo, which cannot be told to read other files than those here:
# a copy of the folder, with raylib-go as build-wasm.sh mends it.
if [ -n "$OPT" ]; then
	mkdir "$TMP/tiny"
	git ls-files -z -co --exclude-standard | xargs -0 ls -d 2>/dev/null |
		tar -cf - -T - 2>/dev/null | tar -xf - -C "$TMP/tiny"
	mkdir -p "$TMP/tiny/build"
	cp -R "$RAYLIB" "$TMP/tiny/build/tinyrl"
	chmod -R u+w "$TMP/tiny/build/tinyrl"
	for f in "$TMP"/tiny/build/tinyrl/*.go; do
		sed 's/C\.bool(/C._Bool(/g' "$f" > "$TMP/mended"
		cp "$TMP/mended" "$f"
	done
	cp go.mod "$TMP/tiny/build/tiny.mod"
	cp go.sum "$TMP/tiny/build/tiny.sum"
	R=github.com/gen2brain/raylib-go/raylib
	echo "replace $R => ./build/tinyrl" >> "$TMP/tiny/build/tiny.mod"
fi

# build <before|after> <commit or ->: every program, into $TMP/<side>.
# Both sides are built in the same places, so that no path differs. Each
# step says || return: sh does not heed set -e in a function whose
# failing is asked about, as below.
build() {
	side=$TMP/$1
	rm -rf "$TMP/even"
	"$TMP/evenout" "$2" "$TMP/even" || return
	set -- "$2" -trimpath -buildvcs=false "-overlay=$TMP/even/overlay.json"
	commit=$1
	shift
	for tags in mouse touch; do
		mkdir -p "$side/$tags"
		go build "$@" "-ldflags=-buildid= -s -w" -tags $tags \
			-o "$side/$tags/" ./... || return
		# one by one, since two packages' tests may share a name
		tested=$(go list "-overlay=$TMP/even/overlay.json" -tags $tags \
			-f '{{if .TestGoFiles}}{{.ImportPath}}{{end}}' \
			./...) || return
		for p in $tested; do
			go test -c -vet=off "$@" "-ldflags=-buildid= -s -w" \
				-tags $tags "$p" -o \
				"$side/$tags/$(echo "$p" | tr / -).test" ||
				return
		done
	done
	[ -z "$NDK" ] || (
		BIN=$(ls -d "$NDK"/toolchains/llvm/prebuilt/*/bin)
		LD="-buildid= -s -w -extldflags=-Wl,--build-id=none"
		export CC="$BIN/aarch64-linux-android30-clang"
		export CGO_ENABLED=1 GOOS=android GOARCH=arm64
		# both sides with raylib-go as it is patched here
		GLUE=$PWD/build/raylib-android/external/android/native_app_glue
		export CGO_CFLAGS="-I$GLUE"
		go build -modfile=build/android.mod "$@" \
			-buildmode=c-shared "-ldflags=$LD" \
			-o "$side/android.so" ./cmd/gehoer
	) || return
	[ -n "$OPT" ] || return 0
	# a Go file that only the other side has must not lie there
	find "$TMP/tiny" -name '*.go' -not -path '*/build/*' -delete
	"$TMP/evenout" -nomarks "$commit" "$TMP/tiny" || return
	for tags in mouse touch; do
		(
			cd "$TMP/tiny"
			GOFLAGS=-modfile=build/tiny.mod tinygo build \
				-tags "tinyweb custommalloc $tags" -no-debug \
				-target=wasip1 -buildmode=c-shared \
				-scheduler=none -opt=2 -o "$TMP/game.bc" \
				./cmd/gehoer
		) || return
		# as text, without the notes for a debugger: they name
		# TinyGo's temporary folder
		"$OPT" -strip-debug -S "$TMP/game.bc" -o "$TMP/game.ll" ||
			return
		grep -v '^\^\|^; ModuleID' "$TMP/game.ll" \
			> "$side/browser-$tags.ll" || return
	done
}
for side in before after; do
	commit=$BASE
	[ $side = before ] || commit=-
	echo "$side: building"
	build $side "$commit" > "$TMP/log" 2>&1 || {
		grep -v 'ld: warning' "$TMP/log" | tail -20 >&2
		exit 2
	}
done

changed=$(git diff --name-only "$BASE" -- . ':!*.go' ':!*.md' ':!docs' \
	':!.github')
[ -z "$changed" ] || {
	echo "changed too, and not compared here:"
	echo "$changed" | sed 's/^/  /'
}
s=0
diff -rq "$TMP/before" "$TMP/after" > "$TMP/differ" || s=$?
[ $s -le 1 ] || exit 2
n=$(find "$TMP/after" -type f | wc -l | tr -d ' ')
[ $s = 1 ] || {
	echo "$n of $n programs the same"
	exit 0
}
echo "of $n programs these differ:"
sed -e "s|^Files .* and $TMP/after/\(.*\) differ\$|  \1|" \
	-e "s|^Only in $TMP/\([a-z]*\)/*\(.*\): \(.*\)|  \2/\3 (only \1)|" \
	"$TMP/differ"
COMPARED=1
exit 1
