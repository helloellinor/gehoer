#!/bin/sh
# Slepper prøveutgåva ut til venene: det som ligg på
# …/gehoer-prove/ (publiser-nett.sh) vert lagt på …/gehoer/, lenkja
# folk har fått, fil for fil som det vart testa. Køyr berre når
# testaren har sagt at utgåva er god.
#
#   ./slepp.sh           slepp prøveutgåva
#   ./slepp.sh attende   legg attende utgåva som låg der før
#
# Utgåva som vert bytt ut, vert teken vare på i gehoer-forre/ på heim.
set -e
cd "$(dirname "$0")"
STAD="https://matrix.tail3b07b9.ts.net/ellinorlinnea/gehoer/"

if [ "$1" = attende ]; then
	ssh heim 'set -e; cd www
		test -f gehoer-forre/versjon.txt
		rsync -a --delete gehoer-forre/ gehoer/'
	echo "Lagt attende: $(curl -s "${STAD}versjon.txt" | head -1)"
	exit 0
fi

ssh heim 'set -e; cd www
	test -f gehoer-prove/versjon.txt
	rsync -a --delete gehoer/ gehoer-forre/
	rsync -a --delete gehoer-prove/ gehoer/'
# merk koden som no er ute, so det står i git kva venene har
H=$(curl -s "${STAD}utgaave.txt")
N=$(curl -s "${STAD}versjon.txt" | head -1)
if git cat-file -e "$H^{commit}" 2>/dev/null; then
	git tag -f "slept-1.0.$N" "$H" >/dev/null
fi
echo "Sleppt: 1.0.$N"
echo "$STAD"
