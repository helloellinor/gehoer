#!/bin/sh
# Puts the submodules a commit has into a folder that holds that commit's
# files, for git worktree add leaves them out.
#
#	scripts/submodules-at.sh <commit> <folder>
#
# Each is taken from the copy here when that has the right version. When
# it has not, or when the submodule is no longer in use here, that one
# version is fetched from the address <commit> gives for it. Only
# <folder> is written to: the submodules here stay as they are.
set -e
[ $# = 2 ] || {
	echo "usage: scripts/submodules-at.sh <commit> <folder>" >&2
	exit 2
}
cd "$(dirname "$0")/.."
TMP=$(mktemp -d "${TMPDIR:-/tmp}/submodules-at.XXXXXX")
trap 'rm -rf "$TMP"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

# in git's list of a commit's files a submodule has the mode 160000, and
# beside it the commit it is to stand at
git ls-tree -r "$1" > "$TMP/files"
grep '^160000 ' "$TMP/files" > "$TMP/subs" || exit 0 # it has none
git show "$1:.gitmodules" > "$TMP/gitmodules"
while read -r _ _ at sub; do
	from=$sub
	if ! git -C "$sub" cat-file -e "$at^{commit}" 2>/dev/null; then
		url=$(git config -f "$TMP/gitmodules" "submodule.$sub.url")
		echo "fetching $sub as it was"
		from=$TMP/fetched
		rm -rf "$from"
		git init -q "$from"
		git -C "$from" fetch -q --depth 1 "$url" "$at"
	fi
	git -C "$from" archive "$at" > "$TMP/sub.tar"
	mkdir -p "$2/$sub"
	tar -xf "$TMP/sub.tar" -C "$2/$sub"
done < "$TMP/subs"
