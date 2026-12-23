# A map of the code

Gehør is one Go program. The largest part is the package
`internal/game` (the exercise screens, the frame, and the navigation
between screens); the home screen and the pages behind it are
`internal/menus`, the rhythm exercise `internal/rhythm`; the rest are
packages they lean on, the program's entry points for each platform, and the web
page round the browser build.

Folders, files, names in the code and comments are in English (the
game was written in nynorsk for its first year). What is still
Norwegian is either a text the player sees, or a name that is data and
must stay (see the end of this map). The build tag and the settings
of the browser build are called `tinyweb` and `TINYWEB_…`.

## The top level

    cmd/gehoer/     the program: one main file for each platform
    cmd/…           tools and the server; each has a comment at its top
    internal/       the game and the packages it uses
    web/            the page round the browser build
    web/wasm/    the glue between the game and the browser
    scripts/        building, packaging, publishing; fetch-fonts.sh
                    gets the licensed fonts for every package
    android/        the Android project the Go library is packed into
    packaging/      the Mac app's Info.plist and icon; the voice's script
    assets/         fonts, the piano, the voice; the baked pictures
                    (assets/baked, made by bake-assets.sh, not in git)
    fastlane/       the store listing for Android
    files*.go       the files built into the program on Android

## Where to start reading

1. `cmd/gehoer/main_desktop.go` and `main.go`: the window is opened,
   `game.New()` makes the game, `Run()` loops.
2. `internal/game/game.go`: the `Game` type, `New`, `Update`.
3. `internal/game/screens.go`: the table of screens, each with its own
   update and draw.
4. `internal/game/draw.go`: `Draw`, and the drawing of the exercise
   screen.

One frame is `Update` (input, the state of the question, sound) and
then `Draw`. Everything is drawn on a canvas 800 units high
(`view.go`) and scaled to the window.

## The program for each platform (`cmd/gehoer`)

    main.go, main_desktop.go      macOS (and any desktop)
    main_android.go               Android: the phone's edges, back, haptics
    main_tinyweb*.go              the browser build (TinyGo + Emscripten)
    newversion_*.go               the Mac app looks for a newer version
    ioscorner.go                  the corner radius of each iPhone's screen

Each fills in a `game.Platform` (`internal/game/platform.go`): the
theme, the taps, the back gesture, the clock … A hook it leaves nil means
the game's own way. `New` puts it in place with `applyPlatform`, and that
is the only place. `cmd/gehoer/hooks_test.go` reads the source of every
build and fails when one leaves a hook unset without a reason written
there: forgotten, it would show on that platform only.

What is a variable still, is so for the tools and the tests, which hold
the game still or listen to it: `look.Seconds`, `look.FrameSeconds`,
`look.Pointer`, `drill.Now`, `sound.Heard`. No platform sets them.
`look.DisplayAsleep` is asked before there is a window, by tools and tests
only, so it is a plain function.

## `internal/game`, by what the files are about

The frame, the screens, the state:

    game.go        the Game type, New, Run, Update
    question.go    a question is asked, and in which clef (what it asks:
                   internal/quiz)
    quizhost.go    what the kinds of question may ask of the game
    answer.go      an answer is judged and recorded
    bonus.go       the bonus question with a hidden tone
    lesson.go      a lesson or a review starts, goes on and ends
    exercise.go, pianoinput.go   input on the exercise screen and the piano
    playback.go    when the question and the comparison sound, and how a
                   name is said to its tones
    core.go        what every screen shares (its state:
                   internal/commons)
    screens.go     the screens' table of pages (the screens
                   themselves: internal/commons)
    loop*.go       the frame loop on each platform
    view.go        the canvas, scaling, the pointer, panels
    warm.go        what is made ready under the loading picture

The exercises, as they are played and drawn (what they ask, the
lessons, the cards and what is saved: internal/drill):

    blitz.go       «Spel», the endless game with lives and a clock, as
                   it is asked, said and sounded (its rules:
                   internal/run); blitzdraw.go draws its clock
    comeback.go    what is asked again when the player has been away
    circleoffifths.go   the circle of fifths
    ownpages.go    the tone ladder and the key signatures: the bridges
                   to internal/ladder and internal/signature
    scaledegrees.go   the degrees of a key
    rhythm.go      rhythm: the bridges to internal/rhythm

The screens:

    draw.go            the exercise screen
    exercisebuttons.go   the answer and control buttons
    chips.go           what the chips at the top show, and the counting
                       behind it (their drawing: internal/chips; the
                       header of a page: internal/commons)
    exercise_mac.go, exercise_touch.go, mac.go   its two layouts:
                       what they are made from (where things then
                       stand: internal/layout; the home screen's Mac
                       row: internal/menus)
    medals.go          answers counted for the medals as they are
                       given, and a new medal said (the rules:
                       internal/drill; the page: internal/menus)
    menupages.go       home and the pages behind it
                       (internal/menus): what home, rhythm and the
                       score board ask of the game (menuFrame:
                       menus.HomeFrame, rhythm.Frame and
                       scoreboard.Frame), and the bridges to them;
                       where the scrolling lists stand
                       (updateScroll); the newer version fetched
                       (updateNewer); Version
    scoreboard.go      a run ends (endRun): what its board is given to
                       show, what is said and celebrated on it, and
                       where it leads (the board itself:
                       internal/scoreboard)

Notes, the piano, text:

    staff.go       what the question's staff is to show, and where it
                   stands (internal/staff draws it)
    piano3d.go     the 3D piano in the exercise: what it shows each
                   frame (a piano.Frame; internal/piano draws it);
                   pianokeys.go the names on its keys, and when a
                   tone may light one
    (the language shown, Kit.Tongue, is turned on the settings page:
    internal/menus; the languages: internal/localization)
    voice.go       the game's side of the voice (internal/voice): what
                   it speaks with, and where its words flash

(The fonts, text and the name: internal/kit.)

The look of the game's own parts (the material itself is
internal/material; colours, sizes and the theme internal/look;
buttons internal/control; the clock band, and all that flashes and
flies over the screen, internal/effects).

Reward and habit (the rules of the score, the combo and the luck:
internal/praise; how it all looks: internal/effects):

    juice.go       the score of a run, and where its points rise from
    reward.go      what a right answer, a wrong one and the hidden
                   tone bring
    flash.go       where the flashes stand on each screen
    habit.go        the streak and the daily goal, as shown and said
                    (their counting: drill/progress.go)
    reminder.go  the reminder

Sounds made in code: made in internal/sound (click.go, clap.go,
thwock.go); when a button thwocks is the game's:

    thwock.go      keyHit, keyThwock, thwock

Tools built into the game:

    layouttool.go  the layout tool (scripts/layout-tool.sh): the
                   moves; its panel is in internal/dev
    fordev.go      the few doors internal/dev draws the game's
                   glyphs through
    freezewatch*.go   the freeze watch on the Mac
    (timing of each part of a frame, a measuring build:
    internal/stopwatch)
    preview.go, preview_kinds.go   the states cmd/preview draws the
                   game in: pages, Spel and boards; then the lessons,
                   kind by kind

A file ending in `_tinyweb.go` is for the browser build with TinyGo
(the build tag `tinyweb`; Go's own `js` is not in use), `_gl.go` for
every other; `_mac.go` and `_touch.go` are the two
layouts.

## The other packages

From the bottom up: `look`, `bake` and `material` know nothing of the
game, and each builds on those before it; `control`, `piano`, `kit`
and `drill` build on these; `effects` builds on `kit` and `praise`;
`gamut`, which spells the tones, and `quiz`, the kinds of question,
build on `drill` alone, and `run`, what a run of questions goes by, on
`drill` and `gamut`;
`layout` says where things stand, on top of `look`, `control` and
`piano`; `commons` holds the state every screen shares, on top of
`kit`, `drill`, `praise`, `run` and `layout`; the exercises with a screen of
their own, `rhythm`, `ladder` and `signature`, and `menus`, home and the
pages behind it, build on `commons`, and
`scoreboard`, the boards that end a run, on `commons`, `effects` and
the rows of `menus`; `chips`, the small pieces at the top of a question,
draws with `effects`, and with what home's row in `menus` has too: its
measures on the Mac and the stack of cards; `staff`, the staff on the
same screen, is given a `quiz` question and builds on `kit`, `layout`,
`notation` and `piano`; `game` uses them all and
holds the navigation between screens. `dev` sits above `game`, for the
tools in cmd/ only.

    internal/look          colours, sizes, the theme, the screen and
                           its corners, the clock (look.Seconds, which
                           cmd/preview stops)
    internal/bake          pictures worked out once, when the game is
                           built, and read from assets/baked. Its doc
                           comment tells who bakes, and what happens
                           when a picture is missing
                           (go doc ./internal/bake):
                           bake.go      a picture by its name, read or
                                        worked out (Picture, Later,
                                        RunLater), and written when
                                        GEHOER_BAKE is set
                           texture.go   pictures as raylib's textures
                                        (Texture, PixelTexture)
                           The name must tell all the picture hangs
                           on; material.MarkMetal puts the metal's
                           measures in it.
    internal/stopwatch     times each part of a frame (Part,
                           PartsDone), in a build with the tag
                           `measure` only; empty in every other
    internal/control       buttons, their moods, panels and docks, the
                           scrolling list, and the fingers, mouse and
                           keys that press them (control.BeginFrame
                           each frame)
    internal/piano         the 3D piano's model and shader, and its
                           Surface: the keys' animation and the
                           picture drawn from a Frame (surface.go,
                           render.go). Lights, the keys lit in gold
                           (lights.go); Range, the tones it has keys
                           for (range.go); KeyAt, the key under a
                           finger (keyat.go)
    internal/effects       what flashes and flies over the screen
                           (Stage): it is given every place, and
                           knows nothing of what stands there.
                           stage.go     sparks, flying stars, the
                                        sounds due, shake and jump
                           popup.go     flashes, letter by letter,
                                        and rising points
                           leads.go     the look of each lead
                           moods.go     the moods of the luck
                           struckdigits.go   digits in metal
                           sparks.go, timeband.go   the sparks and
                                        the clock band, by shaders
    internal/layout        where everything stands: functions from a
                           canvas and some sizes to rectangles. They
                           draw nothing and remember nothing:
                           phone.go     the exercise on a phone
                           mac.go       the exercise in the Mac's
                                        window
                           header.go    the title, its subtitle and
                                        the way back
                           pages.go     the tone ladder, the key
                                        signatures, the circle of
                                        fifths, the rows of answers
                           kept.go      Kept: a layout kept until
                                        what it was made from changes
                           TestLayoutTable in game holds every
                           rectangle to a golden table.
    internal/splash        the app's loading picture, as the web page
                           has it (web/loading.js)
    internal/voice         the recorded voice: voice.go its queue and
                           the timing of its words on screen,
                           voicefiles.go its recordings in each
                           language, voicelines.go what it says and
                           the lines its files are made from
    internal/commons       the state every screen shares (State, which
                           the game's core embeds): the kit, programs,
                           progress, cards, the open Screen, the voice;
                           which lessons are open (LessonOpen);
                           header.go, a page's title, the way back
                           and the room under them; rank.go, the
                           line with the rank and its points;
                           later.go, the tones that wait for their
                           moment, one Timeline for every screen, and
                           StopTones, which stops the sound and
                           clears it; exerciseframe.go, what the
                           ladder and the signatures need from the
                           game round them (ExerciseFrame).
                           It imports nothing of game.
    internal/scoreboard    the boards that end a run (Board). Show
                           takes the run's Result; Update gives the
                           player's Choice, Tick the Events (a new
                           rank, the closing lines) for the game to
                           say, and Draw only draws:
                           scoreboard.go   the board itself: its
                                        layout, the score, the
                                        numbers, the rank's bar
                           lesson.go, review.go, gameover.go
                                        what is each board's own,
                                        and its buttons
                           weeklytestanswers.go   the answers of a
                                        Vekeprøve
                           preview.go   the runs made up for
                                        cmd/preview
                           It imports nothing of game.
    internal/chips         the small pieces at the top of a question's
                           screen (View): it is given what they show and
                           only draws, and tells where they stand:
                           score.go     the score, and the combo in its
                                        note
                           stars.go, tally.go, listen.go, pencil.go
                                        the stars; lives, balls and
                                        tally; «Lytt»; the pencil
                           header_touch.go, row_mac.go   how the phone
                                        and the Mac set them out
    internal/staff         the staff of a question's screen (View): it is
                           given the question as it stands, and draws
                           it; it imports nothing of game:
                           staff.go     the staff drawn, its length,
                                        the key's signature, and the
                                        bonus round's star and name
                           notes.go     which notes stand on it, in
                                        which colours and columns
                           glow.go      the notes that sound: the
                                        difference, the way home
                           band.go      Band, over the hidden notes, as
                                        it slides
    internal/rhythm        the rhythm exercise (Page): a bar heard or
                           read and struck back in time with a click.
                           round.go     the round, its click, layout
                                        and update (Start, AskCard,
                                        Update)
                           judge.go     strokes timed and judged,
                                        the answer kept as a card
                           draw.go      the screen drawn (Draw), and
                                        Preview for cmd/preview
                           notes.go     the bar written in the music
                                        font (NoteFont)
                           page.go      Page, and Frame: what the
                                        game provides round it
                           It imports nothing of game.
    internal/ladder        Tonestige, the tone ladder (Page): the half
                           step against the whole step, heard and then
                           shown.
                           page.go      the questions and the answers
                           draw.go      the staff and the buttons
                           It imports nothing of game.
    internal/signature     Faste forteikn, the key signatures (Page):
                           the signs shown and the key named on the
                           circle of fifths, or the other way.
                           page.go      the questions, the answers and
                                        the scale played
                           draw.go      the discs on the circle, the
                                        staff and the buttons
                           It imports nothing of game.
    internal/menus         the home screen and the pages behind it,
                           drawn; where they lead stays in game
                           (screens.go). A page with something to
                           tell has a Preview: made-up progress for
                           cmd/preview to show:
                           frame.go     the room for a page of charts
                           home.go      the home screen (Home): the
                                        name on its staff, the chip
                                        of stars and streak, the
                                        gear; HomeFrame, what it
                                        needs of the game
                           homecards.go   its cards (Buttons, Kind):
                                        their layout and texts
                           machome.go   the Mac's row of gear, streak
                                        and stars (MacGlyph, MacGap)
                           newversion.go   the button for a newer
                                        version (NewerPressed)
                           beta.go      the «alfa» tag by the name
                           statistics.go   the statistics (Stats):
                                        right, wrong, mixed up
                           collection.go   the medals won
                                        (Collection), read through
                                        Medals; the medals' row of
                                        the home card (DrawMedalRow)
                           settings.go  the settings (Settings), and
                                        the language turned
                           lessonlist.go   a program's lessons
                                        (LessonList), and the glyph
                                        for questions (DrawCardStack)
                           rows.go      the shape of a menu row, the
                                        lists' and the Vekeprøve
                                        answers' (RowH, MacRowH,
                                        RowCorners …)
                           scroll.go    where a list is shown, and
                                        the paper over what scrolled
                                        up
                           It imports nothing of game.
    internal/kit           what every screen draws and sounds with
                           (Kit, which commons.State embeds):
                           kit.go       the fonts, the engraver, the
                                        player and its clips; Tr
                           fonts.go     loading the fonts, the name
                                        on the home screen
                           lettering.go text: measured, centred,
                                        wrapped (wrap.go)
                           puffylogo.go, cuttag.go   the puffed name
                                        and the tag beside it
    internal/drill         what is practised, without drawing:
                           programs.go  the kinds of question
                                        (Kind, Shapes) and the lessons
                           cards.go     one thing to recognise
                                        (Card), spaced repetition
                                        (FSRS), the answer logs
                           progress.go  what is saved between runs,
                                        the streak and the daily goal
                           mastery.go   how well each shape is known
                                        (Mastery), and the medal that
                                        earns
                           rhythm.go    the rhythm stages and bars
                           spacing.go   inside a run: ARTS (Kellman),
                                        which interval comes next
                           drill.Now is the date all of it reads;
                           cmd/preview stops it
    internal/gamut         tones spelled: which note on the staff a tone
                           is written as, and which key it is. Its doc
                           comment teaches how the notes are counted
                           (go doc ./internal/gamut):
                           gamut.go     the two counts (Tone,
                                        NaturalMidi, MiddleC), the
                                        place on the staff (StaffPos,
                                        BassShift)
                           spell.go     shapes spelled up or down,
                                        inversions, the way home to
                                        the tonic
                           circle.go    the circle of fifths: places,
                                        neighbours, key signatures
                           Only sums: it imports drill alone.
    internal/quiz          the kinds of question on the exercise screen
                           (Kind): interval, chord, scale, degree and
                           the circle of fifths. Each says what is so
                           for it (Traits), draws and spells its question
                           (Spell), sounds it (Ask), knows what a key
                           answers and what a button is called, and what
                           is heard after a right answer (Right) and a
                           wrong one (Compare). Set.For finds the kind,
                           once as a lesson, a card or a run begins
                           (setKind, lesson.go).
                           It imports drill and gamut alone. What it
                           needs of the game, the clock, the sound and
                           the voice, it asks of a Host, which is the
                           Game itself (internal/game/quizhost.go).
    internal/run           what a run of questions goes by:
                           timeline.go    the tones still to sound, each
                                          with its time
                           blitz.go       the rules of Spel (Blitz): the
                                          lives, the levels, the clock,
                                          which interval is asked next
                           weeklytest.go  how far a Vekeprøve has come,
                                          and what was answered
                           grade.go       how an answer grades its card
                           Draws, sounds and says nothing: it is told of
                           an answer or of the time, and tells what
                           follows.
    internal/sound         the piano, the voice's clips, tones, and the
                           sounds made in code: knock, pop, twinkle,
                           clap, claves, thwock
    internal/material      pictures in candy and metal, point by point:
                           cushion.go   how high a shape stands (balloon,
                                        boxBlur), and candy
                           puffpixels.go   ink puffed up, for the icon
                           satin.go     the game's metal
    internal/notation      a staff, its clef, its notes and their signs:
                           staff.go     the empty staff and where it
                                        stands; key signatures
                           note.go      notes in a column or side by
                                        side, and their glow
                           band.go      the band behind what is asked
                           engraver.go  which glyphs go where on a staff
                           commands.go  the lines and glyphs the engraver
                                        asks for, kept in order
                           raylib.go    draws them on the screen
                           musicfont.go the music font, its measures, and
                                        the numbers of the signs the
                                        game draws
                           measures.go  staff spaces in pixels
                           It imports files and look alone.
    internal/localization  the three languages (lang.go), their word
                           lists and catalog, and the names of notes,
                           keys and intervals in each
    internal/files         reading the game's files, saving its state
    internal/threads       starting work on a thread, where there are any
    internal/funnel        marks where a player has come (web build only)
    internal/dev           the developer tools that draw with the
                           game, above it: the layout tool's panel
                           (panel.go), the app's icon (icon.go), the
                           chips' icons (candyicons.go) and the sheet
                           of metal faces (metalface.go); used by
                           cmd/layouttool, cmd/icon, cmd/chipicons

## The browser build

    scripts/build-wasm.sh   TinyGo → LLVM bitcode → Emscripten, with raylib
    cmd/irfix              mends how Go passes structs to C in the bitcode
                           (truth.go clang's side, sig.go TinyGo's,
                           call.go the calls, parse.go reading the IR)
    cmd/fetchraylib         raylib's source, with three places
                           changed
    web/wasm/glue.c   the start, one frame, the Go heap, the page's
                            state kept for Go, the thread that unpacks
                            recordings
    web/wasm/random.h       the random bits Go's math/rand is made of
                            (random_test.c tries them, in CI)
    web/wasm/platform.js     what the page tells the game (dark mode,
                            fingers, back, language)
    web/wasm/start.js    fetches the game with the loading picture
    web/wasm/funnel.js     sends the funnel's events to the server: the
                            load, the sound, screens, answers, frames/s
    web/wasm/report.js     measuring: sends the program's lines back
    web/index.html          the page; cmd/webpage makes the build's page
                            and the teacher's page from it
    web/account.js          the account, the progress on the server,
                            classes
    web/sw.js               keeps the game on the device

## The server

`cmd/server` (accounts, progress, classes, and the funnel: where
players stop): `main.go` with the routes, `auth.go`, `account.go`,
`progress.go`, `classes.go`, `funnel.go` and `helpers.go`, with tests.
The routes are listed at the top of `main.go` and `classes.go`.

## The tools in `cmd`

    gehoer        the game itself
    server        accounts, progress and classes
    analyse       Gehørsanalyse: what each player gets right and
                  mixes up, for the teacher's page (server -analyse);
                  main.go has the way through its files
    layouttool    the layout tool's window
    preview       draws every screen to a picture, with no window shown
    previewcompare   compares two folders of those pictures;
                  scripts/preview-diff.sh runs both (below)
    icon          the app's icon
    chipicons     the chips' glyphs and comparison sheets
    metalcompare  metal by the CPU beside metal by the graphics card
    voicelines, pronounce   the voice's lines and how they are said
    devtools      drives the game in a browser, to test; -iphone8
                  opens the web build as an iPhone 8, walks through its
                  screens by touch and times them (docs/speed.jsonl);
                  scripts/speed-diff.sh compares two commits (below);
                  -starts only sees that the game starts with no error,
                  and CI runs it on every browser build
    fetchraylib, irfix, webpage   parts of the browser build (above)

## Proving that only comments or folding changed

    scripts/program-diff.sh origin/main

builds every program with the code of the commit named and with the
code as it stands here, and compares them byte for byte: the tools, the
tests, the game for a mouse and for fingers, for Android and for the
browser. When nothing has changed it says so and exits 0; else it names
the programs that differ and exits 1. It takes a minute or two.

- Two plain builds differ as soon as a line is folded: Go keeps line
  numbers in the program, orders some instructions by line and column,
  and cgo names its functions by a hash of the file's text. So both
  sides are built from copies of the Go files with that evened out, by
  `scripts/evenout.go`.
- A new name, or a function moved to another place, does make another
  program. For a move, `git diff --color-moved=dimmed-zebra` shows that
  only the place is new.
- A long line made clearer with a named variable gives sometimes the
  same program and sometimes not. When it does not, that is no fault:
  prove it with the tests and the pictures (below).
- Android and the browser need their tools (the NDK; TinyGo and
  Emscripten). Without them it says that they are left out.
- Only Go files are taken from the commit. It names any other file that
  changed, which must be judged by eye.

## Proving that a refactor changed nothing on screen

    scripts/preview-diff.sh origin/main

draws every screen `cmd/preview` has with the code of the commit
named and with the code as it stands here, in all three layouts, light
and dark, and compares them (`cmd/previewcompare`). When nothing has
changed it says so and exits 0. When something has, it exits 1, says
of each screen how many pixels differ and where, and lays before and
after side by side in `build/preview-diff/side-by-side`. With the upright
phone come a few pictures of home on low screens (`lowScreens`), as in a
browser that keeps its bars: there the cards have the least room.

GitHub does the same when asked, with no display and nothing to wait for
on your own machine: put the label `pictures` on a pull request, or name
two commits (`.github/workflows/pictures.yml`). It draws with Ubuntu in
place of the licensed fonts.

    PREVIEW_FRAMES=1 scripts/preview-diff.sh origin/main

takes no pictures, but measures some of those screens: what a frame
allocates, and its time, before and after, twice each by turns
(`cmd/preview/measure.go`). GitHub does this too, beside the pictures.
There the processor draws, so its times show what the game's own code
does, and nothing of the graphics card's work.

- The display must be awake: raylib opens no window without one, not
  even a hidden one. cmd/preview and the tests of internal/game that
  open a window say so and stop.
- The commit must be f2958ca or later; before that, two runs of the
  same code gave different pictures.
- Both sides are drawn with the fonts and the `assets/baked` that lie
  here. With none baked the pictures are worked out, which gives
  slightly different ones, but the same on both sides.
- The questions come from one row of random numbers. A change that
  draws one more or one less changes every question after it.
- It proves only the screens and states in `cmd/preview/shots.go`.
  Sound, input and what moves are not in it.

What the player hears, and when, is proved by the golden trace: every
tone, spoken word and other sound of each kind of question, and what is
saved, written down as text and compared with
`internal/game/testdata/trace.golden`.

    go test ./internal/game -run TestTrace
    go test -tags touch ./internal/game -run TestTrace

It needs the display awake too. CI runs both on a virtual screen. The
top of `internal/game/trace_test.go` tells how to read a difference and
when to write the file again.

The trace follows a few questions through everything. The question
table goes through them all, and tells of their rules only: what is
spelled, what sounds, what counts as right, how a wrong answer is
compared and what the buttons say, for each answer and each way to be
asked. It is `internal/game/testdata/questions.golden`, written by
`internal/game/questions_test.go`:

    go test ./internal/game -run TestQuestions
    go test -tags touch ./internal/game -run TestQuestions

A change that only draws its random numbers in another order changes the
trace, and nothing in the table.

A new screen must take its time from `look.Seconds` and `drill.Now`,
the pointer from `look.Pointer` (as `look.MousePos` does), and its
worked-out pictures from `bake.Later`: those are what cmd/preview
holds still.

## Proving that a change made nothing slower

    scripts/speed-diff.sh origin/main

builds the page a phone gets (TinyGo, for fingers, with threads) with
the code of the commit named and with the code as it stands here, and
times both as an iPhone 8 in a headless, muted Chrome
(`cmd/devtools/against.go`). It walks by touch through home, the
statistics, a lesson's question while it sounds and a piano key goes
down, the two seconds after a right answer, and Spel, held upright and
lying down (`cmd/devtools/walk.go`). Exit 0: nothing is slower by more
than the noise. Exit 1: something is, and it is named. The timing takes
some four minutes, and eight when something seems slower.

With both built already, or to time one build alone:

    go run ./cmd/devtools -iphone8 -against <base's folder> <folder>
    go run ./cmd/devtools -iphone8 <folder>

- Of each screen it tells the mean, the 95th percentile and the worst
  frame, from the second visit on, and beside them the worst frame of
  the first visit, when pictures are made and sounds unpacked.
- The two builds take turns, three loads each. The slowest third is left
  out: whatever else the machine is at makes a load slower, never
  faster. Something is slower when every load left of the new build took
  longer than every one left of the base, and the middle ones differ by
  more than the noise, and by at least a tenth and 0.06 ms in the mean
  (a quarter in the others, which hang on a few frames). When something
  seems slower, or the loads differ much, three more of each are timed,
  and all six are judged.
- It also prints how much loads of the same build differ, and the
  machine's load. When the noise in the mean is still over a fifth, it
  says that it cannot tell, and exits 2.
- The page is kept awake between the frames. The game's work in a frame
  is so light that a quiet Mac turned its clock down for it, and the
  same frames took from two to five times as long.
- Only the page's own work in a frame is timed. What the graphics card
  does with it is not seen: a heavier shader does not show here.
- It tells how often the game collected its memory, and how long the
  frames took that this fell in. A build from before 0e8e40f may be
  slow there by chance: a pointer the loading left on the stack could
  keep a dead table alive, read through every time, some 20 ms. If a
  base shows that, put `wipe_stack` (glue.c) in it and compare again.
- The game is not changed for this. The page's random numbers, clock,
  language and theme are set from outside, and the walk knows where it
  is by what the game tells the funnel (`internal/funnel`). The buttons'
  places are written in `walk.go`: when a button moves, the walk stops
  and says so.

## The texts the player sees

The texts are written in nynorsk where they are used, as string
literals. `g.Tr` (internal/kit/kit.go) gives a text in the language
shown, through `Language.Tr` (internal/localization/lang.go):

1. The catalog, `internal/localization/catalog_texts.go`, holds each text
   whole in nynorsk, bokmål and English. A text found there is shown
   as the catalog has it.
2. A text the catalog lacks (one built at run time) is turned word
   by word by two lists (`toBokmal` in lang.go, `toEnglish` in
   english.go). That is how every text was made before, and it gives
   half-translated sentences.

**To rewrite a text, change it in `localization.txt`** at the top of
the project. It holds every text of the game and of the two web
pages, four lines each: the text as the code has it (`=`, the key,
left alone), and what is shown in nynorsk, bokmål and English.

    go run ./cmd/texts -apply

brings the file and the code together: it writes the catalog and
the list `texts` in the script of `web/index.html` and of
`web/teacher.html` from the file, and adds to the file any text new
in the code. A text the code no longer has is kept at the file's end
under `unused`, so that a text only reworded can be given its old
bokmål and English; `go run ./cmd/texts -prune` then takes such texts
out. Commit what they change with the text. `go run ./cmd/texts
-check` writes nothing and fails when `-apply` would change a file or
`-prune` would take a text out: CI runs it, so a text changed in the
code alone is caught there, and `scripts/publish-test.sh` stops on it,
so what it publishes is what is committed.

The pages are written in nynorsk. Their scripts swap each text
between the tags for the list's, and ask for the rest with `t("…")`.

## Names that are data, and stay as they are

These are Norwegian and must not be renamed, because something outside
the code knows them by name:

- what the game saves: the files `framgang.json`, `svar.jsonl`,
  `bonus.jsonl` and their keys; in a browser the same under the
  localStorage keys `/gehoer-lagra/…`, and `gehoer-namn`, `gehoer-okt`
  and the like (web/account.js)
- the server's routes and JSON keys (`/gehoer-lagring/framgang`,
  `klasse`, `bli-med`, `elevar`, `nivaa` …), listed at the top of
  cmd/server/main.go and classes.go, and the folders of its data
- the service workers' file names, `sw.js` and `sw-topp.js`: a browser
  knows a worker by the address of its file
- the voice's recordings in assets/stemme: each file is named after the
  line it says
- the published addresses (`spel/`, `prøv/`) and `versjon.txt`,
  `versjon-mac.txt`, `utgaave.txt`, which the apps and the release
  script read
- the tags `slept-1.0.<number>`, one for each release, on the commit it
  was built from. The number is the Mac app's version; in the three
  oldest, up to `slept-1.0.1023623`, it is the Android app's. That last
  one was moved by later releases, so it does not tell what the Android
  app was built from
- the dials of the layout tool (`heim.logo.ståande` …), kept in JSON
  files by that name

Rhythm syllables (`ta`, `taa`, `tiki`) are the method's own words.
