#!/bin/sh
# Tries the update keys that were taken out of a copy (docs/UPDATES.md):
#
#   sh scripts/try-update-keys.sh <the folder they were taken out to>
#
# The keys may lie anywhere in the folder. They must be the same as this
# Mac's, where it has them, and there must be one for each public half in
# internal/files/updatekeys.txt. Each signs a made-up update, which the
# apps must take. No key is shown, moved or copied, and the folder is left
# as it is: take it away afterwards.
set -e
stop() {
	echo "$*" >&2
	exit 1
}
[ -d "$1" ] || stop "Give the folder that the keys were taken out to."
FROM=$(cd "$1" && pwd -P)
cd "$(dirname "$0")/.."
KEYS=internal/files/updatekeys.txt
DIR="$HOME/Library/Application Support/Gehoer signing"
! git -C "$FROM" rev-parse --git-dir > /dev/null 2>&1 ||
	stop "$FROM lies in a git repository. Move the keys out of it first:" \
		"mktemp -d makes a folder for them."
OWN=$(cd "$DIR" 2>/dev/null && pwd -P) || OWN=
case "$OWN/" in
"$FROM"/*) stop "This Mac's own keys lie in $FROM: that is no copy." ;;
esac

umask 077
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
trap 'exit 1' HUP INT TERM
devtools() { go run ./cmd/devtools -known-keys $KEYS "$@"; }
WANT=$(go run ./cmd/devtools -count-update-keys $KEYS)
[ "$WANT" != 0 ] || stop "There are no keys in $KEYS."

find "$FROM" -type f -name '*update.key' > "$T/found"
echo "made up" > "$T/a.zip"
GOOD=0
while IFS= read -r K; do
	NAME=$(basename "$K")
	[ ! -e "$T/$NAME.seen" ] || stop "There are two named $NAME in $FROM."
	: > "$T/$NAME.seen"
	if [ -e "$DIR/$NAME" ]; then
		# by another way to the same file (a link, other capitals)
		[ ! "$K" -ef "$DIR/$NAME" ] ||
			stop "$K is this Mac's own key, and no copy."
		cmp -s "$K" "$DIR/$NAME" ||
			stop "$NAME is another than the one on this Mac."
		SAME="the same as on this Mac, and "
	else
		SAME="not on this Mac to compare with, but "
	fi
	printf '1\na.zip\n' > "$T/versjon-mac.txt"
	devtools -update-key "$K" -channel test \
		-sign-update "$T/versjon-mac.txt" < /dev/null &&
		devtools -channel test -check-update "$T/versjon-mac.txt" \
			< /dev/null || stop "$NAME does not work, for the reason above."
	echo "$NAME: ${SAME}the apps take what it signs."
	# two files with the same key are one key
	cmp -s "$K" "$T/last" || GOOD=$((GOOD + 1))
	ln -sf "$K" "$T/last"
done < "$T/found"
[ "$GOOD" = "$WANT" ] ||
	stop "There are $WANT keys in $KEYS, and $GOOD of them in $FROM."
echo "All $WANT work. Now take $FROM away."
