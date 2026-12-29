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
	if ! git cat-file -e "$H^{commit}" 2>/dev/null; then
		MARK="set no tag"
		echo "Note: commit $(short "$H") is not in this clone, so" \
			"the release gets no tag. To fetch it first, run:" \
			"git -C \"$ROOT\" fetch --all"
	fi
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

# the apps that know the keys (docs/UPDATES.md) take only what is signed:
# a test version they would refuse is not let out
if [ -n "$UNDO" ]; then
	:
elif ! [ -f internal/files/updatekeys.txt ] || ! grep -qv \
	'^[[:space:]]*\(#.*\)\{0,1\}$' internal/files/updatekeys.txt; then
	echo "Signing is not set up: the Mac app goes out unsigned, and" \
		"checks no update (docs/UPDATES.md)."
else
	SIGNED=$(mktemp -d)
	trap 'rm -rf "$SIGNED"' EXIT
	trap 'exit 1' INT TERM
	curl -fs "${TEST}versjon-mac.txt" > "$SIGNED/versjon-mac.txt" || true
	Z=$(sed -n 2p "$SIGNED/versjon-mac.txt")
	case "$Z" in
	*/* | '') ;;
	*) curl -fs "$TEST$Z" > "$SIGNED/$Z" || true ;;
	esac
	go run ./cmd/devtools -check-update "$SIGNED/versjon-mac.txt" ||
		stop 1 "The apps out there would not take the Mac app of the" \
			"test version, so nothing is released. To make a" \
			"new one, run: \"$ROOT/scripts/publish-test.sh\""
	echo "The Mac app is signed, and the apps out there will take it."
fi

# lay gives the commands, on heim, that lay a version out for people. While
# the files change, ?v=<build> may give another build's, so the build's mark
# (spel/v) goes first and the new one comes last: between them browsers keep
# nothing unasked (docs/SERVING.md). The new files are put in place together
# when all have come: one stopped before that leaves the old game whole, and
# files waiting in .~tmp~, which the next one takes away.
lay() {
	cat <<END
	rm -rf gehoer/spel/v &&
	find gehoer -name ".~tmp~" -prune -exec rm -rf "{}" + &&
	rsync -a --delete --delete-delay --delay-updates --exclude=/prøv/ \\
		--exclude="/[0-9]*/" --exclude=/spel/v/ $1/ gehoer/ &&
	rsync -a --include=/v/ --include="/v/*" --exclude="*" \\
		$1/spel/ gehoer/spel/
END
}

# -n: what it would do, and nothing done. It only reads the version
# numbers off the site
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
