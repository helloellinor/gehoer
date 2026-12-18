# The licensed fonts, Union Gothic and Ndot: the game may use them, but
# they may not be handed out, so they stay out of the repository
# (.gitignore). Every script that makes something to test or publish
# reads this file (`. scripts/fetch-fonts.sh`, from the repository's
# root), so nothing leaves the studio without them.
#
# They are fetched over rsync from heim:gehoer-lisens when missing, or
# from GEHOER_LISENS (host:folder). If they cannot be had, the build
# stops. GEHOER_LISENS set to nothing builds without them: the game
# then draws its titles, digits and name in Ubuntu.
LISENS="${GEHOER_LISENS-heim:gehoer-lisens}"
for f in UnionGothic-Logo.ttf UnionGothic-Vid.ttf Ndot-57.otf; do
	[ -f "assets/fonts/hus/$f" ] && continue
	if [ -z "$LISENS" ]; then
		echo "No assets/fonts/hus/$f: Ubuntu in its place." >&2
		continue
	fi
	rsync -a -e 'ssh -o BatchMode=yes -o ConnectTimeout=15' \
		"$LISENS/$f" assets/fonts/hus/ || {
		echo "Missing assets/fonts/hus/$f, and $LISENS has none." >&2
		echo "To build without it: GEHOER_LISENS= $0" >&2
		exit 1
	}
done
