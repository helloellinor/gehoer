#!/bin/sh
# Real frame time on the Mac around #201 and #215: four builds of
# cmd/preview take turns, forwards and then backwards, so whatever else
# the Mac does meets them all alike.
#
#	sh frames.sh <repository> <results> <rounds>
cd "$1" || exit 2
OUT=$2
WT=$OUT/worktrees
ALL="42d8a7b 3460fd9 1cd69c2 c01865c"
mkdir -p "$WT" "$OUT/none"
git ls-files -z --others --ignored --exclude-standard assets \
	> "$OUT/ignored"
tar -cf "$OUT/ignored.tar" --null -T "$OUT/ignored"
for c in $ALL; do
	[ ! -x "$OUT/$c-upright" ] || continue
	at=$WT/$c
	[ -e "$at" ] || git worktree add -q --detach "$at" $c || exit 2
	sh scripts/submodules-at.sh $c "$at" || exit 2
	tar -xf "$OUT/ignored.tar" -C "$at" || exit 2
	(cd "$at" && go build -buildvcs=false -o "$OUT/$c-mac" \
		./cmd/preview && go build -buildvcs=false -tags touch \
		-o "$OUT/$c-upright" ./cmd/preview) || exit 2
	echo "$(date +%T) built $c"
done
caffeinate -u -t 5
caffeinate -d -w $$ &
sleep 1
: > "$OUT/frames"
n=0
while [ $n -lt "$3" ]; do
	n=$((n + 1))
	order=$ALL
	[ $((n % 2)) = 1 ] || order="c01865c 1cd69c2 3460fd9 42d8a7b"
	for layout in mac upright; do
		for c in $order; do
			cd "$WT/$c" || exit 2
			PREVIEW_FRAMES=1 "$OUT/$c-$layout" "$OUT/none" \
				$layout > "$OUT/log" 2>&1 || {
				grep -v INFO "$OUT/log" | head -5
				exit 2
			}
			grep '^frame ' "$OUT/log" | cut -d' ' -f2- |
				while read -r l; do
					echo "$c $l"
				done >> "$OUT/frames"
		done
	done
	echo "$(date +%T) round $n; load $(sysctl -n vm.loadavg)"
done
# the median, and between which the middle half of the runs lie
sort -k2,2 -k3,3 -k1,1 -k6,6n "$OUT/frames" | awk '
function tell() {
	if (!k) return
	mid = (v[int((m + 1) / 2)] + v[int(m / 2) + 1]) / 2
	f = "%-26s median %.2f  middle half %.2f-%.2f"
	f = f "  all %.2f-%.2f  allocations %d\n"
	low = v[int(m / 4) + 1]
	high = v[m - int(m / 4)]
	printf f, k, mid, low, high, v[1], v[m], a
}
{
	now = $2 " " $3 " " $1
	if (now != k) { tell(); k = now; m = 0 }
	v[++m] = $6; a = $4
}
END { tell() }'
