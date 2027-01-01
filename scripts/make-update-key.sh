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
# Neither is ever shown. Their public halves go into
# internal/files/updatekeys.txt, which is then to be committed. From then
# on publish-test.sh signs, and the apps built after it check.
#
# It never writes over a key, and does nothing when there is one.
set -e
[ -n "$1" ] || {
	sed -n '2,/^set -e/s/^# \{0,1\}//p' "$0" >&2
	exit 2
}
KEYS=internal/files/updatekeys.txt
DIR="$HOME/Library/Application Support/Gehoer signing"
KEY="$DIR/update.key"
BESIDE=
case "$1" in
-copied-elsewhere)
	BESIDE=1
	SPARE="$DIR/gehoer-spare-update.key" ;;
-*)
	echo "Unknown argument $1, so nothing is made." >&2
	exit 2 ;;
*)
	[ -d "$1" ] || {
		echo "There is no folder $1." >&2
		exit 1
	}
	SPARE=$(cd "$1" && pwd -P)/gehoer-spare-update.key ;;
esac
cd "$(dirname "$0")/.."

# a damaged file stops it here: that is not the same as no keys
count() { go run ./cmd/devtools -count-update-keys $KEYS; }
N=$(count)
[ "$N" = 0 ] || {
	echo "There are keys in $KEYS already, so nothing is made." >&2
	exit 1
}
umask 077
mkdir -p "$DIR"
for f in "$KEY" "$SPARE"; do
	[ ! -e "$f" ] || {
		echo "$f is there already, so nothing is made." >&2
		exit 1
	}
	# not where git, and so GitHub, would take it: the home folder may be
	# a repository too
	D=$(dirname "$f")
	if git -C "$D" rev-parse --git-dir > /dev/null 2>&1 &&
		! git -C "$D" check-ignore -q "$f"; then
		echo "$D lies in a git repository, so nothing is made." >&2
		exit 1
	fi
done
if [ -z "$BESIDE" ] &&
	[ "$(stat -f %d "$DIR")" = "$(stat -f %d "$(dirname "$SPARE")")" ]; then
	echo "The spare must not lie on the same disk as the other key:" \
		"lost with it, it is no spare. Nothing is made." >&2
	exit 1
fi

# what is made is taken away again if anything here fails: no key is in
# use before the end
trap 'rm -f "$KEY" "$SPARE"' EXIT
trap 'exit 1' INT TERM
NOW=$(go run ./cmd/devtools -new-update-key "$KEY")
THEN=$(go run ./cmd/devtools -new-update-key "$SPARE")
{
	printf '\n# in use, made %s\n%s\n' "$(date +%Y-%m-%d)" "$NOW"
	printf '# the spare\n%s\n' "$THEN"
} >> $KEYS
trap - EXIT
[ "$(count)" = 2 ] || {
	echo "The two keys are made, but $KEYS is not as it should be." >&2
	exit 1
}

echo "Made: $KEY"
echo "Made: $SPARE"
if [ -n "$BESIDE" ]; then
	echo "Both are on this Mac only, until they are in the copy. Take them" \
		"out of a finished copy and try them (docs/UPDATES.md). Then" \
		"commit $KEYS."
else
	echo "Take the spare out and put it away. Then commit $KEYS."
fi
