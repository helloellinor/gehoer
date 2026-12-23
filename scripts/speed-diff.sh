#!/bin/sh
# Shows whether a change makes the game slower in the browser: builds the
# page as a phone gets it with the code of <base> and with the code here,
# as it stands, committed or not, and times every screen of both in turn,
# as an iPhone 8 (cmd/devtools/against.go).
#
#	scripts/speed-diff.sh <base>      for example origin/main
#
# Exit 0: nothing is slower by more than the noise. Exit 1: something is,
# and is named. Any other exit: the comparison was not made, or the
# machine was too unsteady to tell.
#
# <base> must be bbb70c8 or later: that is the oldest one tried. It is
# checked out and built in a worktree of its own, in a new temporary
# folder of some 500 MB. That folder is removed at the end, also when
# this is stopped with Ctrl-C or kill. The build of the code here stays,
# in build/tinyweb-trad-ut-touch. A build takes one to four minutes, and
# the timing four, or eight when something seems slower. Nothing else
# heavy should run on the machine meanwhile.
set -e
[ $# = 1 ] || {
	echo "usage: scripts/speed-diff.sh <base>" >&2
	exit 2
}
cd "$(dirname "$0")/.."
ROOT=$PWD
BASE=$(git rev-parse --verify --quiet "$1^{commit}") || {
	echo "speed-diff.sh: no commit called $1" >&2
	exit 2
}
# the page a phone gets, as scripts/package-web.sh builds it
export TINYWEB_THREADS=1 TINYWEB_TOUCH=1
PAGE=build/tinyweb-trad-ut-touch

TMP=$(mktemp -d "${TMPDIR:-/tmp}/speed-diff.XXXXXX")
WT=$TMP/base
CHILD=
# below <pid>: every process started by it, and by those again
below() {
	for p in $(pgrep -P "$1"); do
		echo "$p"
		(below "$p")
	done
}
# COMPARED is set once there is an answer. Before that, a command that
# fails ends this through set -e, often with 1, which would read as
# "something is slower": cleanup makes it 2
COMPARED=
cleanup() {
	status=$?
	[ $status != 1 ] || [ -n "$COMPARED" ] || status=2
	trap - EXIT
	trap '' INT TERM HUP # let the cleaning up finish
	cd "$ROOT"           # out of the worktree about to go
	if [ -n "$CHILD" ]; then
		# devtools closes its browser before it ends; a build does
		# not stop the compilers it has started, so they come after
		started=$(below "$CHILD")
		kill "$CHILD" 2>/dev/null || true
		wait "$CHILD" 2>/dev/null || true
		[ -z "$started" ] || kill $started 2>/dev/null || true
	fi
	[ ! -e "$WT" ] || git worktree remove --force "$WT" || true
	rm -rf "$TMP"
	exit $status
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

# run <command …>: in the background and waited for, since sh answers a
# signal during wait, but not before a command in front has ended
run() {
	"$@" &
	CHILD=$!
	s=0
	wait "$CHILD" || s=$?
	CHILD=
	return $s
}

# build: the page of the folder this is run in, or stop
build() {
	run sh scripts/build-wasm.sh > "$TMP/log" 2>&1 || {
		tail -20 "$TMP/log" >&2
		exit 2
	}
}

echo "building this"
build

echo "building base"
run git worktree add --quiet --detach "$WT" "$BASE" || exit 2
# what git does not bring: the submodules, at the commits <base> has;
# and the files git ignores, the licensed fonts and the baked pictures,
# so both pages have the same ones
run sh scripts/submodules-at.sh "$BASE" "$WT" || exit 2
git ls-files -z --others --ignored --exclude-standard assets \
	> "$TMP/ignored"
tar -cf "$TMP/ignored.tar" --null -T "$TMP/ignored"
tar -xf "$TMP/ignored.tar" -C "$WT"
rm "$TMP"/*.tar
# an older build-wasm.sh stops while a page is packed in any folder of
# this machine, unless its copy of the baked pictures is there already
mkdir -p "$WT/build/tinyweb"
cp -R "$WT/assets/baked" "$WT/build/tinyweb/bakt"
# raylib as it is built here, when both build the same one
if git diff --quiet "$BASE" -- cmd/fetchraylib scripts/toolchain.sh; then
	mkdir -p "$WT/build/tinyweb"
	cp -R build/raylib-5.5 "$WT/build/"
	cp -R build/tinyweb/rl-trad "$WT/build/tinyweb/"
fi
cd "$WT"
build
cd "$ROOT"

run go build -o "$TMP/devtools" ./cmd/devtools || exit 2
s=0
run "$TMP/devtools" -iphone8 -against "$WT/$PAGE" "$PAGE" || s=$?
COMPARED=1
exit $s
