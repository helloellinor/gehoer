# Gehør

Ear training and note reading: intervals, chords, scales, the circle of
fifths and rhythm, as a game. One program written in Go with raylib,
built for macOS, Android and the browser.

The texts the player sees are Norwegian (nynorsk, with bokmål, English
and French translations). The code, its comments and these documents
are in English.

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) is a map of the code, for
one who has never seen it. [CONTRIBUTING.md](CONTRIBUTING.md) is what
you need before your first change.

## Try it

You need Go 1.26 and a C compiler (on a Mac, Xcode's command line
tools). On Linux raylib needs some headers too: the packages are listed
in `.github/workflows/go.yml`.

    git clone --recurse-submodules <the repository's address> gehoer
    cd gehoer
    go run ./cmd/gehoer              the Mac's layout, in a window
    go run -tags touch ./cmd/gehoer  the phone's layout
    go test ./...                    the tests
    go test -tags touch ./...        the same, for the phone's layout

Run everything from the repository's root.

To draw every screen to pictures, with no window shown:

    go run ./cmd/preview build/preview mac
    go run -tags touch ./cmd/preview build/preview lying
    go run -tags touch ./cmd/preview build/preview upright

To see what your change does to them, against another commit:

    GEHOER_LISENS= scripts/preview-diff.sh origin/main

`GEHOER_LISENS=`, set to nothing, draws with a free font in place of the
licensed ones (below). The tests that draw, the pictures and the
comparison open a hidden window, so the display must be awake. GitHub can
do the comparison for you: put the label `pictures` on a pull request.
[docs/PROVING.md](docs/PROVING.md) has the other ways to show that a
change broke nothing.

## What you need for the packages

- Go 1.26
- TinyGo and Emscripten, for the browser build
- ffmpeg, to tune the piano recordings for the browser build
- Xcode's command line tools for the Mac app; the Android SDK and NDK
  for the Android app

A git submodule holds the music font. If you cloned without it:

    git submodule update --init

Three of the game's fonts (Union Gothic, Ndot) are licensed and are not
in the repository. Every script that packages or publishes the game
fetches the missing ones over rsync from `heim:gehoer-lisens`
(`scripts/fetch-fonts.sh`) and stops if it cannot; set
`GEHOER_LISENS` to another `host:folder`, or put them in
`assets/fonts/hus/` by hand. See `.gitignore` for their file names.
Without them `go run` and `go test` work as they should, with Ubuntu
in their place; to package without them, set `GEHOER_LISENS` to
nothing (`GEHOER_LISENS= scripts/package-mac.sh`).

## Building

Every script is run from anywhere; each begins by going to the
repository's root.

    scripts/package-mac.sh       the Mac app, in build/Gehør.app
    scripts/package-android.sh   the Android app, in build/Gehoer.apk
    scripts/bake-assets.sh       bakes the pictures (assets/baked), tunes
                                 the piano, draws the icon
    scripts/package-web.sh       the whole web page, in build/tinyweb-side

The three packages need what `bake-assets.sh` makes, so run that
first. The baked pictures are not in git: they follow the layout and
the fonts on the machine. `go run` works without them, working each
picture out the first time it is shown.
raylib 5.5 is fetched from GitHub the first time (`cmd/fetchraylib`),
with three places changed; that file says which and why. The Android
scripts build with a changed copy of raylib-go too (`cmd/patchraylib`).

## The browser build

Go and raylib are one WebAssembly program: TinyGo writes the game as
LLVM bitcode, and Emscripten builds raylib and links the two
(`scripts/build-wasm.sh`; the glue is in `web/wasm/`). The sound
runs on a thread of its own. Fingers get the phone's layout
(`finger/`), mouse and keys the Mac's (`mus/`); the page picks one
(`web/wasm/start.js`).

The page round the game is `web/index.html`: the way in, the player's
name, the account, the loading picture, the home screen prompt and the
service worker. The teacher's page is `web/teacher.html`.

**The server must send two headers** with every file, or the page may
not share memory between threads and the game will not start:

    Cross-Origin-Opener-Policy: same-origin
    Cross-Origin-Embedder-Policy: require-corp

The page must also be served over HTTPS (or from localhost).

To see what a slow frame is spent on, on the device itself:
`TINYWEB_MEASURE=1 TINYWEB_THREADS=1 scripts/build-wasm.sh`. The page then
sends every line back to the server as a request to `/report`.

## The server for accounts, progress and classes

`cmd/server` keeps a copy of the progress of those who play in a
browser, under an account (a passkey or a code), and the classes of the
teacher mode. Standard library only; the data are plain files.

    go run ./cmd/server -port 8735 -dir data

With `-page` it serves the page too (see the next part).

A teacher makes a class on the teacher's page and gets a class code. A
pupil who types the code on the way in is in the class, and the teacher
then sees the name the pupil wrote and the pupil's progress. What each
pupil gets right and mixes up comes from Gehørsanalyse (the `-analyse`
flag); without it the teacher's page shows the overview only.

## Running it on another domain

One program serves the whole game, the page and the accounts, on one
port:

    scripts/bake-assets.sh && scripts/package-web.sh
    go run ./cmd/server -domain gehoer.example.org \
        -page build/tinyweb-side -dir data

Put anything that gives it HTTPS in front of 127.0.0.1:8735 (Caddy,
nginx, Tailscale Funnel). `-page` sends the two headers above with
every file. `-domain` is the domain the page is served from: the
passkeys belong to it. The page itself uses its own address, so it
needs no setting; served over plain http (a test on localhost) it
plays, but keeps no account and sends nothing.

A web server that sends the files itself can send them packed and let
browsers keep them: [docs/SERVING.md](docs/SERVING.md).

The domain is the one setting, and no domain is in the code. The
server takes it as `-domain`, or else from `GEHOER_DOMAIN`, and does
not start without it. The scripts take `GEHOER_DOMAIN` from the
environment, or else from its line in `.env` in the repo's root:

    GEHOER_DOMAIN=gehoer.example.org

`.env` is not in git; `.env.example` shows it.
`package-mac.sh` and `package-android.sh` build the domain into the
apps, which ask it for a newer version (without it they ask none);
`publish-test.sh` and `release.sh` stop without it. With `-n` the
two only tell what they would do.
Gehørsanalyse's `hent` sends to the domain built in
(`go build -ldflags "-X main.domain=$GEHOER_DOMAIN" ./cmd/analyse`),
or else to `GEHOER_DOMAIN`. Whose the logs are it takes from `-spelar`,
or else from `GEHOER_PLAYER`; without either it sends nothing, and lists
the players there are. It finds both in `.env` too.

`publish-test.sh` lays a test version out, and `release.sh` makes the
tested version the one people get. They copy over ssh to one
particular server (heim) in the folder `/ellinorlinnea/gehoer/`; on
another server the command above is enough. `publish-test.sh` records
the commit it built (`utgaave.txt`), and stops when a file here is
changed or new and not committed; `-n` prints the check. The Android
app it gives out is the one last built: when that was from another
commit, it says which, and goes on. `release.sh` marks the commit
released with the tag `slept-1.0.<version of the Mac app>`, and pushes
it to GitHub. It never moves a tag: if the tag is on another commit,
it stops before anything is changed on the server. It also stops when
the version people have now has no such tag in the clone: a fresh one
needs `git fetch --tags` ([docs/UPDATES.md](docs/UPDATES.md)). The line in
`web/index.html` that sends `heim.bitraf.no` on to HTTPS (at the
domain `publish-test.sh` fills in) does nothing on any other domain.

## Gehørsanalyse

`cmd/analyse` reckons what each player gets right and mixes up, from
the answers `cmd/server` keeps, and gives it to the teacher's page:

    go run ./cmd/analyse -data analyse-data \
        -lagring data -adresse 127.0.0.1:8440
    go run ./cmd/server -analyse http://127.0.0.1:8440 …

`-lagring` is the server's `-dir`. Its own page, on its address,
shows every player; keep it off the open internet. Two of its fonts
are the licensed ones and are not in git; the page uses Ubuntu
without them.

The server's `-pack` lets the browsers pack their old answers, which
then take a sixth of the room. It is off until asked for, since what is
packed stays packed: a page, a server or a Gehørsanalyse from before
packed logs does not see those answers. Turn it on when none of them is
in use any more. It does nothing without `-analyse`, or with a
Gehørsanalyse that can't read packed logs.

## Sound and licences

The piano is the Salamander Grand Piano by Alexander Holm, CC BY 3.0
(https://creativecommons.org/licenses/by/3.0/). The recordings are in
`assets/piano`; see `LICENSE-Salamander.txt` there.

The code is GPL-3.0-or-later (see `LICENSE`). The Leland font is under
the SIL OFL.
