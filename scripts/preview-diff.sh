#!/bin/sh
# Shows what a change does to the screens: draws every shot of
# cmd/preview with the code of <base> and with the code here, as it
# stands, committed or not, and compares them.
#
#	scripts/preview-diff.sh <base>      for example origin/main
#	scripts/preview-diff.sh <base> <head>
#
# With <head>, that commit is drawn in place of the code here. GitHub
# runs this too, where no display is needed (.github/workflows/
# pictures.yml).
#
# All three layouts are drawn, light and dark; PREVIEW_LAYOUTS=mac, or
# "lying upright", draws only those. Exit 0: every picture is the same,
# to the pixel. Exit 1: some differ, and each of those lies in
# build/preview-diff/side-by-side, <base> to the left. Any other exit:
# the comparison was not made.
#
# With PREVIEW_FRAMES=1 no picture is taken. What a frame costs is
# measured in place of it, on some of the screens (cmd/preview/
# measure.go): <base>, the change, <base>, the change, so that the two
# runs of the same code tell how much is chance. Exit 0 then says only
# that it was measured. Both must have cmd/preview/measure.go.
#
# <base> must be f2958ca or later: before it, two runs of the same code
# gave different pictures. The display must be awake; it is kept so
# while this runs. One thing is done at a time, and GOFLAGS=-p=2 makes
# the builds lighter too.
#
# Each commit named is checked out in a worktree of its own, in a new
# temporary folder. Those worktrees are the only ones removed, also when
# this is stopped with Ctrl-C.
set -e
[ $# = 1 ] || [ $# = 2 ] || {
	echo "usage: scripts/preview-diff.sh <base> [<head>]" >&2
	exit 2
}
cd "$(dirname "$0")/.."
ROOT=$PWD
LAYOUTS=${PREVIEW_LAYOUTS:-mac lying upright}
commit() {
	git rev-parse --verify --quiet "$1^{commit}" || {
		echo "preview-diff.sh: no commit called $1" >&2
		exit 2
	}
}
BASE=$(commit "$1")
HEAD=
[ $# = 1 ] || HEAD=$(commit "$2")
# the licensed fonts, or stop
(. scripts/fetch-fonts.sh) || exit 2
OUT=$ROOT/build/preview-diff
rm -rf "$OUT"
mkdir -p "$OUT"

TMP=$(mktemp -d "${TMPDIR:-/tmp}/preview-diff.XXXXXX")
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
	for wt in "$TMP/base" "$TMP/head"; do
		[ ! -e "$wt" ] || git worktree remove --force "$wt" || true
	done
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

git ls-files -z --others --ignored --exclude-standard assets \
	> "$TMP/ignored"
tar -cf "$TMP/ignored.tar" --null -T "$TMP/ignored"

# place <commit> <folder>: its files, and what git does not bring: the
# submodules, at the commits it has; and the files git ignores, the
# licensed fonts and the baked pictures, so both sides are drawn with the
# same ones
place() {
	run git worktree add --quiet --detach "$2" "$1"
	run sh scripts/submodules-at.sh "$1" "$2" || exit 2
	tar -xf "$TMP/ignored.tar" -C "$2"
}
place "$BASE" "$TMP/base"
AFTER=$ROOT
if [ -n "$HEAD" ]; then
	AFTER=$TMP/head
	place "$HEAD" "$AFTER"
fi

# build <before|after>: cmd/preview as it is in the folder this is run in
build() {
	echo "$1: building"
	case $LAYOUTS in *mac*)
		run go build -buildvcs=false -o "$TMP/$1-mac" ./cmd/preview
		;;
	esac
	case $LAYOUTS in *lying* | *upright*)
		run go build -buildvcs=false -tags touch \
			-o "$TMP/$1-touch" ./cmd/preview
		;;
	esac
}

# preview <before|after> <light|dark> <layout> <folder>: runs that build,
# from the code it was built from. What it says is in $TMP/log
preview() {
	dark=
	[ $2 = light ] || dark=1
	bin=$TMP/$1-touch
	[ $3 != mac ] || bin=$TMP/$1-mac
	# made here: an older cmd/preview does not make it
	mkdir -p "$4"
	# cmd/preview saves in a HOME of its own, which Linux would pass by
	# where XDG_CONFIG_HOME is set
	run env PREVIEW_DARK=$dark XDG_CONFIG_HOME= "$bin" "$4" $3 \
		> "$TMP/log" 2>&1 || {
		# without what raylib tells of itself
		grep -v '^INFO' "$TMP/log" | head -20 >&2
		exit 2
	}
}

# shoot <before|after>: every picture of that build
shoot() {
	for theme in light dark; do
		for layout in $LAYOUTS; do
			echo "$1: $theme, $layout"
			preview $1 $theme $layout "$OUT/$1/$theme"
		done
	done
}

# measure <before|after>: what a frame of that build costs, added to
# $TMP/frames as lines of: which, layout, shot, allocations, bytes, ms
measure() {
	for layout in $LAYOUTS; do
		preview $1 light $layout "$TMP/none"
		grep '^frame ' "$TMP/log" > "$TMP/lines" || {
			echo "preview-diff.sh: $1 cannot measure frames" >&2
			exit 2
		}
		while read -r _ line; do
			echo "$1 $line"
		done < "$TMP/lines" >> "$TMP/frames"
	done
}

if [ -n "$PREVIEW_FRAMES" ]; then
	for c in "$BASE" $HEAD; do
		git cat-file -e "$c:cmd/preview/measure.go" 2>/dev/null || {
			echo "preview-diff.sh: no measure.go in $c" >&2
			exit 2
		}
	done
fi
cd "$TMP/base"
build before
cd "$AFTER"
build after

if [ -n "$PREVIEW_FRAMES" ]; then
	for i in 1 2; do
		echo "measuring, round $i of 2"
		cd "$TMP/base"
		measure before
		cd "$AFTER"
		measure after
	done
	cd "$ROOT"
	echo "a frame, before and after, two runs of each:"
	awk '{
		k = $2 " " $3
		if (!(k in seen)) { seen[k] = 1; order[++n] = k }
		for (i = 4; i <= 6; i++) v[k, $1, i] = v[k, $1, i] " " $i
	}
	END {
		name[4] = "allocations"; name[5] = "bytes"; name[6] = "ms"
		for (j = 1; j <= n; j++) {
			print order[j]
			for (i = 4; i <= 6; i++)
				printf "  %-12s%s  ->  %s\n", name[i],
					v[order[j], "before", i],
					v[order[j], "after", i]
		}
	}' "$TMP/frames"
	COMPARED=1
	exit 0
fi

cd "$TMP/base"
shoot before
cd "$AFTER"
shoot after
cd "$ROOT"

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
