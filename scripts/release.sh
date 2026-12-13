#!/bin/sh
# Slepper prøveutgåva ut til venene: det som ligg på …/gehoer/prøv/
# (publish-test.sh) vert lagt på …/gehoer/, med spelet på
# …/gehoer/spel/, lenkja folk har fått, fil for fil som det vart
# testa. Køyr berre når testaren har sagt at utgåva er god.
#
#   scripts/release.sh           slepp prøveutgåva
#   scripts/release.sh attende   legg attende utgåva som låg der før
#
# Utgåva som vert bytt ut, vert teken vare på i gehoer-forre/ på heim.
# prøv/ ligg inne i gehoer/ og vert aldri rørt her.
set -e
cd "$(dirname "$0")/.."
STAD="https://matrix.tail3b07b9.ts.net/ellinorlinnea/gehoer/"

if [ "$1" = attende ]; then
	ssh heim 'set -e; cd www
		test -f gehoer-forre/versjon.txt
		rsync -a --delete --exclude=/prøv/ gehoer-forre/ gehoer/'
	echo "Lagt attende: $(curl -s "${STAD}versjon.txt" | head -1)"
	exit 0
fi

ssh heim 'set -e; cd www
	test -f gehoer/prøv/versjon.txt
	rsync -a --delete --exclude=/prøv/ gehoer/ gehoer-forre/
	rsync -a --delete --exclude=/prøv/ --exclude="/[0-9]*/" \
		gehoer/prøv/ gehoer/'
# merk koden som no er ute, so det står i git kva venene har
H=$(curl -s "${STAD}utgaave.txt")
N=$(curl -s "${STAD}versjon.txt" | head -1)
if git cat-file -e "$H^{commit}" 2>/dev/null; then
	git tag -f "slept-1.0.$N" "$H" >/dev/null
fi
echo "Sleppt: 1.0.$N"
echo "${STAD}spel/"
