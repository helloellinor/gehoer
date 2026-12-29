#!/bin/sh
# Builds the web version and the Mac app, and puts them on
# heim.bitraf.no/ellinorlinnea/gehoer/ with the Android app and a page that
# links all three. The Android app is the one last built (build/Gehoer.apk).
#
#   scripts/publish-test.sh      build and publish the test version
#   scripts/publish-test.sh -n   tell what it would do, and do nothing
#
# What it builds is the commit it records (utgaave.txt): it stops when
# the files here are not as committed, and changes none of them itself.
set -e
cd "$(dirname "$0")/.."

# Every stop is one line with the command to run next, in full: it works
# from any folder, in fish as in sh, leaves whoever runs it where they
# are, and throws no work away
ROOT=$(pwd -P)
ME="$ROOT/scripts/publish-test.sh"
stop() { # stop <exit code> <the line, in pieces>
	RC=$1
	shift
	echo "$*" >&2
	exit "$RC"
}

# anything but -n stops it, so a mistyped switch never publishes
DRY=
for a; do
	case "$a" in
	-n) DRY=1 ;;
	*) stop 2 "Unknown argument $a. To see what it would do, run:" \
		"\"$ME\" -n" ;;
	esac
done

# the site: GEHOER_DOMAIN, or else its line in .env (untracked; as
# .env.example). The Mac app built here asks it for newer versions
[ -n "$GEHOER_DOMAIN" ] || [ ! -f .env ] ||
	GEHOER_DOMAIN=$(sed -n 's/^\(export \)\{0,1\}GEHOER_DOMAIN=//p' .env |
		tr -d "\"' \r" | tail -1)
[ -n "$GEHOER_DOMAIN" ] ||
	stop 1 "No domain. Put the site's name for DOMAIN and run:" \
		"echo GEHOER_DOMAIN=DOMAIN >> \"$ROOT/.env\""
export GEHOER_DOMAIN
# a trial never asks for newer versions (cmd/try): whoever got one would
# never get another. An Android app that is one is stopped by apk_asks_site
[ -z "$GEHOER_TRIAL" ] ||
	stop 1 "GEHOER_TRIAL is set, and trials are not given out. Run:" \
		"unset GEHOER_TRIAL && \"$ME\""
D=$GEHOER_DOMAIN

# the test place, …/gehoer/prøv/, which only the tester uses. A sak's
# worktree (branch sak/26) has its own place, prøv/26/, so two
# sessions never lay over each other; main keeps prøv/ and leaves the
# numbered places be.
BRANCH=$(git branch --show-current)
case "$BRANCH" in
sak/[0-9]*) PLACE="prøv/${BRANCH#sak/}" ;;
*) PLACE="prøv" ;;
esac

# the Android app given out is the one last built: it must ask this
# site for newer versions (package-android.sh bakes the domain in)
apk_asks_site() {
	unzip -p build/Gehoer.apk classes.dex 2>/dev/null |
		grep -qaF "https://$D/"
}
APK_STOP="build/Gehoer.apk is missing or asks another site. To build it, run:"
APK_STOP="$APK_STOP GEHOER_NO_INSTALL=1 \"$ROOT/scripts/package-android.sh\""

# the Mac app's updates are signed once there are keys (docs/UPDATES.md).
# The private one must be here before anything is built: an app that knows
# the keys takes no update without
UPDATE_KEYS=internal/files/updatekeys.txt
UPDATE_KEY="$HOME/Library/Application Support/Gehoer signing/update.key"
UPDATE_KEY=${GEHOER_UPDATE_KEY:-$UPDATE_KEY}
SIGNS=$(go run ./cmd/devtools -count-update-keys $UPDATE_KEYS) ||
	stop 1 "The keys that updates are signed with can't be read, for" \
		"the reason above, so nothing is published. Look at:" \
		"\"$ROOT/$UPDATE_KEYS\""
[ "$SIGNS" != 0 ] || SIGNS=
[ -z "$SIGNS" ] || [ -f "$UPDATE_KEY" ] ||
	stop 1 "The key that updates are signed with is not here:" \
		"$UPDATE_KEY. With the spare, run:" \
		"GEHOER_UPDATE_KEY=THE_SPARE \"$ME\""
NOT_SIGNED="Signing is not set up: the Mac app goes out unsigned, and checks"
NOT_SIGNED="$NOT_SIGNED no update (docs/UPDATES.md)."

# the commit recorded as shipped, and the tree of files it holds
COMMIT=$(git rev-parse HEAD)
TREE=$(git rev-parse "$COMMIT^{tree}")

# disk_tree gives the tree the files here make, new ones with them,
# reckoned from what every file holds: in an index of its own, so a file
# git was told to take as unchanged is read too
disk_tree() {
	I=$(mktemp -d) || return 1
	GIT_INDEX_FILE="$I/index" git read-tree "$COMMIT" &&
		GIT_INDEX_FILE="$I/index" git add -A &&
		GIT_INDEX_FILE="$I/index" git write-tree
	R=$?
	rm -rf "$I"
	return $R
}

# as_committed tells whether the files here are the commit's, and names
# those that are not. A new file counts: Go builds every .go file in a
# folder, and the packages take whole folders of assets. git status sees
# into the submodules, disk_tree past its marks. What .gitignore names
# (the licensed fonts, assets/baked, .env) is not looked at.
# The command that mends it is left in MEND.
G="git -C \"$ROOT\""
as_committed() {
	DISK=
	MEND="$G status"
	CHANGED=$(GIT_OPTIONAL_LOCKS=0 git -c core.quotePath=false status \
		--porcelain --untracked-files=all --ignore-submodules=none) ||
		return 1
	if [ -n "$CHANGED" ]; then
		mend
	else
		DISK=$(disk_tree) || return 1
		[ "$DISK" != "$TREE" ] || return 0
		CHANGED=$(git -c core.quotePath=false diff-tree -r \
			--name-status "$TREE" "$DISK")
		# only git's own marks hide these from git status
		F=$(git -c core.quotePath=false diff-tree -r --name-only \
			"$TREE" "$DISK" | sed 's/.*/"&"/' | paste -sd' ' -)
		MEND="$G update-index --no-skip-worktree $F &&"
		MEND="$MEND $G update-index --no-assume-unchanged $F"
	fi
	printf '%s\n' "$CHANGED" >&2
	return 1
}
# mend gives the command for what git status tells. A submodule comes
# first: committed with the rest, an old checkout of it would be recorded
mend() {
	for s in $(git config -f .gitmodules --get-regexp '\.path$' |
		cut -d' ' -f2); do
		if [ -n "$(git -C "$s" status --porcelain)" ]; then
			# set aside, and kept: git stash pop brings it back
			MEND="git -C \"$ROOT/$s\" stash push -u"
			return
		fi
		if ! git diff --quiet -- "$s"; then
			MEND="$G submodule update --init"
			return
		fi
	done
	MEND="$G add -A && $G commit -m \"My changes\""
}
as_committed ||
	stop 1 "These files are not as committed. Run: $MEND"
# the game's catalog and the pages' lists are made from localization.txt
# and committed with it: here they are only checked, never written
TEXTS=$(go run ./cmd/texts -check 2>&1) || {
	T="go run -C \"$ROOT\" ./cmd/texts"
	case "$TEXTS" in
	*"out of step"*)
		printf '%s\n' "$TEXTS" | grep 'would change:' >&2
		stop 1 "The texts are not up to date. Run:" \
			"$T -apply && $G commit -am \"Update the texts\""
		;;
	*"left over"*)
		printf '%s\n' "$TEXTS" | grep 'not used:' >&2
		stop 1 "The code no longer has these texts. Run:" \
			"$T -prune && $G commit -am \"Remove unused texts\""
		;;
	esac
	printf '%s\n' "$TEXTS" >&2
	stop 1 "Could not check the texts, for the reason above. When it is" \
		"mended, try: $T -check"
}

# apk_age tells, in one line, when the Android app was built from another
# commit than the one recorded. That is often on purpose, so nothing here
# stops. The commit is the one stamp.sh has the app built with, which Go
# notes in the program (go version -m); an app without it is told of by its
# file's date.
apk_age() {
	L=lib/arm64-v8a/libgehoer.so
	F=$(mktemp) || return 0
	unzip -p build/Gehoer.apk $L > "$F" 2>/dev/null || true
	I=$(go version -m "$F" 2>/dev/null || true)
	rm -f "$F"
	A=$(printf '%s\n' "$I" |
		sed -n 's/.*game\.Commit=\([0-9a-f]*+*\).*/\1/p')
	if [ -z "$A" ]; then
		# its day in the package: 20261212.152335
		Q='s/.* \(20..\)\(..\)\(..\)\.[0-9].*/\1-\2-\3/p'
		W=$(unzip -Z -lT build/Gehoer.apk $L 2>/dev/null |
			sed -n "$Q")
		[ -z "$W" ] || W=" Its program was built on $W."
		echo "Note: the Android app does not say which commit it was" \
			"built from.$W It goes out as it is."
		return
	fi
	E=
	case "$A" in
	*+)
		A=${A%+}
		E=" and changes never committed"
		;;
	esac
	[ "$A$E" != "$COMMIT" ] || return 0
	S=$(git show -s --format=%ct "$A" 2>/dev/null) || {
		echo "Note: the Android app was built from" \
			"$(echo "$A" | cut -c1-7)$E, which is not in this" \
			"clone. It goes out as it is."
		return
	}
	W=$(date -r "$S" +%Y-%m-%d)
	HOW="is not from this commit"
	[ "$S" -ge "$(git log -1 --format=%ct "$COMMIT")" ] ||
		HOW="is older than this commit"
	echo "Note: the Android app $HOW. It was built from" \
		"$(echo "$A" | cut -c1-7) ($W)$E, and goes out as it is."
}

# -n: what it would do, and nothing done
if [ -n "$DRY" ]; then
	echo "Domain: $D"
	echo "Commit to record: $COMMIT"
	echo "  its tree:        $TREE"
	echo "  the files here:  $DISK (the same: yes)"
	echo "Texts up to date with localization.txt: yes"
	if apk_asks_site; then
		echo "build/Gehoer.apk asks https://$D/: yes"
		apk_age || true
	else
		echo "build/Gehoer.apk asks https://$D/: no (would stop)"
		echo "$APK_STOP"
	fi
	if [ -n "$SIGNS" ]; then
		echo "Would sign the Mac app with $UPDATE_KEY"
	else
		echo "$NOT_SIGNED"
	fi
	echo "Would build: bake-assets.sh, package-web.sh, package-mac.sh" \
		"(GEHOER_DOMAIN=$D)"
	echo "Would lay out build/side/, check the files again, and run:"
	echo "  ssh heim \"mkdir -p 'www/gehoer/$PLACE/spel' &&" \
		"rm -rf 'www/gehoer/$PLACE/spel/v'\""
	echo "  rsync -a --delete --exclude='/[0-9]*/' --exclude=/spel/v/" \
		"build/side/ \"heim:www/gehoer/$PLACE/\""
	echo "  rsync -a build/side/spel/v" \
		"\"heim:www/gehoer/$PLACE/spel/\""
	echo "Would be at: https://$D/ellinorlinnea/gehoer/$PLACE/"
	exit 0
fi
apk_asks_site || stop 1 "$APK_STOP"
apk_age || true

# one publish at a time: two at once removed build/side under the other's
# rsync (Sak 33). The lock holds the pid; a lock left by a dead run is taken.
LOCK="build/.publish-lock"
mkdir -p build
if ! mkdir "$LOCK" 2>/dev/null; then
	P=$(cat "$LOCK/pid" 2>/dev/null || true)
	if [ -n "$P" ] && kill -0 "$P" 2>/dev/null; then
		stop 1 "publish-test.sh is already running (pid $P)." \
			"When it is done, run: \"$ME\""
	fi
	echo "Taking an old lock left by pid ${P:-?}, which no longer runs." >&2
fi
echo $$ > "$LOCK/pid"
trap 'rm -rf "$LOCK"' EXIT
trap 'exit 1' INT TERM

scripts/bake-assets.sh
# the game friends play in a browser is the one built with TinyGo and
# Emscripten, with its whole page round it (package-web.sh), from the
# pictures, the piano and the icon bake-assets.sh makes
scripts/package-web.sh
scripts/package-mac.sh
grep -qaF "$D" "build/Gehør.app/Contents/MacOS/gehoer" ||
	stop 1 "The Mac app does not ask $D for newer versions, so nothing" \
		"is published. Try again with: \"$ME\""

OUT="build/side"
rm -rf "$OUT"
mkdir -p "$OUT"
cp -R build/tinyweb-side "$OUT/spel"
cp build/Gehoer.apk "$OUT/Gehoer.apk"
# the number of the Android app given out: the app asks for it and, when
# it is higher than its own, offers the new one (GehoerActivity.askForNewer)
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
# and under a name of its own, by its version, so each download is told
# apart on the phone: versjon.txt gives the number, then that name. The
# plain Gehoer.apk stays for the apps that ask for it by that name.
N=$("$BT/aapt2" dump badging build/Gehoer.apk | sed -n "s/.*versionCode='\([0-9]*\)'.*/\1/p")
APK="Gehoer-1.0.$N.apk"
cp build/Gehoer.apk "$OUT/$APK"
printf '%s\n%s\n' "$N" "$APK" > "$OUT/versjon.txt"
# the page's own manifest: added to a home screen from it, the game opens
cp web/manifest-heim.json "$OUT/manifest.json"
# keeps the top page on the device, so the shared link opens without net
# (the game page registers it; Sak 34)
cp web/sw-topp.js "$OUT/sw-topp.js"
ditto -c -k --keepParent "build/Gehør.app" "$OUT/Gehoer-mac.zip"
# the Mac app likewise: under a name by its version too, and its number and
# that name in versjon-mac.txt, which the app asks for (cmd/gehoer/newversion_mac.go)
M=$(plutil -extract CFBundleVersion raw "build/Gehør.app/Contents/Info.plist")
MACZIP="Gehoer-mac-1.0.$M.zip"
cp "$OUT/Gehoer-mac.zip" "$OUT/$MACZIP"
printf '%s\n%s\n' "$M" "$MACZIP" > "$OUT/versjon-mac.txt"
# the zip's sum and the signature after them: older apps read two lines.
# It is signed as a test version, which only the tester's app takes
if [ -n "$SIGNS" ]; then
	go run ./cmd/devtools -update-key "$UPDATE_KEY" \
		-known-keys $UPDATE_KEYS -channel test \
		-sign-update "$OUT/versjon-mac.txt" ||
		stop 1 "The Mac app is not signed, so nothing is published." \
			"When that is mended, run: \"$ME\""
else
	echo "$NOT_SIGNED"
fi

mb() { echo "$(( ($(stat -f %z "$1") + 524288) / 1048576 )) MB"; }
# the game's link carries the build's version: a browser that kept an old
# game page (index.html itself has no version) fetches the new one
V=$(grep -o 'start.js?v=[a-f0-9]*' "$OUT/spel/index.html" | cut -d= -f2)
# the way in is the game's own page (web/index.html): the sizes of the
# downloads into it; the top only sends on to it, so the link people share,
# old bookmarks and games already on a home screen all come there
sed -i '' -e "s/__APK__/$(mb "$OUT/Gehoer.apk")/" -e "s|\.\./Gehoer\.apk|../$APK|" -e "s|\.\./Gehoer-mac\.zip|../$MACZIP|" -e "s/__MAC__/$(mb "$OUT/Gehoer-mac.zip")/" "$OUT/spel/index.html"
# and the site heim's plain-http address sends on to (web/index.html)
sed -i '' -e "s|__DOMAIN__|$D|" "$OUT/spel/index.html"
cat > "$OUT/index.html" <<HTML
<!doctype html>
<html lang="nn"><head><meta charset="utf-8">
<meta http-equiv="refresh" content="0; url=spel/?side=$V">
<link rel="manifest" href="manifest.json">
<link rel="icon" type="image/png" sizes="192x192" href="spel/ikon-192.png">
<link rel="apple-touch-icon" sizes="180x180" href="spel/ikon-180.png">
<title>Gehør</title>
<script>location.replace((location.protocol === "http:" &&
  location.hostname === "heim.bitraf.no" ? "https://$D" + location.pathname
  : "") + "spel/?side=$V" + location.hash)</script>
</head><body></body></html>
HTML

# which code this is, for release.sh to mark when it is let out. The build
# takes minutes: a file changed meanwhile, or another commit checked out,
# stops it here, before anything is sent
as_committed ||
	stop 1 "Files changed during the build, so nothing is published." \
		"Run: $MEND"
[ "$(git rev-parse HEAD)" = "$COMMIT" ] ||
	stop 1 "The commit changed during the build, so nothing is" \
		"published. To build the new one, run: \"$ME\""
echo "$COMMIT" > "$OUT/utgaave.txt"
# and whether an app in it has accounts (scripts/accounts.sh): release.sh
# lets none of those out by mistake. The address is in the program itself
SERVER=/gehoer-lagring/
APPS=
! grep -qaF "$SERVER" "build/Gehør.app/Contents/MacOS/gehoer" || APPS=Mac
! unzip -p build/Gehoer.apk 'lib/*' | grep -qaF "$SERVER" ||
	APPS="$APPS Android"
[ -z "$APPS" ] || echo "$APPS" > "$OUT/accounts.txt"

# to the test place ($PLACE, above). The game friends have
# (…/gehoer/spel/, and …/gehoer/ that sends on to it) is changed by
# release.sh alone, when this has been tested.
# The build's mark (spel/v) goes first and comes last, as in release.sh.
# heim that does not answer fails at once, no hour-long hang (Sak 201)
ssh -o ConnectTimeout=15 heim "mkdir -p 'www/gehoer/$PLACE/spel' &&
	rm -rf 'www/gehoer/$PLACE/spel/v'"
rsync -a --delete --exclude='/[0-9]*/' --exclude=/spel/v/ \
	-e 'ssh -o ConnectTimeout=15' "$OUT/" "heim:www/gehoer/$PLACE/"
rsync -a -e 'ssh -o ConnectTimeout=15' "$OUT/spel/v" \
	"heim:www/gehoer/$PLACE/spel/"
# heim's nginx has no TLS; Tailscale Funnel on heim (the node «matrix»)
# puts HTTPS in front of it, with a Let's Encrypt certificate:
#   tailscale funnel --bg --https=443 http://127.0.0.1:8736  (snoggvev/framfor → nginx :80)
echo "https://$D/ellinorlinnea/gehoer/$PLACE/"
