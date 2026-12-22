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
# The version that is replaced is kept in gehoer-forre/ on the server.
# prøv/ lies inside gehoer/ and is never touched here.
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
DRY= UNDO=
for a; do
	case "$a" in
	-n) DRY=1 ;;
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

# -n: what it would do, and nothing done. It only reads the version
# numbers off the site
if [ -n "$DRY" ]; then
	R="rsync -a --delete --exclude=/prøv/"
	echo "Domain: $GEHOER_DOMAIN"
	echo "Out now: 1.0.$(curl -s "${SITE}versjon.txt" | head -1)"
	if [ -n "$UNDO" ]; then
		echo "Would put back www/gehoer-forre/ on heim:"
		echo "  $R gehoer-forre/ gehoer/"
	else
		P=$(curl -s "${SITE}pr%C3%B8v/versjon.txt" | head -1)
		echo "Would let out the test version 1.0.$P on heim:"
		echo "  $R gehoer/ gehoer-forre/"
		echo "  $R --exclude=\"/[0-9]*/\" gehoer/prøv/ gehoer/"
		H=$(curl -s "${SITE}pr%C3%B8v/utgaave.txt")
		echo "and tag $H slept-1.0.$P"
	fi
	echo "${SITE}spel/"
	exit 0
fi

if [ -n "$UNDO" ]; then
	ssh heim 'set -e; cd www
		test -f gehoer-forre/versjon.txt
		rsync -a --delete --exclude=/prøv/ gehoer-forre/ gehoer/'
	echo "Put back: $(curl -s "${SITE}versjon.txt" | head -1)"
	exit 0
fi

ssh heim 'set -e; cd www
	test -f gehoer/prøv/versjon.txt
	rsync -a --delete --exclude=/prøv/ gehoer/ gehoer-forre/
	rsync -a --delete --exclude=/prøv/ --exclude="/[0-9]*/" \
		gehoer/prøv/ gehoer/'
# mark the code that is now out, so git tells what people have
H=$(curl -s "${SITE}utgaave.txt")
N=$(curl -s "${SITE}versjon.txt" | head -1)
if git cat-file -e "$H^{commit}" 2>/dev/null; then
	git tag -f "slept-1.0.$N" "$H" >/dev/null
fi
echo "Released: 1.0.$N"
echo "${SITE}spel/"
