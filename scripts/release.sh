#!/bin/sh
# Releases the test version to everyone: what lies on …/gehoer/prøv/
# (publish-test.sh) is laid on …/gehoer/, with the game at
# …/gehoer/spel/, the link people have been given, file for file as it
# was tested. Run it only when the tester has said the version is good.
#
#   scripts/release.sh        release the test version
#   scripts/release.sh undo   put back the version that was there before
#
# The version that is replaced is kept in gehoer-forre/ on the server.
# prøv/ lies inside gehoer/ and is never touched here.
set -e
cd "$(dirname "$0")/.."
SITE="https://${GEHOER_DOMAIN:-matrix.tail3b07b9.ts.net}/ellinorlinnea/gehoer/"

if [ "$1" = undo ] || [ "$1" = attende ]; then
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
