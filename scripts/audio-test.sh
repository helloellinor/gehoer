#!/bin/sh
# Tests the sound on the phone, with the audio debug build installed there
# (docs/AUDIO.md). It starts the app and sounds aloud on the phone.
#
#	scripts/audio-test.sh corrections <name> [low_latency|none]
#		a hundred corrections, some 25 minutes, with the phone left
#		alone. The mode is the performance mode to ask for; a build
#		from before it could be chosen does as it always has.
#	scripts/audio-test.sh taps <name> <x> <y> [low_latency|none]
#		fifty taps at a place on the screen, to time from tap to
#		sound: open the page with the piano or the rhythm's pad first,
#		when the script asks for it
#	scripts/audio-test.sh resume <name> <from> <to> [low_latency|none]
#		start with the sound on <from>, leave till Android freezes the
#		app, change to <to>, come back. Each is speaker, bluetooth,
#		wired or usb; the script says when to change it. The two may
#		be the same: then nothing is changed.
#
# What was logged is kept in build/audio-test/<name>.log, and
# cmd/audioreport judges it; its exit is this script's.
set -e
cd "$(dirname "$0")/.."
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
ADB=${ADB:-$SDK/platform-tools/adb}
APP=no.gehoer.audiodebug

usage() {
	sed -n '2,/^set -e/s/^# \{0,1\}//p' "$0" >&2
	exit 2
}
[ $# -ge 2 ] || usage
WHAT=$1
NAME=$2
shift 2
MODE=
case "$WHAT" in
corrections)
	[ $# -le 1 ] || usage
	MODE=$1
	;;
taps)
	[ $# = 2 ] || [ $# = 3 ] || usage
	X=$1 Y=$2 MODE=$3
	;;
resume)
	[ $# = 2 ] || [ $# = 3 ] || usage
	FROM=$1 TO=$2 MODE=$3
	;;
*) usage ;;
esac
case "$MODE" in
'' | low_latency | none) ;;
*) usage ;;
esac

LOG=build/audio-test/$NAME.log
[ ! -e "$LOG" ] || {
	echo "audio-test.sh: $LOG is there already; choose another name" >&2
	exit 2
}
"$ADB" shell pm path $APP >/dev/null || {
	echo "audio-test.sh: the audio debug build is not on the phone" >&2
	exit 2
}
mkdir -p build/audio-test
# built, since go run makes every exit but 0 into 1
go build -o build/audioreport ./cmd/audioreport

# set_ <name> <value>: a setting the app reads (debug.gehoer.<name>)
set_() { "$ADB" shell "setprop debug.gehoer.$1 '$2'"; }
LOGCAT=
cleanup() {
	status=$?
	trap - EXIT
	[ -z "$LOGCAT" ] || kill "$LOGCAT" 2>/dev/null || true
	set_ corrections '' || true
	set_ resume '' || true
	set_ mode '' || true
	exit $status
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

start() {
	"$ADB" shell am start -n $APP/no.gehoer.GehoerActivity >/dev/null
}
# note <json>: a line of the script's own in the log
note() { echo "$1" >> "$LOG"; }
logged() { grep -q "\"event\":\"$1\"" "$LOG"; }
# wait_for <event> <seconds>: until the app has logged it
wait_for() {
	n=0
	until logged "$1"; do
		sleep 1
		n=$((n + 1))
		[ $n -lt "$2" ] || {
			echo "audio-test.sh: no $1 in $2 seconds" >&2
			return 1
		}
		"$ADB" shell pidof $APP >/dev/null || {
			echo "audio-test.sh: the app is not running" >&2
			return 1
		}
	done
}
ask() {
	printf '%s, then press Enter. ' "$1"
	read -r _
}

[ "$WHAT" != corrections ] || set_ corrections 100
[ "$WHAT" != resume ] || {
	set_ resume 1
	ask "Have the sound on $FROM"
}
set_ mode "$MODE"
"$ADB" shell am force-stop $APP
# from now on; what others have logged is left alone
"$ADB" logcat -v epoch -T 1 -s GehoerAudio >> "$LOG" &
LOGCAT=$!
sleep 1
start
wait_for stream_opened 60

case "$WHAT" in
corrections)
	echo "A hundred corrections, some 25 minutes. Leave the phone alone."
	wait_for test_start 60
	wait_for test_end 3600
	build/audioreport "$LOG"
	;;
taps)
	ask "Open the page to tap on"
	i=0
	while [ $i -lt 50 ]; do
		"$ADB" shell input tap "$X" "$Y"
		sleep 1
		i=$((i + 1))
	done
	# no corrections in it: only the two times are of use
	build/audioreport "$LOG" | grep -E 'delay|tap to sound'
	;;
resume)
	PID=$("$ADB" shell pidof $APP)
	SINCE=$("$ADB" shell date +%s)
	"$ADB" shell input keyevent KEYCODE_HOME
	echo "Waiting for Android to freeze the app, 15 minutes at most."
	SEEN=false
	n=0
	while [ $n -lt 90 ]; do
		# am_freeze in the events' log names the app it froze
		if "$ADB" logcat -b events -d -T "$SINCE.000" |
			grep am_freeze | grep -q "$APP"; then
			SEEN=true
			break
		fi
		sleep 10
		n=$((n + 1))
	done
	note "{\"event\":\"frozen\",\"seen\":$SEEN}"
	[ "$FROM" = "$TO" ] || ask "Change the sound to $TO"
	start
	wait_for resume 15
	COUNT=$("$ADB" shell dumpsys audio | grep "u/pid:[0-9]*/$PID " |
		grep -c 'state:started') || true
	note "{\"event\":\"active_streams\",\"count\":${COUNT:-0}}"
	build/audioreport -resume "$TO" "$LOG"
	;;
esac
