#!/bin/sh
# bundle.sh makes one file of a page in docs/pitch, with its fonts and
# pictures inside as data URLs, so it can be sent by e-mail, opened
# from anywhere, or shown as a Conductor artifact.
#
#   docs/pitch/bundle.sh deck.html  > build/gehoer-deck.html
#   docs/pitch/bundle.sh index.html > build/gehoer-side.html
set -eu
cd "$(dirname "$0")"
page=${1:-deck.html}

awk '
function data(path, mime,   cmd, b64) {
  cmd = "base64 < \"" path "\""
  b64 = ""
  cmd | getline b64
  close(cmd)
  return "data:" mime ";base64," b64
}
function swap(open, close_, mime,   path, head, tail) {
  path = substr(line, RSTART + length(open),
    RLENGTH - length(open) - length(close_))
  head = substr(line, 1, RSTART - 1)
  tail = substr(line, RSTART + RLENGTH)
  line = head open data(path, mime) close_ tail
}
{
  line = $0
  while (match(line, /url\("\.\.\/\.\.\/assets\/fonts\/[^"]+\.woff2"\)/))
    swap("url(\"", "\")", "font/woff2")
  while (match(line, /src="img\/[^"]+\.jpg"/))
    swap("src=\"", "\"", "image/jpeg")
  print line
}' "$page"
