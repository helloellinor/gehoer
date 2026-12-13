#!/bin/sh
# Hentar puta og metallet frå ~/snoggvev/pute inn i pute/ her, so Gehør
# byggjer utan noko utanfor si eiga mappe (F-Droid, nettbygget).
# Kjelda er ~/snoggvev/pute: endra der, og køyr dette att.
set -e
cd "$(dirname "$0")"
mkdir -p pute
cp ~/snoggvev/pute/pute.go ~/snoggvev/pute/metall.go \
	~/snoggvev/pute/metallskuggar.go pute/
gofmt -l pute
