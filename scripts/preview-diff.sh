#!/bin/sh
# Shows what a change does to the screens: draws every shot of
# cmd/preview with the code of <base> and with the code here, as it
# stands, committed or not, and compares them.
#
#	scripts/preview-diff.sh <base>      for example origin/main
#
# All three layouts are drawn, light and dark. Exit 0: every picture is
# the same, to the pixel. Exit 1: some differ, and each of those lies in
# build/preview-diff/side-by-side, <base> to the left. Any other exit:
# the comparison was not made.
#
# <base> must be f2958ca or later: before it, two runs of the same code
# gave different pictures. The display must be awake; it is kept so
# while this runs. One thing is done at a time, and GOFLAGS=-p=2 makes
# the builds lighter too.
#
# <base> is checked out in a worktree of its own, in a new temporary
# folder. That worktree is the only one removed, also when this is
# stopped with Ctrl-C.
set -e
[ $# = 1 ] || {
	echo "usage: scripts/preview-diff.sh <base>" >&2
	exit 2
}
cd "$(dirname "$0")/.."
ROOT=$PWD
BASE=$(git rev-parse --verify --quiet "$1^{commit}") || {
	echo "preview-diff.sh: no commit called $1" >&2
	exit 2
}
# the licensed fonts, or stop
(. scripts/fetch-fonts.sh) || exit 2
OUT=$ROOT/build/preview-diff
rm -rf "$OUT"
mkdir -p "$OUT"

TMP=$(mktemp -d "${TMPDIR:-/tmp}/preview-diff.XXXXXX")
WT=$TMP/base
CHILD=
# COMPARED is set once there is an answer. Before that, a command that
# fails ends this through set -e, often with 1, which would read as
# "some differ": cleanup makes it 2
COMPARED=
cleanup() {
	status=$?
	[ $status != 1 ] || [ -n "$COMPARED" ] || status=2
	trap - EXIT
	trap '' INT TERM HUP # let the cleaning up finish
	cd "$ROOT"           # out of the worktree about to go
	if [ -n "$CHILD" ]; then
		kill "$CHILD" 2>/dev/null || true
		wait "$CHILD" 2>/dev/null || true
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

# the display kept awake, till this script ends
if command -v caffeinate >/dev/null; then
	caffeinate -d -w $$ &
fi

run git worktree add --quiet --detach "$WT" "$BASE"
# what git does not bring: the submodules, at the commits <base> has;
# and the files git ignores, the licensed fonts and the baked pictures,
# so both sides are drawn with the same ones
run sh scripts/submodules-at.sh "$BASE" "$WT" || exit 2
git ls-files -z --others --ignored --exclude-standard assets \
	> "$TMP/ignored"
tar -cf "$TMP/ignored.tar" --null -T "$TMP/ignored"
tar -xf "$TMP/ignored.tar" -C "$WT"

# shoot <before|after>: every picture of the code in the folder this is
# run in, by programs built from it
shoot() {
	echo "$1: building"
	run go build -buildvcs=false -o "$TMP/$1-mac" ./cmd/preview
	run go build -buildvcs=false -tags touch -o "$TMP/$1-touch" \
		./cmd/preview
	for theme in light dark; do
		dark=
		[ $theme = light ] || dark=1
		# made here: an older cmd/preview does not make it
		mkdir -p "$OUT/$1/$theme"
		for layout in mac lying upright; do
			echo "$1: $theme, $layout"
			bin=$TMP/$1-touch
			[ $layout != mac ] || bin=$TMP/$1-mac
			run env PREVIEW_DARK=$dark "$bin" \
				"$OUT/$1/$theme" $layout > "$TMP/log" 2>&1 || {
				# without what raylib tells of itself
				grep -v '^INFO' "$TMP/log" | head -20 >&2
				exit 2
			}
		done
	done
}
cd "$WT"
shoot before
cd "$ROOT"
shoot after

run go build -buildvcs=false -o "$TMP/compare" ./cmd/previewcompare
differ=0
for theme in light dark; do
	echo "$theme:"
	s=0
	run "$TMP/compare" "$OUT/before/$theme" "$OUT/after/$theme" \
		"$OUT/side-by-side/$theme" > "$TMP/report" || s=$?
	# only what differs, and the sum
	grep -v ': identical$' "$TMP/report" || true
	[ $s -le 1 ] || exit 2
	[ $s = 0 ] || differ=1
done
[ $differ = 0 ] || echo "side by side: build/preview-diff/side-by-side"
COMPARED=1
exit $differ
