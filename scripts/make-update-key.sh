#!/bin/sh
# Makes the keys that the Mac app's updates are signed with. It is done
# once, on the Mac the app is built on (docs/UPDATES.md):
#
#   scripts/make-update-key.sh <a folder for the spare>
#
# The folder is one that is not on this Mac's own disk, a USB stick say,
# which is put away afterwards. Or, when an encrypted copy of this Mac is
# kept elsewhere and the folder with the keys is in it:
#
#   scripts/make-update-key.sh -copied-elsewhere
#
# It makes two keys:
#
#   the one in use   ~/Library/Application Support/Gehoer signing/update.key
#   the spare        <the folder>/gehoer-spare-update.key, or beside the
#                    one in use with -copied-elsewhere
#
# When the spare has been put in the lost key's place, it makes a new spare
# and nothing else:
#
#   scripts/make-update-key.sh -new-spare <a folder, or -copied-elsewhere>
#
# No key is ever shown. Their public halves go into
# internal/files/updatekeys.txt, which is then to be committed. From then
# on publish-test.sh signs, and the apps built after it check.
#
# It never writes over a key, and takes away none but those it made itself
# and did not finish with.
set -e
stop() { # stop <exit code> <the line, in pieces>
	RC=$1
	shift
	echo "$*" >&2
	exit "$RC"
}
ONLY_SPARE=
[ "$1" != -new-spare ] || {
	ONLY_SPARE=1
	shift
}
[ -n "$1" ] || {
	sed -n '2,/^set -e/s/^# \{0,1\}//p' "$0" >&2
	exit 2
}
KEYS=internal/files/updatekeys.txt
DIR="$HOME/Library/Application Support/Gehoer signing"
KEY="$DIR/update.key"
LOCK="$DIR/being-made"
BESIDE=
case "$1" in
-copied-elsewhere)
	BESIDE=1
	SPARE="$DIR/gehoer-spare-update.key" ;;
-*) stop 2 "Unknown argument $1, so nothing is made." ;;
*)
	[ -d "$1" ] || stop 1 "There is no folder $1."
	SPARE=$(cd "$1" && pwd -P)/gehoer-spare-update.key ;;
esac
cd "$(dirname "$0")/.."
devtools() { go run ./cmd/devtools "$@"; }

umask 077
mkdir -p "$DIR"
# one at a time, from whatever clone: they make the same files. A signal
# waits until the lock is sure to be taken away again. The lock is a file
# made with -C, which fails if there is one: mkdir in Ubuntu 26.04 can let
# two at once both make the same folder
trap '' HUP INT TERM
(set -C && : > "$LOCK") 2>/dev/null ||
	stop 1 "Another one is making keys just now, so nothing is made here." \
		"If none is, one was stopped on its way. Then run:" \
		"rm \"$LOCK\", and this again."
OURS= OUR_SPARE=
# what this one made is taken away again if anything fails: no key is in
# use before the end. A key is noted as ours just before it is made, when
# it is seen that there is none
undo() {
	trap '' HUP INT TERM # nothing cuts this short
	[ -z "$OURS" ] || rm -f "$KEY"
	[ -z "$OUR_SPARE" ] || rm -f "$SPARE"
	rm -f "$KEYS.new"
	rm -f "$LOCK"
}
trap undo EXIT
trap 'exit 1' HUP INT TERM

# a damaged file stops it here: that is not the same as no keys
N=$(devtools -count-update-keys $KEYS)
if [ -n "$ONLY_SPARE" ]; then
	[ -f "$KEY" ] || stop 1 "There is no $KEY. Put the old spare there" \
		"first (docs/UPDATES.md). Nothing is made."
	devtools -known-keys $KEYS -fits-update-key "$KEY" ||
		stop 1 "$KEY is not in $KEYS, for the reason above, so nothing" \
			"is made."
	[ "$N" = 1 ] || stop 1 "There are $N keys in $KEYS. Take out the line" \
		"of the one that is lost first, so that only the one in use is" \
		"left. Nothing is made."
else
	[ "$N" = 0 ] ||
		stop 1 "There are keys in $KEYS already, so nothing is made."
fi
[ -w "$KEYS" ] || stop 1 "$KEYS can't be written, so nothing is made."
for f in "$KEY" "$SPARE"; do
	[ -z "$ONLY_SPARE" ] || [ "$f" != "$KEY" ] || continue
	[ ! -e "$f" ] ||
		stop 1 "$f is there already, so nothing is made. If a run that was" \
			"stopped left it, or it is an old one, move it away to a" \
			"place outside any git repository, and run this again. Don't" \
			"if its public half is in an updatekeys.txt that is" \
			"committed anywhere: then it may be in use."
	# not where git, and so GitHub, would take it: the home folder may be
	# a repository too
	D=$(dirname "$f")
	if git -C "$D" rev-parse --git-dir > /dev/null 2>&1 &&
		! git -C "$D" check-ignore -q "$f"; then
		stop 1 "$D lies in a git repository, so nothing is made."
	fi
done
if [ -z "$BESIDE" ] &&
	[ "$(stat -f %d "$DIR")" = "$(stat -f %d "$(dirname "$SPARE")")" ]; then
	stop 1 "The spare must not lie on the same disk as the other key:" \
		"lost with it, it is no spare. Nothing is made."
fi

if [ -z "$ONLY_SPARE" ]; then
	OURS=1
	NOW=$(devtools -new-update-key "$KEY") || { OURS=; exit 1; }
fi
OUR_SPARE=1
THEN=$(devtools -new-update-key "$SPARE") || { OUR_SPARE=; exit 1; }
TODAY=$(date +%Y-%m-%d)
{
	cat $KEYS
	echo
	[ -n "$ONLY_SPARE" ] || printf '# in use, made %s\n%s\n' "$TODAY" "$NOW"
	printf '# the spare, made %s\n%s\n' "$TODAY" "$THEN"
} > $KEYS.new
# both are there and are the two in the file, before it counts
N=$(devtools -count-update-keys $KEYS.new)
[ "$N" = 2 ] || stop 1 "$KEYS would have $N keys and not 2. Nothing is made."
for f in "$KEY" "$SPARE"; do
	devtools -known-keys $KEYS.new -fits-update-key "$f" ||
		stop 1 "$f is not as it was made, for the reason above. Nothing is" \
			"made."
done
chmod 644 $KEYS.new
trap '' HUP INT TERM # from here it is to be finished
mv -f $KEYS.new $KEYS
OURS= OUR_SPARE=

[ -n "$ONLY_SPARE" ] || echo "Made: $KEY"
echo "Made: $SPARE"
if [ -n "$BESIDE" ]; then
	echo "Both are on this Mac only, until they are in the copy. Take them" \
		"out of a finished copy and try them (docs/UPDATES.md). Then" \
		"commit $KEYS."
else
	echo "Take the spare out and put it away. Then commit $KEYS."
fi
