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
# A Mac app that some released version would not take, by the keys it has,
# is refused too. When those who still run it must fetch the app anew:
#   scripts/release.sh -leave-behind
# (docs/UPDATES.md)
#
# The version that is replaced is kept in gehoer-forre/ on the server. A
# release that was cut off can be run again, or undone.
# prøv/ lies inside gehoer/ and is never touched here.
#
# Each release is marked in git with a tag of its own, slept-1.0.<the Mac
# app's version>: that number is new for every test version, while the
# Android app's may stay the same from one release to the next. It is set
# just before the files are laid out, so that none are out without it, and
# pushed to GitHub when they are out. A tag is never moved. (Tags up to
# 1.0.1023623 have the Android app's number.)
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
DRY= UNDO= OPEN=no LEAVE=
for a; do
	case "$a" in
	-n) DRY=1 ;;
	-with-accounts) OPEN=yes ;;
	-leave-behind) LEAVE=1 ;;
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
# for a release, with a key that they have themselves. Someone may have
# skipped a version, or have one that was undone. So it is signed here for
# the keys of every released version, whatever is in this checkout: the
# tags tell which they are, and the one people have now must be among them.
# keys_of gives how many there are in a file of git's, and lays it out
KEYS=internal/files/updatekeys.txt
keys_of() { # keys_of <git's name for the file, or nothing> <file>
	: > "$2"
	[ -z "$1" ] || git cat-file blob "$1" > "$2" || return 1
	go run ./cmd/devtools -count-update-keys "$2"
}
# with_keys gives the released versions with this file of keys, on one line
with_keys() { # with_keys <git's name for the file>
	sed -n "s/^$1 //p" "$SIGNED/released" | tr '\n' ' ' | sed 's/ $//'
}
SIGNS=
if [ -z "$UNDO" ]; then
	SIGNED=$(mktemp -d)
	trap 'rm -rf "$SIGNED"' EXIT
	trap 'exit 1' INT TERM
	OUT=$(curl -fs "${SITE}versjon-mac.txt" | head -1)
	echo "$OUT" | grep -Eqx '[0-9]+' ||
		stop 1 "Could not read off the site which version people have," \
			"so nothing is released. Try again with: \"$ME\" -n"
	git rev-parse -q --verify "refs/tags/slept-1.0.$OUT^{commit}" \
		> /dev/null ||
		stop 1 "People have the Mac app 1.0.$OUT, and this clone has" \
			"no tag for it, so it can't tell which keys the apps" \
			"have, and nothing is released. Fetch the tags with:" \
			"git -C \"$ROOT\" fetch --tags. If it is not on GitHub" \
			"either, find the commit (docs/UPDATES.md) and run:" \
			"git -C \"$ROOT\" tag slept-1.0.$OUT COMMIT"
	# a line for each released version that has the file: git's name for
	# it, which is the same as long as the keys are, and the version
	: > "$SIGNED/released"
	for V in $(git for-each-ref --format='%(refname)' \
		'refs/tags/slept-1.0.*'); do
		B=$(git rev-parse -q --verify "$V:$KEYS" 2>/dev/null) ||
			continue
		echo "$B ${V#refs/tags/slept-}" >> "$SIGNED/released"
	done
	B=$(git rev-parse -q --verify "$H:$KEYS" 2>/dev/null) || B=
	NEW_KEYS=$(keys_of "$B" "$SIGNED/new.txt") ||
		stop 1 "The keys of the test version can't be read, for the" \
			"reason above, so nothing is released. Look at:" \
			"git -C \"$ROOT\" show $(short "$H"):$KEYS"
	OUT_KEYS=
	for B in $(cut -d ' ' -f 1 "$SIGNED/released" | sort -u); do
		N=$(keys_of "$B" "$SIGNED/$B") ||
			stop 1 "The keys of $(with_keys "$B") can't be read," \
				"for the reason above, so nothing is released." \
				"Look at: git -C \"$ROOT\" cat-file blob $B"
		[ "$N" = 0 ] || OUT_KEYS="$OUT_KEYS $B"
	done
	[ -z "$OUT_KEYS" ] || [ "$NEW_KEYS" != 0 ] ||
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
	# any of the keys may sign, and then each version is asked. The first
	# version with keys goes to apps that check nothing
	for B in new.txt $OUT_KEYS; do
		cat "$SIGNED/$B"
		echo
	done > "$SIGNED/all.txt"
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
	go run ./cmd/devtools -known-keys "$SIGNED/all.txt" \
		-update-key "$KEY" -channel release -sign-update "$T" ||
		stop 1 "The apps out there would not take the Mac app, for" \
			"the reason above, so nothing is released. With a key" \
			"that they know, run: GEHOER_UPDATE_KEY=THE_KEY \"$ME\""
	BEHIND=
	for B in $OUT_KEYS; do
		go run ./cmd/devtools -known-keys "$SIGNED/$B" \
			-channel release -check-update "$T" ||
			BEHIND="$BEHIND $(with_keys "$B")"
	done
	[ -z "$BEHIND" ] || [ -n "$LEAVE" ] ||
		stop 1 "Whoever still has$BEHIND would not get the Mac app," \
			"for the reason above, so nothing is released. With a" \
			"key that they all know, run:" \
			"GEHOER_UPDATE_KEY=THE_KEY \"$ME\"." \
			"If there is none, or nobody has those any more, run:" \
			"\"$ME\" -leave-behind"
	# it is written on heim by a command there
	! grep -Eqv '^[A-Za-z0-9+/=._-]+$' "$T" ||
		stop 1 "The zip has a strange name: $Z. Nothing is released."
	[ "$(head -1 "$T")" = "$M" ] ||
		stop 1 "The test version was changed just now, so nothing is" \
			"released. To see it, run: \"$ME\" -n"
	if [ -n "$BEHIND" ]; then
		echo "The Mac app is signed. Those who have$BEHIND must fetch" \
			"it anew from the page."
	else
		echo "The Mac app is signed, and the apps out there will" \
			"take it."
	fi
fi

# alone gives the commands, on heim, that stop one that comes while another
# runs: when the line is cut, the one on heim may go on without it.
alone() {
	cat <<'END'
P=$(cat gehoer-forre.pid 2>/dev/null) || P=
[ -z "$P" ] || [ "$P" = $$ ] ||
	! ps -o args= -p "$P" | grep -q gehoer-forre || exit 6
echo $$ > gehoer-forre.pid
END
}
RUNNING="One that was cut off is still at work on heim, so nothing is done."
RUNNING="$RUNNING Wait a minute, and then run:"

# keep gives the commands, on heim, that keep what people have, for undo.
# gehoer/ is whole when it has its build's mark (lay, below). If it has none,
# a release or an undo was cut off in it, and the last whole one is kept
# already. So it is when the version to be released is out: what was there
# before it is what undo is to give. gehoer-forre.part is there while the
# copy is not whole.
keep() {
	cat <<END
if [ -n "\$(ls gehoer/spel/v 2>/dev/null)" ] && {
	[ -e gehoer-forre.part ] ||
	[ "\$(cat gehoer/utgaave.txt 2>/dev/null)" != $H ] ||
	[ "\$(head -1 gehoer/versjon-mac.txt)" != $M ]; }; then
	touch gehoer-forre.part
	rsync -a --delete --exclude=/prøv/ --exclude=.~tmp~ \\
		gehoer/ gehoer-forre/
	rm gehoer-forre.part
fi
END
}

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
		echo "Would $MARK, let out the test version on heim" \
			"(Mac 1.0.$M, Android 1.0.$P), and push the tag:"
		keep
		lay gehoer/prøv
	fi
	echo "${SITE}spel/"
	exit 0
fi

if [ -n "$UNDO" ]; then
	ssh heim 'set -e; cd www
		test -f gehoer-forre/versjon.txt
'"$(alone)"'
		[ ! -e gehoer-forre.part ] || exit 7
'"$(lay gehoer-forre)" || {
		RC=$?
		[ $RC != 6 ] || stop 1 "$RUNNING \"$ME\" undo"
		[ $RC != 7 ] || stop 1 "The last release was cut off before it" \
			"changed what people have, so there is nothing to undo." \
			"To release the test version, run: \"$ME\""
		stop $RC "Heim did not finish, so people may have some files of" \
			"each version. Run it again: \"$ME\" undo"
	}
	echo "Put back: $(curl -s "${SITE}versjon.txt" | head -1)"
	exit 0
fi

# mark the code that people get, before they can get it: if the line to heim
# is cut, a version that may be out has its tag all the same, and the next
# release knows its keys
[ -n "$HAS" ] || git tag "$TAG" "$H"

# heim looks once more that the test version is the one looked at above
# (another may have been published just now), before it changes anything
ssh heim 'set -e; cd www
	test -f gehoer/prøv/versjon.txt
	[ "$(cat gehoer/prøv/utgaave.txt)" = '"$H"' ] || exit 9
	[ "$(head -1 gehoer/prøv/versjon-mac.txt)" = '"$M"' ] || exit 9
	[ '$OPEN' = yes ] || [ ! -e gehoer/prøv/accounts.txt ] || exit 8
'"$(alone)
$(keep)
$(lay gehoer/prøv)" || {
	RC=$?
	# heim changed nothing, so the tag set just now goes too
	case $RC in
	6 | 8 | 9) [ -n "$HAS" ] || git tag -d "$TAG" > /dev/null ;;
	esac
	[ $RC != 6 ] || stop 1 "$RUNNING \"$ME\""
	[ $RC != 8 ] || stop 1 "$NOT_OPEN"
	[ $RC != 9 ] || stop 1 "The test version was changed just now, so" \
		"nothing is released. To see it, run: \"$ME\" -n"
	# if heim never began, undo would take away the release before this one
	stop $RC "Heim did not finish, and it may be out or not. Run it again," \
		"also if it is to be undone: \"$ME\""
}
N=$(curl -s "${SITE}versjon.txt" | head -1)
echo "Released: Mac 1.0.$M, Android 1.0.$N"
echo "${SITE}spel/"
# this one tag and no other. The release is out whether it goes or not
GIT_TERMINAL_PROMPT=0 git push -q origin "refs/tags/$TAG" < /dev/null ||
	echo "The release is out, but its tag $TAG is NOT on GitHub, for the" \
		"reason above. To push it, run:" \
		"git -C \"$ROOT\" push origin refs/tags/$TAG" >&2
