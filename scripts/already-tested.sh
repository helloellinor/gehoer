#!/bin/sh
# Has CI already passed on just these files? GitHub asks when a pull
# request has been merged into main, so as not to test the same files
# twice (.github/workflows/go.yml and wasm.yml).
#
#	scripts/already-tested.sh <merge commit>
#
# Exit 0: yes, all five checks passed on them in the pull request. Any
# other exit: no, or not known, so they must be tested; why is written
# out. It needs gh, signed in, and main's history.
#
# A pull request is tested as GitHub merges it into the main of that
# moment, so its last commit may never have been tested as it stands.
# It was when main had nothing the pull request lacked: the merge then
# has the same files as its last commit. That is what is asked first.
# Main never goes back, so an earlier main had nothing more either.
#
# Two pull requests that each pass alone can break main together, as
# #288 and #293 did. The second then lacks the first, and main is
# tested.
set -eu
cd "$(dirname "$0")/.."

test_it() {
	echo "To be tested: $1"
	exit 1
}

# what GitHub answers, or stop: an unanswered question is no yes
ask() {
	gh api -X GET "$@" || test_it "GitHub did not answer"
}

[ $# = 1 ] || {
	echo "usage: scripts/already-tested.sh <merge commit>" >&2
	exit 2
}
MERGE=$(git rev-parse --verify "$1^{commit}")
# itself and its parents: main before it, and the pull request
[ "$(git rev-list --parents -n 1 "$MERGE" | wc -w)" -eq 3 ] ||
	test_it "not a merge of two"
MAIN=$(git rev-parse "$MERGE^1")
HEAD=$(git rev-parse "$MERGE^2")

git merge-base --is-ancestor "$MAIN" "$HEAD" ||
	test_it "main had something the pull request lacked"
[ "$(git rev-parse "$MERGE^{tree}")" = "$(git rev-parse "$HEAD^{tree}")" ] ||
	test_it "the files are not those of the pull request"

# CI's own files are to be tried on main too, and what is kept between
# runs (Go's packages, Emscripten) is kept for all only from there
git diff --quiet "$MAIN" "$MERGE" -- .github go.mod go.sum \
	scripts/toolchain.sh scripts/already-tested.sh ||
	test_it "CI itself, or what it is built with, was changed"

# passed <workflow> <check>...: the workflow's newest run on the pull
# request's last commit passed, and each of these checks in it: one that
# was skipped has not passed
passed() {
	RUNS="repos/{owner}/{repo}/actions/workflows/$1/runs"
	RUN=$(ask "$RUNS" -f head_sha="$HEAD" -f event=pull_request \
		-q '.workflow_runs | max_by(.id) |
			select(.conclusion == "success") | .id') ||
		test_it "$1: $RUN"
	[ -n "$RUN" ] || test_it "$1 has not passed on $HEAD"
	GOOD=$(ask "repos/{owner}/{repo}/actions/runs/$RUN/jobs" \
		-f per_page=100 \
		-q '.jobs[] | select(.conclusion == "success") | .name') ||
		test_it "$1: $GOOD"
	shift
	for check; do
		echo "$GOOD" | grep -qx "$check" ||
			test_it "$check has not passed on $HEAD"
	done
}
passed go.yml build android mac lint
passed wasm.yml wasm
echo "Already tested: all five checks passed on $HEAD"
