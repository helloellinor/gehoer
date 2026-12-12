#!/bin/sh
# Flytt, the layout tool: Gehør's screens as the phone shows them, in a
# window on the Mac, where parts can be dragged into place. See game/flytt.go.
# ./flytt.sh mac shows the Mac app's game screen instead.
cd "$(dirname "$0")"
if [ "$1" = mac ]; then
	exec go run ./cmd/flytt mac
fi
exec go run -tags touch ./cmd/flytt
