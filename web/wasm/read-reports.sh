#!/bin/sh
# What the page sent back (web/wasm/report.js), decoded, from the test
# server's log: read-reports.sh <server.log>
grep -a -o 'GET /report?[^ ]*' "$1" | sed 's|GET /report?||' | while read -r l; do
	printf '%b\n' "$(printf '%s' "$l" |
		sed 's/+/ /g; s/%\([0-9A-Fa-f][0-9A-Fa-f]\)/\\x\1/g')"
done
