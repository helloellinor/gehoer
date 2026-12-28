# What an app is told of itself when it is built, for the scripts that
# build one (`. scripts/stamp.sh`, from the repository's root). It sets
#
#	V	the build's number: the minutes since 2025 began, so each is
#		higher than the last. GEHOER_NUMBER gives another (cmd/try)
#	COMMIT	the commit, with + after it when the files are not as in it
#	STAMP	all of it, for go build's -ldflags
#
# Go can write the commit in a program itself, but in a git worktree it
# goes past its .git, which is a file, and takes the next folder above that
# has one: the home folder's, on the Mac this is built on.
V=${GEHOER_NUMBER:-$(( ($(date +%s) - 1735689600) / 60 ))}
COMMIT=$(git rev-parse HEAD 2>/dev/null || true)
[ -z "$COMMIT" ] || [ -z "$(git status --porcelain)" ] || COMMIT="$COMMIT+"
BRANCH=$(git branch --show-current 2>/dev/null || true)
[ "$BRANCH" != main ] || BRANCH=
# the settings tell a trial by its branch: with none, by git's word for that
[ -z "$GEHOER_TRIAL" ] || BRANCH=${BRANCH:-HEAD}
STAMP="-X gehoer/internal/game.Version=1.0.$V"
STAMP="$STAMP -X gehoer/internal/game.Commit=$COMMIT"
STAMP="$STAMP -X gehoer/internal/game.Branch=$BRANCH"
