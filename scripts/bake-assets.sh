#!/bin/sh
# Makes what the packages are built from beside the code: the baked
# pictures (assets/baked), the piano's tones for the page's loading
# picture (build/piano-stemd) and the icon (build/icon-1024.png).
# publish-test.sh runs it first; package-web.sh and package-mac.sh use
# what it makes.
set -e
cd "$(dirname "$0")/.."

# the licensed fonts, or stop
. scripts/fetch-fonts.sh
# one bake at a time in this folder, and a mark for those who build
. scripts/baked.sh
# an awake display stays awake till this is done
caffeinate -d -w $$ &

# The icon first: the clef of the name, puffed, on a staff
# (internal/dev/icon.go). It is drawn in a window, as the pictures are,
# and none opens while the display is asleep. The tool says so itself
# (look.DisplayAsleep), here before any picture is touched.
mkdir -p build
ICON=build/icon-$$.png
go run ./cmd/icon "$ICON" >/dev/null || {
	echo "To wake the display and bake, run:" \
		"caffeinate -u -t 5 && $BAKE" >&2
	exit 1
}
mv "$ICON" build/icon-1024.png
bake_begins || exit 1

# The game's metal, worked out here and built into the program as
# pictures (internal/bake): in a browser on a phone each took
# up to a second, the first time a combo came (Sak 135). The game screen
# is drawn at each step of the combo, and every screen the preview has,
# as a phone and as a Mac lay them out, and every picture worked out is
# kept. With GEHOER_BAKE set a run works out every picture itself and
# reads none, so the runs do not hang on one another: each has a folder
# of its own, as many run at once as the machine has cores, and their
# pictures are put together after (Sak 258).
J=build/bak-syn
rm -rf "$J"
mkdir -p "$J"
go build -tags touch -o build/layouttool-touch ./cmd/layouttool
go build -o build/layouttool ./cmd/layouttool
go build -tags touch -o build/preview-touch ./cmd/preview
go build -o build/preview ./cmd/preview
bak() { # bak <screen> <run of right answers> [pressed]
	# not s, which the loop below holds its screen in
	v="LAYOUT_SCREEN=$1 LAYOUT_STREAK=$2 GEHOER_ALL_PRESSED=$3"
	echo "$v LAYOUT_PICTURE=@/bak.png build/layouttool-touch" >> "$J/jobs"
	echo "$v LAYOUT_PICTURE=@/bak.png build/layouttool mac" >> "$J/jobs"
}
for n in 3 6 10 15; do
	bak spel $n
done
# the buttons' light and shade (internal/control/button.go), on every
# screen the preview has, as they stand and pressed
for s in "" spel leksjon samling; do
	bak "$s" 0
	bak "$s" 0 1
done
# and every screen there is a picture of (cmd/preview: all the pages,
# the rhythm, the circle of fifths, the boards), upright, lying and on
# the Mac, light and dark, and pressed: a screen left out here works its
# pictures out on the phone the first time it is shown, and the game
# stops for that moment (Sak 175)
syn() { # syn <upright|lying|mac> [dark] [pressed]
	TAGS=-touch
	[ "$1" = mac ] && TAGS=
	echo "PREVIEW_DARK=$2 GEHOER_ALL_PRESSED=$3" \
		"build/preview$TAGS @/out $1" >> "$J/jobs"
}
for l in upright lying mac; do
	syn $l
	syn $l 1
	syn $l "" 1
done
# each line its own folder (@), and as many lines at once as there are
# cores
awk -v j="$J" '{
	d = j "/" NR
	gsub("@", d)
	print "GEHOER_BAKE=" d "/baked", $0
}' "$J/jobs" > "$J/jobs-in-folders"
awk -v j="$J" '{ print j "/" NR "/baked"; print j "/" NR "/out" }' \
	"$J/jobs" | xargs mkdir -p
xargs -P "$(sysctl -n hw.ncpu)" -L 1 env < "$J/jobs-in-folders" \
	>/dev/null 2>"$J/errors" || {
	# what the tools said, each thing once
	sort -u "$J/errors" | tail -n 5 >&2
	echo "The pictures could not all be drawn. Run it again: $BAKE" >&2
	exit 1
}
rm -rf assets/baked
mkdir -p assets/baked
# in the order they would have run one after another: where two runs
# work out the same picture a little differently, the later one's
# stays, as it did when they ran one by one
for n in $(seq 1 "$(wc -l < "$J/jobs")"); do
	[ -z "$(ls "$J/$n/baked")" ] || cp "$J/$n/baked/"*.png assets/baked/
done
[ -n "$(ls assets/baked)" ] || { echo "no baked pictures" >&2; exit 1; }
# the check: with those baked, no screen works a picture out
WAITS=$(PREVIEW_WAITS=1 build/preview-touch "$J" upright 2>&1 |
	grep -c "computed:" || true)
[ "$WAITS" = 0 ] ||
	echo "WARNING: $WAITS pictures are worked out in the game" >&2
bake_done

# The piano for the loading picture's scale, fetched by the page, not
# built into the game: a recording for each of its tones (web/loading.js,
# NOTES), tuned here, so the browser never tunes one while it sounds (that
# crackled in Firefox). The folder is made anew each time: package-web.sh
# counts all that lies in it in the build's name.
S=build/piano-stemd
rm -rf "$S"
mkdir -p "$S"
# the same list as package-web.sh reads
for m in $(grep -o 'midi: [0-9]*' web/loading.js | grep -o '[0-9]*' |
	sort -u); do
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

echo "Baked assets/baked, $S and build/icon-1024.png"
