#!/bin/sh
# The Mac round: everything that waited for a quiet Mac, in one go.
#
#	sh round.sh <repository> <results> [part ...]
#
# Parts, in this order when none is named:
#	icons	the chips' icons drawn anew, beside those in git
#	native	a frame on the Mac before and after #201 and #215
#	build	the browser pages the next two time
#	kinds	an iPhone 8 in Chrome, before #201 and after #215
#	metal	the same before and after #285, with the baked pictures
#		and without, where the shader lights all the metal
#	races	the race tests of the newest main, both layouts
#
# <repository> is a worktree of its own, on the newest main, with the
# licensed fonts and the baked pictures in assets/. Nothing is written in
# it but build/. Everything else lies in <results>. A part that fails
# does not stop the next. No sound, and no window is shown.
REPO=$(cd "$1" && pwd) || exit 2
mkdir -p "$2"
OUT=$(cd "$2" && pwd) || exit 2
shift 2
[ $# -gt 0 ] || set -- icons native build kinds metal races

K0=42d8a7b K1=3460fd9 # around #201
C0=1cd69c2 C1=c01865c # around #215
M0=b962f9f M1=bfa9ab6 # around #285
PAGE=build/tinyweb-trad-ut-touch
WT=$OUT/worktrees
mkdir -p "$WT"
! command -v caffeinate >/dev/null || caffeinate -dis -w $$ &

say() { echo "$(date +%H:%M:%S) $*" | tee -a "$OUT/summary.txt"; }

icons() {
	rm -rf "$OUT/icons"
	mkdir -p "$OUT/icons/git" "$OUT/icons/new" "$OUT/icons/extra"
	cp cmd/analyse/hus/sukker/*.png "$OUT/icons/git/"
	go run ./cmd/chipicons "$OUT/icons/extra" 96 || return 2
	for f in "$OUT"/icons/git/*.png; do
		n=$(basename "$f")
		cp "$OUT/icons/extra/$n" "$OUT/icons/new/" || return 2
	done
	go run ./cmd/previewcompare "$OUT/icons/git" "$OUT/icons/new" \
		"$OUT/icons/beside"
	[ $? -le 1 ] # icons that differ are an answer, and no fault
}

native() {
	PREVIEW_FRAMES=1 PREVIEW_LAYOUTS="mac upright" \
		scripts/preview-diff.sh $K0 $K1 || return 2
	PREVIEW_FRAMES=1 PREVIEW_LAYOUTS="mac upright" \
		scripts/preview-diff.sh $C0 $C1
}

# page <commit> [bare]: the page a phone gets, built from that commit
# in a worktree of its own; bare is without the baked pictures. One
# that is built already is kept.
page() {
	at=$WT/$1$2
	[ ! -s "$at/$PAGE/index.wasm" ] || return 0
	[ -e "$at" ] || git worktree add -q --detach "$at" "$1" || return 2
	sh scripts/submodules-at.sh "$1" "$at" || return 2
	git ls-files -z --others --ignored --exclude-standard assets \
		> "$OUT/ignored"
	tar -cf "$OUT/ignored.tar" --null -T "$OUT/ignored" &&
		tar -xf "$OUT/ignored.tar" -C "$at" || return 2
	mkdir -p "$at/build/tinyweb/bakt" "$at/assets/baked"
	if [ "$2" = bare ] || [ -z "$(ls "$at/assets/baked")" ]; then
		rm -rf "$at/assets/baked"
	fi
	# raylib as another commit here built it, when both build the same
	for other in "$WT"/*; do
		[ -d "$other/build/tinyweb/rl-trad" ] || continue
		[ ! -d "$at/build/raylib-5.5" ] || break
		git diff --quiet "$(git -C "$other" rev-parse HEAD)" "$1" \
			-- cmd/fetchraylib scripts || continue
		cp -R "$other/build/raylib-5.5" "$at/build/"
		cp -R "$other/build/tinyweb/rl-trad" "$at/build/tinyweb/"
	done
	(cd "$at" && TINYWEB_THREADS=1 TINYWEB_TOUCH=1 \
		sh scripts/build-wasm.sh) > "$OUT/build-$1$2.log" 2>&1 || {
		tail -20 "$OUT/build-$1$2.log"
		return 2
	}
	say "  built $1 $2"
}

build() {
	page $K0 && page $C1 && page $M0 && page $M1 &&
		page $M0 bare && page $M1 bare
}

# against <before> <after>: 0 nothing slower, 1 something is, 2 not told
against() {
	page $1 $3 && page $2 $3 || return 2
	"$OUT/devtools" -iphone8 -against "$WT/$1$3/$PAGE" "$WT/$2$3/$PAGE"
}

kinds() {
	go build -o "$OUT/devtools" ./cmd/devtools || return 2
	against $K0 $C1
	s=$?
	[ $s = 1 ] || return $s
	echo "slower somewhere between the two: each by itself"
	against $K0 $K1
	against $C0 $C1
	return 1
}

metal() {
	go build -o "$OUT/devtools" ./cmd/devtools || return 2
	echo "WITH THE BAKED PICTURES"
	against $M0 $M1
	a=$?
	echo "WITHOUT THEM"
	against $M0 $M1 bare
	b=$?
	[ $a -gt $b ] || a=$b
	return $a
}

races() {
	s=0
	for tags in "" touch; do
		echo "layout: ${tags:-mac}"
		env -u CI go test -race -count=1 -p 2 -tags "$tags" \
			./internal/... || s=1
	done
	return $s
}

cd "$REPO" || exit 2
say "the round, at $(git rev-parse --short HEAD), of: $*"
bad=0
for part in "$@"; do
	case $part in
	icons | native | build | kinds | metal | races) ;;
	*)
		echo "no part called $part" >&2
		exit 2
		;;
	esac
	say "$part: begins"
	t=$(date +%s)
	$part > "$OUT/$part.txt" 2>&1
	s=$?
	[ $s = 0 ] || bad=1
	say "$part: exit $s after $(($(date +%s) - t)) s ($part.txt)"
	grep -E 'SLOWER|faster:|^first frame|unsteady|DATA RACE|^FAIL|^WITH' \
		"$OUT/$part.txt" | tee -a "$OUT/summary.txt"
done
say "done; the worktrees are in $WT, some 500 MB each"
exit $bad
