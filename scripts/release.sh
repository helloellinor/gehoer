#!/bin/sh
# Releases the test version to everyone: what lies on …/gehoer/prøv/
# (publish-test.sh) is laid on …/gehoer/, with the game at
# …/gehoer/spel/, the link people have been given, file for file as it
# was tested. Run it only when the tester has said the version is good.
#
#   scripts/release.sh        release the test version
#   scripts/release.sh undo   put back the version that was there before
#   scripts/release.sh -n …   tell what it would do, and do nothing
#
# A test version whose apps have accounts (accounts.txt) is refused, for
# those are a trial. When everyone is to have them:
#   scripts/release.sh -with-accounts
# GEHOER_ACCOUNTS is not looked at: it may be left from making the trial.
#
# The version that is replaced is kept in gehoer-forre/ on the server.
# prøv/ lies inside gehoer/ and is never touched here.
#
# Each release is marked in git with a tag of its own, slept-1.0.<the Mac
# app's version>: that number is new for every test version, while the
# Android app's may stay the same from one release to the next. A tag is
# never moved. (Tags up to 1.0.1023623 have the Android app's number.)
set -e
cd "$(dirname "$0")/.."
# every stop is one line with the command to run next, in full, so it
# works from any folder (as in publish-test.sh)
ROOT=$(pwd -P)
ME="$ROOT/scripts/release.sh"
stop() { # stop <exit code> <the line, in pieces>
	RC=$1
	shift
	echo "$*" >&2
	exit "$RC"
}
# -n anywhere: a dry run. Anything unknown stops it, so a mistyped
# switch never releases
DRY= UNDO= OPEN=no
for a; do
	case "$a" in
	-n) DRY=1 ;;
	-with-accounts) OPEN=yes ;;
	undo | attende) UNDO=1 ;;
	*) stop 2 "Unknown argument $a. To see what it would do, run:" \
		"\"$ME\" -n" ;;
	esac
done
# the site: GEHOER_DOMAIN, or else its line in .env (untracked; as
# .env.example)
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
[ -n "$GEHOER_DOMAIN" ] ||
	stop 1 "No domain. Put the site's name for DOMAIN and run:" \
		"echo GEHOER_DOMAIN=DOMAIN >> \"$ROOT/.env\""
SITE="https://$GEHOER_DOMAIN/ellinorlinnea/gehoer/"

# the test version's numbers and commit, off the site, and the tag it
# gets: looked at before anything is changed, so a release that cannot be
# marked never begins
short() { echo "$1" | cut -c1-7; }
if [ -z "$UNDO" ]; then
	TEST="${SITE}pr%C3%B8v/"
	M=$(curl -fs "${TEST}versjon-mac.txt" | head -1)
	H=$(curl -fs "${TEST}utgaave.txt" || true)
	{ echo "$M" | grep -Eqx '[0-9]+' &&
		echo "$H" | grep -Eqx '[0-9a-f]{40}'; } ||
		stop 1 "Could not read the test version off the site, so" \
			"nothing is released. Try again with: \"$ME\" -n"
	TAG="slept-1.0.$M"
	HAS=$(git rev-parse -q --verify "refs/tags/$TAG^{commit}" || true)
	[ -z "$HAS" ] || [ "$HAS" = "$H" ] ||
		stop 1 "Tag $TAG is on $(short "$HAS"), but the test version" \
			"is $(short "$H"), so nothing is released. To make a" \
			"new test version, run:" \
			"\"$ROOT/scripts/publish-test.sh\""
	MARK="tag $H $TAG"
	[ -z "$HAS" ] || MARK="leave the tag $TAG, already on $H"
	# the next release looks for the keys in this one's tag
	git cat-file -e "$H^{commit}" 2>/dev/null ||
		stop 1 "Commit $(short "$H") of the test version is not in" \
			"this clone, so nothing is released. To fetch it, run:" \
			"git -C \"$ROOT\" fetch --all"
fi

# the apps of a trial with accounts stop here, and again on heim below
NOT_OPEN="The test version has accounts, and is not for everyone, so nothing"
NOT_OPEN="$NOT_OPEN is released. To make one without, run:"
NOT_OPEN="$NOT_OPEN unset GEHOER_ACCOUNTS &&"
NOT_OPEN="$NOT_OPEN GEHOER_NO_INSTALL=1 \"$ROOT/scripts/package-android.sh\" &&"
NOT_OPEN="$NOT_OPEN \"$ROOT/scripts/publish-test.sh\""
if [ -z "$UNDO" ] && [ $OPEN = no ] &&
	curl -fs "${TEST}accounts.txt" > /dev/null 2>&1; then
	stop 1 "$NOT_OPEN"
fi

# The apps that know the keys (docs/UPDATES.md) take only what is signed
# for a release, with a key that they have themselves. So it is signed here,
# by the keys of the last released version, whatever is in this checkout.
# keys_of gives how many there are in a commit, and lays them in a file
KEYS=internal/files/updatekeys.txt
keys_of() { # keys_of <commit> <file>
	: > "$2"
	! git cat-file -e "$1:$KEYS" 2>/dev/null ||
		git show "$1:$KEYS" > "$2" || return 1
	go run ./cmd/devtools -count-update-keys "$2"
}
SIGNS=
if [ -z "$UNDO" ]; then
	SIGNED=$(mktemp -d)
	trap 'rm -rf "$SIGNED"' EXIT
	trap 'exit 1' INT TERM
	LAST=$(git for-each-ref --sort=-creatordate --count=1 \
		--format='%(objectname)' 'refs/tags/slept-1.0.*')
	[ -n "$LAST" ] ||
		stop 1 "This clone has no tag of an earlier release" \
			"(slept-…), and can't tell which keys the apps out" \
			"there have, so nothing is released. Release from the" \
			"clone that has them. To see them, run:" \
			"git -C \"$ROOT\" tag -l \"slept-*\""
	OUT_KEYS=$(keys_of "$LAST" "$SIGNED/out.txt") &&
		NEW_KEYS=$(keys_of "$H" "$SIGNED/new.txt") ||
		stop 1 "The keys of the last release, or of the test" \
			"version, can't be read, for the reason above, so" \
			"nothing is released. Look at: git -C \"$ROOT\" show" \
			"$(short "$H"):$KEYS"
	[ "$OUT_KEYS" = 0 ] || [ "$NEW_KEYS" != 0 ] ||
		stop 1 "The apps out there check their updates, and the test" \
			"version has no keys to check the next one with, so" \
			"nothing is released. To see what became of them, run:" \
			"git -C \"$ROOT\" log -p $(short "$H") -- $KEYS"
	[ "$NEW_KEYS" = 0 ] || SIGNS=1
	[ -n "$SIGNS" ] ||
		echo "Signing is not set up: the Mac app goes out unsigned," \
			"and checks no update (docs/UPDATES.md)."
fi
if [ -n "$SIGNS" ]; then
	KEY="$HOME/Library/Application Support/Gehoer signing/update.key"
	KEY=${GEHOER_UPDATE_KEY:-$KEY}
	[ -f "$KEY" ] ||
		stop 1 "The key that updates are signed with is not here:" \
			"$KEY. With the spare, run:" \
			"GEHOER_UPDATE_KEY=THE_SPARE \"$ME\""
	# the first version with keys goes to apps that check nothing
	[ "$OUT_KEYS" != 0 ] || cp "$SIGNED/new.txt" "$SIGNED/out.txt"
	T="$SIGNED/versjon-mac.txt"
	curl -fs "${TEST}versjon-mac.txt" > "$T" || true
	Z=$(sed -n 2p "$T")
	case "$Z" in
	*/* | '') ;;
	*) curl -fs "$TEST$Z" > "$SIGNED/$Z" || true ;;
	esac
	# first that it is what was published from here: nothing else that
	# may lie on the site is signed
	go run ./cmd/devtools -known-keys "$SIGNED/new.txt" -channel test \
		-check-update "$T" ||
		stop 1 "The Mac app in the test place is not the one that was" \
			"signed there, so nothing is released. To make a" \
			"new one, run: \"$ROOT/scripts/publish-test.sh\""
	go run ./cmd/devtools -known-keys "$SIGNED/out.txt" \
		-update-key "$KEY" -channel release -sign-update "$T" ||
		stop 1 "The apps out there would not take the Mac app, for" \
			"the reason above, so nothing is released. With a key" \
			"that they know, run: GEHOER_UPDATE_KEY=THE_KEY \"$ME\""
	# it is written on heim by a command there
	! grep -Eqv '^[A-Za-z0-9+/=._-]+$' "$T" ||
		stop 1 "The zip has a strange name: $Z. Nothing is released."
	[ "$(head -1 "$T")" = "$M" ] ||
		stop 1 "The test version was changed just now, so nothing is" \
			"released. To see it, run: \"$ME\" -n"
	echo "The Mac app is signed, and the apps out there will take it."
fi

# lay gives the commands, on heim, that lay a version out for people. While
# the files change, ?v=<build> may give another build's, so the build's mark
# (spel/v) goes first and the new one comes last: between them browsers keep
# nothing unasked (docs/SERVING.md). The new files are put in place together
# when all have come: one stopped before that leaves the old game whole, and
# files waiting in .~tmp~, which the next one takes away.
# A test version that is signed anew does not bring its own versjon-mac.txt:
# the new one is put in its place when the zip it tells of is there.
lay() {
	NOT= THEN=
	if [ "$1" = gehoer/prøv ] && [ -n "$SIGNS" ]; then
		NOT="--exclude=/versjon-mac.txt "
		THEN="echo \"$(cat "$T")\" > gehoer/.versjon-mac &&
	mv gehoer/.versjon-mac gehoer/versjon-mac.txt &&"
	fi
	cat <<END
	rm -rf gehoer/spel/v &&
	find gehoer -name ".~tmp~" -prune -exec rm -rf "{}" + &&
	rsync -a --delete --delete-delay --delay-updates --exclude=/prøv/ \\
		$NOT--exclude="/[0-9]*/" --exclude=/spel/v/ $1/ gehoer/ &&
	$THEN
	rsync -a --include=/v/ --include="/v/*" --exclude="*" \\
		$1/spel/ gehoer/spel/
END
}

# -n: what it would do, and nothing done. It reads the version numbers off
# the site, and when there are keys the whole Mac app too, to check it
if [ -n "$DRY" ]; then
	echo "Domain: $GEHOER_DOMAIN"
	echo "Out now: 1.0.$(curl -s "${SITE}versjon.txt" | head -1)"
	if [ -n "$UNDO" ]; then
		echo "Would put back www/gehoer-forre/ on heim:"
		lay gehoer-forre
	else
		P=$(curl -s "${TEST}versjon.txt" | head -1)
		echo "Would let out the test version on heim" \
			"(Mac 1.0.$M, Android 1.0.$P):"
		echo "	rsync -a --delete --exclude=/prøv/ --exclude=.~tmp~" \
			"gehoer/ gehoer-forre/"
		lay gehoer/prøv
		echo "and $MARK"
	fi
	echo "${SITE}spel/"
	exit 0
fi

if [ -n "$UNDO" ]; then
	ssh heim 'set -e; cd www
		test -f gehoer-forre/versjon.txt
'"$(lay gehoer-forre)"
	echo "Put back: $(curl -s "${SITE}versjon.txt" | head -1)"
	exit 0
fi

# heim looks once more that the test version is the one looked at above
# (another may have been published just now), before it changes anything
ssh heim 'set -e; cd www
	test -f gehoer/prøv/versjon.txt
	[ "$(cat gehoer/prøv/utgaave.txt)" = '"$H"' ] || exit 9
	[ "$(head -1 gehoer/prøv/versjon-mac.txt)" = '"$M"' ] || exit 9
	[ '$OPEN' = yes ] || [ ! -e gehoer/prøv/accounts.txt ] || exit 8
	rsync -a --delete --exclude=/prøv/ --exclude=.~tmp~ \
		gehoer/ gehoer-forre/
'"$(lay gehoer/prøv)" || {
	RC=$?
	[ $RC != 8 ] || stop 1 "$NOT_OPEN"
	[ $RC != 9 ] || stop 1 "The test version was changed just now, so" \
		"nothing is released. To see it, run: \"$ME\" -n"
	exit $RC
}
# mark the code that is now out, so git tells what people have
[ "$MARK" != "tag $H $TAG" ] || git tag "$TAG" "$H"
N=$(curl -s "${SITE}versjon.txt" | head -1)
echo "Released: Mac 1.0.$M, Android 1.0.$N"
echo "${SITE}spel/"
