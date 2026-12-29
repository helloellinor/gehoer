# Proving that a change broke nothing

Each part answers one question about a change. Pick those that fit it.

## Does it look the same?

    scripts/preview-diff.sh origin/main

draws every screen `cmd/preview` has, with the code of the commit named
and with the code as it stands here, and compares them to the pixel. It
draws all three layouts, light and dark. Exit 0: every picture is the
same. Exit 1: some differ; it says how much and where, and lays before
and after side by side in `build/preview-diff/side-by-side`.

The display must be awake, since raylib opens no window without one. If
you have not the licensed fonts, put `GEHOER_LISENS=` (set to nothing)
before the command, and Ubuntu stands in for them on both sides.

GitHub does the same with no work for your machine, on every pull request
that may change a screen: the checks called `Pictures` name the pictures
that differ. They are green all the same, since a change may be meant. To
have the frames measured too, put the label `pictures` on the pull
request; to compare any two commits:

    gh workflow run pictures.yml -f head=<the pull request's number>
    gh workflow run pictures.yml -f base=main -f head=<a branch>

The answer is on the run's page, and the pictures that differ lie at its
foot for five days. Ubuntu stands in for the licensed fonts there
(`.github/workflows/pictures.yml`).

- Merge the newest `origin/main` into your branch first. Else what others
  have changed there since shows as a difference too.
- Both sides are drawn with the fonts and the baked pictures that lie
  here.
- The questions come from random numbers, one row for each picture. A new
  picture leaves the questions in the others alone. It changes the answers
  counted in the statistics, and a little of the light on the piano's keys
  in the one or two pictures after it. A change that draws one more number
  changes the questions after it in the same picture.
- The commit named must be f2958ca or later. Before it, two runs of the
  same code gave different pictures.
- It knows only the screens in `cmd/preview/shots.go`. Sound, input and
  what moves are proved below.
- The browser's metal is lit by a shader, which these pictures do not
  use. `internal/material/metalgpu_test.go` compares it with the metal
  the other builds have.

## Does it sound the same, and save the same?

The golden trace follows some questions of each kind through everything:
every tone, spoken word and sound with its time, and what is saved. It is
text, compared with `internal/game/testdata/trace.golden`.

    go test ./internal/game -run TestTrace
    go test -tags touch ./internal/game -run TestTrace

The top of `internal/game/trace_test.go` tells how to read a difference,
and when to write the file anew.

## Are the rules of the questions the same?

The question table goes through all questions, and their rules only: what
is spelled, what sounds, what counts as right, how a wrong answer is
compared, and what the buttons say. It is
`internal/game/testdata/questions.golden`.

    go test ./internal/game -run TestQuestions
    go test -tags touch ./internal/game -run TestQuestions

A change that only draws its random numbers in another order changes the
trace, and nothing in this table.

Both need the display awake. CI runs them on a virtual screen.

## Is it as fast in the browser?

    scripts/speed-diff.sh origin/main

builds the page a phone gets with both versions of the code, and times
them as an iPhone 8 in a headless, muted Chrome. It walks by touch
through home, the statistics, a lesson and Spel, upright and lying
(`cmd/devtools/walk.go`). Two builds take some minutes, and the timing
from four to eight more.

Exit 0: nothing is slower by more than the noise. Exit 1: something is,
and it is named. Exit 2: the machine was too busy to tell.

With both built already, or to time one alone:

    go run ./cmd/devtools -iphone8 -against <base's folder> <folder>
    go run ./cmd/devtools -iphone8 <folder>

- Of each screen it tells the mean frame, the 95th percentile and the
  worst, and beside them the worst of the first visit, when pictures are
  made and sounds unpacked.
- The two builds take turns, three loads each, and three more when
  something seems slower. The slowest third is left out: other work on
  the machine makes a load slower, never faster. How it judges is told
  in `cmd/devtools/against.go`.
- Only the page's own work is timed. A heavier shader does not show.
- When a button moves, the walk stops and says so: the buttons' places
  are written in `cmd/devtools/walk.go`.

## Does the page open after an update, and without net?

    go test ./cmd/devtools

opens the real page and its offline worker (`web/sw.js`) in a headless,
muted Firefox: a first visit, a return before the copy is whole, a copy
cut off several times, a file of another build, another language, an
update from the worker of before Sak 396, with its store whole or half
filled, and visits without net. The game must come up though the loading
picture cannot. A stand-in takes the place of the game itself
(`cmd/devtools/worker_test.go`). It takes a minute or two, and is skipped
with `-short` and where there is no Firefox.

## What does a frame cost?

    PREVIEW_FRAMES=1 scripts/preview-diff.sh origin/main

takes no pictures. It measures what a frame allocates, and its time, on
some of the screens, before and after, twice each by turns
(`cmd/preview/measure.go`). It judges nothing: read the numbers.

GitHub does this too, beside the pictures. There the processor draws, so
the times show the game's own code and nothing of a graphics card.

To see where in the code a frame allocates:

    PREVIEW_FRAMES=1 PREVIEW_PROFILE=build/frames.pprof \
        go run ./cmd/preview build/preview mac
    go tool pprof -sample_index=alloc_objects -top build/frames.pprof

## Is it the same program?

For a change of comments, or of where lines are folded:

    scripts/program-diff.sh origin/main

builds every program with both versions of the code and compares them
byte for byte: the tools, the tests, and the game for a mouse, for
fingers, for Android and for the browser. Exit 0: nothing changed. Exit
1: it names the programs that differ. It takes a minute or two.

- Go keeps line numbers in a program, so both sides are built from
  copies where those are evened out (`scripts/evenout.go`).
- A new name, or a function in another place, does make another program.
  For a move, `git diff --color-moved=dimmed-zebra` shows that only the
  place is new.
- A long line made clearer with a named variable sometimes gives another
  program. That is no fault; prove it with the tests and the pictures.
- Without the NDK, or TinyGo and Emscripten, it says that Android or the
  browser is left out.
- It compares Go files only, and names any other file that changed.
