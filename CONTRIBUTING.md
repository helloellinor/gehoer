# Working on Gehør

Gehør is an ear training game in Go with raylib. The README says what
it is and how each platform is built;
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) is a map of the code. This
file is what you need before your first change.

## The first run

You need Go 1.26 and a C compiler. On Linux, raylib also needs the
headers CI installs (see `.github/workflows/go.yml`).

    git clone --recurse-submodules <the repository's address>
    cd gehoer
    go run ./cmd/gehoer              the Mac layout, in a window
    go run -tags touch ./cmd/gehoer  the phone layout
    go test ./...

Run everything from the repository's root: the game finds its files
by paths relative to it. If you cloned without the submodule,
`git submodule update --init` fetches it; the tests in
`internal/game` stop at once without it. On Linux with ALSA but no
sound card those tests crash: hide ALSA from them, as CI does.

Three fonts (Union Gothic and Ndot) are licensed and are not in the
repository. Without them the game draws its titles, digits and name
in its text font, Ubuntu, and everything else works as it should.
The scripts that package the game stop without them, so nothing is
published in the wrong fonts by mistake; `GEHOER_LISENS=` before the
script (set to nothing) packages it in Ubuntu.

To see a screen without opening a window:

    go run -tags touch ./cmd/preview build/preview
    go run ./cmd/preview build/preview mac

To see what your change does to every screen (the display must be
awake; `GEHOER_LISENS=` is for those without the licensed fonts):

    GEHOER_LISENS= scripts/preview-diff.sh origin/main

Or let GitHub do it: put the label `pictures` on the pull request.
[docs/PROVING.md](docs/PROVING.md) has more ways to show that a change
broke nothing, in what is heard too.

## Before you open a pull request

    gofmt -l .
    go vet ./...
    go test ./...
    go test -tags touch ./...
    go run ./cmd/texts -check

CI runs these, builds for Android, the Mac and the browser, and stops
at a line over 80 columns. Open the pull request against `main`.

A package may import only those in the rows below its own
(`docs/ARCHITECTURE.md`). When the test in `imports_test.go` fails, it
says which line broke that and what to do instead.

If your change touches the game or the web page, check that the page
still opens, and whether it got slower:

    scripts/speed-diff.sh origin/main

It opens both builds in headless Chrome with the screen of the phone
Gehør is made for, an iPhone 8, walks through the screens, and exits 1
when one is slower by more than the noise. Put its numbers in the pull
request. How it works is in [docs/PROVING.md](docs/PROVING.md), «Is it
as fast in the browser?».

After `scripts/package-web.sh`, the whole page is timed with

    go run ./cmd/devtools -iphone8

It adds a line to `docs/speed.jsonl` and says how it stands against the
last one. Commit that line when it is for the record, and take it out
again (`git checkout docs/speed.jsonl`) when it was a test. The times
are your machine's (an iPhone 8 is about four times slower than an
M-series Mac), so compare lines made on the same machine.

## Trying a change at once

This is for the owner's Mac, with the owner's phone on its cable. In the
folder of the change, with everything committed:

    go run ./cmd/try          on both; -mac or -phone for one of them
    go run ./cmd/try -n       build and check, and install nothing

It builds that commit, runs the quick tests, starts the Mac app hidden
and muted on a copy of the save, and puts the new version in the old
one's place. Progress is kept. It takes some ten to thirty seconds, and
ends with how long each step took. While the player is playing it waits;
`-now` does not. The settings show the commit and the branch beside the
version.

From any branch but `main` it is a trial, and never asks for newer
versions: the ones that are out may lack what is being tried. To follow
them again, run it once from `main`. A trial is never published
(`scripts/publish-test.sh` stops).

Then change, commit and run it again. The full checks above come before
the pull request; a try does not stand in for them. The branch must have
`cmd/try` in it: merge `main` in if it is older. The baked pictures are the
last release's, and it warns when the change may draw them otherwise.

**A try plays on the player's real save.** The next try may be of
another branch, or of `main`, that knows nothing of this one. So a change
being tried must never

- rename a key or a file, or give an old key another meaning or unit
- take away or reorder what the save points at by number or name
  (lessons, shapes, a program's ID; see «Where new things go» in
  `docs/ARCHITECTURE.md`)
- rewrite or shorten the logs, `svar.jsonl` and `bonus.jsonl`
- need a new key to be there: the older version leaves out what it does
  not know when it saves, so the key may be gone the next time

A new key with a sensible zero value is fine. If the save must change
more than that, try it on a copy (`HOME=<folder>`) till it is agreed.

Each version copies the save the first time it starts, and the last few
copies are kept. To list them, and put one back while Gehør is closed
(what is there now is copied first, so it can be undone):

    go run ./cmd/try -copies
    go run ./cmd/try -mac -restore 20261227-071530

The phone puts it back when Gehør is next opened. In a browser, in the
page's console, and then load the page anew:

    localStorage["gehoer-copies/restore"] = "20261227-071530 1"

The number at the end is any that was not used before. The copies there
are packed, and `gehoer-copies/` in localStorage has their names.

## Language

The code, its comments, the docs and commit messages are in English.
The player reads Norwegian (nynorsk), with bokmål, English and French
made from it.

Some names in the code are Norwegian on purpose: they are data that
something outside the code knows by name (saved files, the server's
routes, the voice's recordings). The end of `docs/ARCHITECTURE.md`
lists them. Do not rename them.

A text the player sees is written in nynorsk in the code. After you
add or change one, run `go run ./cmd/texts -apply`: it puts the text
in `localization.txt`, where its bokmål, English and French are
written, and writes the game's catalog from that file.
`docs/ARCHITECTURE.md` says more about it.

## Ways the code already has

Before you build something new, look for the way the game already
does it, and use that:

- a staff with notes: `Engraver.BeginStaff` and `Engraver.Notes`
  (`internal/notation/staff.go` and `note.go`)
- a button and its key: set `Key` on the button
  (`internal/control/button.go`) and read the same key in the
  screen's update (space, 1–9, return, escape)
- a new lesson, exercise, page or sound: the steps are in
  `docs/ARCHITECTURE.md`, «Where new things go»
- a part of the layout someone may want to move: pass its rectangle
  through `nudged` (`internal/game/layouttool.go`)

A file for one platform carries it in its name: `_tinyweb.go` the
browser, `_gl.go` every other, `_mac.go` and `_touch.go` the two
layouts.

## Tools and scripts

Scripts are POSIX `sh`; a tool that does more is a Go program under
`cmd/`, standard library only. No Python, please; the two old files
in `packaging/` are the only ones.

`scripts/publish-test.sh` and `scripts/release.sh` lay the game out on
the owner's server. You do not need them; to run the web build on a
server of your own, see «Running it on another domain» in the README.
