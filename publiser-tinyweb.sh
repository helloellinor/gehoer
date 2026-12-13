#!/bin/sh
# Lays the browser build made with TinyGo and Emscripten
# (package-tinyweb.sh, Sak 206) out on the test link:
#   …/ellinorlinnea/gehoer/prøv/tinyweb/
# Two builds under one address (Sak 217): fingers get the phone's
# layout (finger/), mouse and keys the Mac's (mus/), as the other web
# build chooses between main-touch.wasm and main.wasm. The page at the
# top is the same for both and fetches the one that fits.
# The friends' link is not touched (slepp.sh).
set -e
cd "$(dirname "$0")"

UT=build/tinyweb-side
rm -rf "$UT"
mkdir -p "$UT/finger" "$UT/mus"

TINYWEB_TRAD=1 TINYWEB_TOUCH=1 ./package-tinyweb.sh >/dev/null
cp build/tinyweb-trad-ut-touch/index.js build/tinyweb-trad-ut-touch/index.wasm \
	build/tinyweb-trad-ut-touch/index.data "$UT/finger/"
TINYWEB_TRAD=1 ./package-tinyweb.sh >/dev/null
cp build/tinyweb-trad-ut/index.js build/tinyweb-trad-ut/index.wasm \
	build/tinyweb-trad-ut/index.data "$UT/mus/"

# the page: Emscripten's own, with its one line that fetches the
# program put in place of one that chooses the folder first
VEL='<script>(()=>{const d=matchMedia("(pointer: coarse)").matches?"finger/":"mus/";Module.locateFile=f=>d+f;const s=document.createElement("script");s.src=d+"index.js";s.async=true;document.body.appendChild(s)})()</script>'
grep -q '<script async src=index.js></script>' \
	build/tinyweb-trad-ut/index.html || {
	echo "fann ikkje lina som hentar programmet i index.html" >&2
	exit 1
}
awk -v vel="$VEL" '{
	i = index($0, "<script async src=index.js></script>")
	if (i) $0 = substr($0, 1, i - 1) vel substr($0, i + 36)
	print
}' build/tinyweb-trad-ut/index.html > "$UT/index.html"

# heim that does not answer fails at once
ssh -o ConnectTimeout=15 heim 'mkdir -p www/gehoer/prøv/tinyweb'
rsync -a --delete -e 'ssh -o ConnectTimeout=15' \
	"$UT/" heim:www/gehoer/prøv/tinyweb/
echo "https://matrix.tail3b07b9.ts.net/ellinorlinnea/gehoer/prøv/tinyweb/"
