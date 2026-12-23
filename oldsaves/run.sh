#!/usr/bin/env bash
# Plays the made-up player in the two old versions and in main, and opens
# the files of each in the others. Run in CI, in the folder with the three
# checkouts: a (963923e), b (2cc50c7) and main.
set -euo pipefail

top=$PWD
src=$top/main/oldsaves
out=$top/out
mkdir -p "$out"

export CI="" LIBGL_ALWAYS_SOFTWARE=1
export ALSA_CONFIG_PATH=$top/asound.conf
echo 'pcm.!default { type null }' > "$ALSA_CONFIG_PATH"

for v in a b main; do
	game=$top/$v/internal/game
	names=old_test.go
	[ $v != main ] || names=main_test.go
	cp "$src/$names" "$game/saves_names_test.go"
	cp "$src/shown_test.go" "$game/saves_shown_test.go"
	# in place of the file with the version's own TestMain
	rm "$game/blitzframes_test.go"
	# its //go:debug line may stand in one file only
	skip=1
	! grep -q '^//go:debug' "$game"/*_test.go || skip=2
	tail -n +$skip "$src/player_test.go" > "$game/saves_player_test.go"
	cp "$src/strike.go" "$top/$v/internal/rhythm/strike.go"
	for tags in "" touch; do
		(cd "$top/$v" && go test -vet=off -tags "$tags" -c \
			-o "$top/$v-game$tags" ./internal/game) || failed=yes
	done
done
[ -z "${failed-}" ]
cp "$src/parts_old_test.go" b/internal/files/saves_parts_test.go
cp "$src/parts_old_test.go" a/internal/files/saves_parts_test.go
cp "$src/pack_main_test.go" main/internal/files/saves_pack_test.go

# game VERSION [touch]: a run of that version, as SAVES_... say
game() {
	(cd "$top/$1/internal/game" &&
		xvfb-run -a -s "-screen 0 1280x1024x24" "$top/$1-game${2-}")
}

evening="2026-12-08 18:00,2026-12-09 09:00,2026-12-10 09:00"
evening_utc="2026-12-08 23:00,2026-12-09 14:00,2026-12-10 14:00"

# play NAME VERSION TAG TZ LANG OFF BASS
play() {
	echo "== $1"
	mkdir -p "$out/$1"
	SAVES=$out/$1 SAVES_RUN=play SAVES_AT=$evening \
		SAVES_SHOWN=$out/$1/shown.jsonl TZ=$4 SAVES_LANG=$5 \
		SAVES_OFF=$6 SAVES_BASS=$7 game "$2" "$3"
	wc "$out/$1"/*
}

play 963923e-phone a touch UTC nb "remind buzz" ""
play 963923e-mac a "" Europe/Oslo en "keyNames compare" ""
play 2cc50c7-phone b touch UTC nn "voice" yes
play 2cc50c7-mac b "" America/New_York "" "" ""
play main-phone main touch America/New_York nb "remind" yes

for v in a:963923e b:2cc50c7; do
	(cd "$top/${v%%:*}" && SAVES=$out/${v#*:}-phone go test -count=1 \
		-vet=off -v -run TestLogInABrowser ./internal/files)
	cat "$out/${v#*:}-phone/parts.txt"
done

# show VERSION TAG TZ NAME AT TO: what the version shows of NAME's files
show() {
	SAVES=$out/$4 SAVES_RUN=show SAVES_AT=$5 SAVES_SHOWN=$out/$6 \
		TZ=$3 game "$1" "$2"
}

# differ FILE FILE: what differs, field by field
differ() {
	if ! diff <(jq -S . "$out/$1") <(jq -S . "$out/$2"); then
		echo "(they differ)"
	else
		echo "(the same)"
	fi
}

echo "== main's files, not packed, in 2cc50c7"
show b touch UTC main-phone "$evening_utc" main-in-old.jsonl
differ main-phone/shown.jsonl main-in-old.jsonl

echo "== main's files, packed, in 2cc50c7"
cp -r "$out/main-phone" "$out/main-packed"
(cd main && SAVES=$out/main-packed go test -count=1 -vet=off -v \
	-run TestPackedInABrowser ./internal/files)
(cd b && SAVES=$out/main-packed go test -count=1 -vet=off -v \
	-run TestReadMainsEntries ./internal/files)
rm "$out/main-packed"/entry*
show b touch UTC main-packed "$evening_utc" packed-in-old.jsonl
differ main-in-old.jsonl packed-in-old.jsonl

# go_on VERSION TAG TZ NAME AT ANSWERS TO: opens and plays on. The old
# version is told the time in UTC, as in a browser
go_on() {
	SAVES=$out/$4 SAVES_RUN=go-on SAVES_AT=$5 SAVES_ANSWERS=$6 \
		SAVES_SHOWN=$out/$7 TZ=$3 game "$1" "$2"
	jq -c '{At,Answers,Due,StreakDays,StreakLast,BrokenDays,BrokenLast,
		PlayedToday,GoalDay,GoalDone,Stars,XP}' "$out/$7"
}

echo "== packed, five more in 2cc50c7, and back in main"
cp -r "$out/main-packed" "$out/back"
go_on b touch UTC back "2026-12-09 17:00" 5 back-old.jsonl
cp "$out/back/svar.jsonl" "$out/back-packed.jsonl"
(cd main && SAVES=$out/back go test -count=1 -vet=off -v \
	-run TestOpenedInABrowser ./internal/files)
show main touch America/New_York back "2026-12-09 13:00" back.jsonl
jq -c '{Answers,Wrong,Cards,Stars,XP,StreakDays,GoalDone}' \
	"$out/packed-in-old.jsonl" "$out/main-in-old.jsonl" "$out/back.jsonl"
cmp <(head -c "$(stat -c %s "$out/main-packed/svar.jsonl")" \
	"$out/back-packed.jsonl") "$out/main-packed/svar.jsonl" &&
	echo "the packed log is whole, with the new lines after it"

ny=America/New_York
echo "== New York: main at noon, 2cc50c7 at 20:00, main at 20:30 and after"
cp -r "$out/main-phone" "$out/newyork"
go_on main touch $ny newyork "2026-12-09 12:00" 4 ny1.jsonl
go_on b touch UTC newyork "2026-12-10 01:00" 5 ny2.jsonl
go_on main touch $ny newyork "2026-12-09 20:30" 1 ny3.jsonl
go_on main touch $ny newyork "2026-12-10 12:00" 1 ny4.jsonl

echo "== New York: 2cc50c7 at noon and at 20:00, main at 20:30 and after"
cp -r "$out/main-phone" "$out/newyork2"
go_on b touch UTC newyork2 "2026-12-09 17:00" 4 nyb1.jsonl
go_on b touch UTC newyork2 "2026-12-10 01:00" 5 nyb2.jsonl
go_on main touch $ny newyork2 "2026-12-09 20:30" 1 nyb3.jsonl
go_on main touch $ny newyork2 "2026-12-10 12:00" 1 nyb4.jsonl

echo "== Norway: main at noon and 00:20, 2cc50c7 at 00:40, main at 08:00"
cp -r "$out/main-phone" "$out/norway"
go_on main touch Europe/Oslo norway "2026-12-09 12:00" 4 no1.jsonl
go_on main touch Europe/Oslo norway "2026-12-10 00:20" 3 no2.jsonl
go_on b touch UTC norway "2026-12-09 23:40" 2 no3.jsonl
go_on main touch Europe/Oslo norway "2026-12-10 08:00" 1 no4.jsonl
