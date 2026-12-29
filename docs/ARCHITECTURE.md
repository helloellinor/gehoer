# A map of the code

Gehør is a game that trains the ear. It plays two tones, a chord, a
scale or a rhythm, and the player says what it was, on buttons or on a
piano on the screen. It is one Go program, drawn and sounded with
raylib, for the Mac, Android and the browser.

This map is for you who have never seen the code. Read it once from the
top; then open the files it names. How to build and run is in the
[README](../README.md), how to work here in
[CONTRIBUTING](../CONTRIBUTING.md), and how to show that a change broke
nothing in [PROVING](PROVING.md).

## The folders

    cmd/gehoer/     the program itself, a main file for each platform
    cmd/…           tools and the server, each told of at its top
    internal/       the packages the game is made of
    web/            the page round the browser build; web/wasm/ is the
                    glue between the page and the game
    scripts/        building, packaging, comparing, publishing
    android/        the Android project the game is packed into
    packaging/      the Mac app's icon and Info.plist; the voice's script
    assets/         fonts, the piano, the voice
    localization.txt   every text the player reads, in four languages

## The packages, from the bottom up

The packages stand in six rows, like the floors of a house. **A package
may import those in the rows below its own, and none above.** So the
rules can be tested without a window, and a screen can be read without
knowing the other screens.

`imports_test.go` in the root holds this. It fails with the file, the
line and what to do instead. A few packages rest on a neighbour in their
own row; that test lists each with its reason.

**Base**: each knows one thing, and nothing of the game.

- `files`: reads the game's files, and saves the player's.
- `threads`: starts work beside the game, where there are threads.
- `funnel`: tells the web page how far a player has come.
- `localization`: the four languages, and the names of notes and keys.
- `praise`: points, luck, ranks, and which word of praise wins.
- `drill`: what is practised, and what is remembered of the answers:
  programs, lessons, cards, progress, medals.
- `look`: colours, the theme, sizes, the screen and the clock.
- `sound`: plays the piano's recordings, and makes the short sounds.

**Rules**: how the game goes, with nothing drawn.

- `gamut`: spells a tone: which note on the staff it is, in which key.
- `quiz`: the kinds of question, and how each is asked and answered.
- `run`: a run of questions: the tones still to sound, the rules of
  Spel, of Vekeprøve and of the bonus round, which quick answers are
  praised, how an answer grades its card.

**Drawing**: what the screens are drawn with.

- `bake`: pictures that are slow to work out, kept ready.
- `stopwatch`: times the parts of a frame, in a measuring build only.
- `material`: puffy buttons, candy and metal.
- `control`: buttons and lists, and the fingers, mouse and keys.
- `notation`: a staff with its clef, signs and notes.
- `piano`: the piano on the screen.

**Shared**: what several screens need.

- `kit`: the fonts, the lettering, the player of sounds, in one value.
- `layout`: where each thing stands: sizes in, rectangles out.
- `effects`: what flashes and flies over the screen.
- `voice`: the recorded voice, and what it says.
- `splash`: the picture shown while the game loads.
- `commons`: the state every screen shares (`State`), and a page's
  header.

**Screens**: each draws its own, and knows no way to the others.

- `menus`: home, the lists of lessons, statistics, medals, settings.
- `chips`: the small pieces over a question: score, stars, lives.
- `staff`: the staff of a question: which notes are shown, in which
  colours.
- `scoreboard`: the board that ends a run.
- `rhythm`: Rytme, a bar struck back in time.
- `ladder`: Tonestige, the half step against the whole step.
- `signature`: Faste forteikn, the key signatures.
- `nextstep`: Neste steg, the next tone of a scale found on the piano.

**Program**: what ties it together.

- `game`: the question screen, the way between screens, and what an
  answer sets off.
- `dev`: the developers' tools that draw with the game; only `cmd/`
  uses it.

A second wall stands beside the rows. The server and the statistics
(`cmd/server`, `cmd/analyse`) run where there is no screen, so neither
they nor what they import may import raylib. The rules may not either.
The same test holds that.

When a package needs something from above, it does not import it. It says
what it needs, and the one above hands it over. `quiz` asks a `Host` to
sound a tone, and the game is that host (`internal/game/quizhost.go`).
`ladder` asks an `ExerciseFrame` whether the way back was pressed
(`internal/commons/exerciseframe.go`).

## One frame, from input to drawing

The game draws sixty times a second, or as often as a phone's screen
asks. Each time it does two things: `Update` changes what is so, and
`Draw` shows it.

1. `cmd/gehoer/main.go` opens the window, makes the game with
   `game.New` and calls `Run`. The browser has its own main file, and
   there the page calls for each frame.
2. `Run` (`internal/game/game.go`) goes to the loop, `loop.go` or
   `loop_tinyweb.go`. On the Mac the loop rests while nothing moves or
   sounds.
3. The frame begins with the canvas: always 800 units high, or 800 wide
   on a phone held upright, and scaled to the window. All places in the
   code are in these units.
4. `Update` first does what is the same on every screen: it keeps the
   player of sounds and the voice going, and calls `control.BeginFrame`,
   which gathers this frame's fingers and clicks.
5. Then it calls the open screen's own update. `pages`, in
   `internal/game/screens.go`, is the table of screens: an update and a
   draw for each. `g.Screen` says which is open, and to go to another
   screen is to change it.
6. Last, `Tick` moves what moves by itself (`internal/game/tick.go`).
7. `Draw` (`internal/game/draw.go`) paints the ground, calls the open
   screen's draw, and lays the effects over it.

Drawing changes nothing: a frame drawn twice is the same picture.
`internal/game/drawtwice_test.go` holds that.

On the question screen the piano is drawn to a picture of its own before
`Update`, and that picture is laid on the screen in `Draw`.

## One question, from asked to answered

1. **A lesson begins.** `startLesson` (`internal/game/lesson.go`) finds
   the lesson in its program and asks `quiz` for the kind of question it
   holds: interval, chord, scale, degree or the circle of fifths. From
   here on `g.q`, the question (`question.go`), asks that kind.
2. **A choice is drawn.** `newQuestion` (`asking.go`) has `g.q.draw` pick
   one of the lesson's choices. In Spel, `run.Blitz` picks, and leans
   towards what the player mixes up.
3. **It is spelled.** `g.q.spell` has the kind make the question: a root,
   and its tones as they are written on the staff.
4. **It sounds.** `g.q.queue` hands each tone, with its time, to the
   `Timeline` (`internal/run/timeline.go`). Each frame plays those that
   are due.
5. **The player answers**, with a button, a key or the piano. The input
   is read in `updateExercise` (`exercise.go`, `pianoinput.go`), and all
   three ways end in `answer` (`answer.go`).
6. **It is judged.** `onRight` or `onWrong` (`reward.go`) brings the
   sound, the points and the praise.
7. **It is remembered.** `record` writes the log and the medals, and
   grades the card, which decides when the shape is asked again.
   `counted` (`habit.go`) adds it to the day's goal and the streak.
8. **It goes on.** After a wrong answer `g.q.compare` plays what was
   asked against what was answered. Then `next` (`lesson.go`) asks the
   next question, or ends the run with its board (`scoreboard.go`).

The files with no folder named are in `internal/game`. Rytme, Tonestige,
Faste forteikn and Neste steg go their own way: `startLesson` opens their screen,
and their own package does the rest.

## Where new things go

### A lesson

Add a `Lesson` to its program in `BuildPrograms`
(`internal/drill/programs.go`): the title, the choices, how it is played
and how many questions.

- **Put it last in its program.** The player's results are saved by the
  program's ID and the lesson's number. In the middle, it would take
  over another lesson's results.
- For the same reason a program's ID never changes, and a new chord or
  scale stands last in its list in `Shapes`. The intervals told apart by
  ear must stand before those only read, so ask before adding one.
- A new program also needs a place in `BuildGroups`, or no card on the
  home screen leads to it.
- Rytme's stages are in `internal/drill/rhythm.go`.
- Then `go run ./cmd/texts -apply`, for the title's translations.

### An exercise

If it is asked like the others, one question with buttons or the piano,
it is a kind in `internal/quiz`: a type with the methods of `quiz.Kind`,
found by `Set.For` from the lesson's `drill.Kind`. The table of all questions
(`internal/game/questions_test.go`) then gets the new kind's rows.

If it needs a screen of its own, make a package beside
`internal/ladder`, which is the smallest to copy:

1. A `Page` that holds `*commons.State` and a `commons.ExerciseFrame`,
   with `Start`, `Update` and `Draw`.
2. A field on `drill.Program` that says the program is of this sort, as
   `Step` does.
3. In `internal/game`: a field in `Game`, its state handed over in
   `wire` (`core.go`), the bridge in `ownpages.go`, and a branch in
   `startLesson`.
4. The package's row in `imports_test.go`, and its line above.
5. A screen, as below.

### A page

1. A constant last among the screens in `internal/commons/commons.go`.
2. Its update and draw in `pages` (`internal/game/screens.go`).
3. Its name in `screenNames` (`internal/game/funnel.go`), and the word
   for it in `cmd/analyse/dropoff.go`.
4. What opens it: often a home card (`openHomeCard`). `leaveOnBack` is
   the update of a page that only shows something.
5. A picture of it last in `cmd/preview/shots.go`, so that every later
   change is compared on it too.

A page is given its time and its pointer: `look.Seconds`, `drill.Now`
and `look.MousePos`. Pictures that are slow to make go through
`bake.Later`. The pictures are compared with all of these held still.

### A sound

- **A short sound** is made in code in `internal/sound`; `click.go`
  shows how. Make it in `makeSounds` (`internal/game/game.go`), under
  the loading picture, since it takes time. If several screens use it,
  keep it in `kit.Kit`.
- **A tone** is a time and a pitch on the `Timeline`. A page of its own
  calls `PlayLater` on the shared state; a kind of question calls
  `Sound` on its host.
- **A sound in time**, to be struck along with, is put on the `Track`
  (`internal/sound/track.go`) ahead, with the second it is to begin on.
  `internal/rhythm/time.go` shows how, and `docs/AUDIO.md` why.
- **A line for the voice** is spoken with `g.speak`. What the voice says
  is in `internal/voice/voicelines.go`; the recordings, one file for
  each line, are in `assets/stemme`. A line with no file is silent, so
  `internal/voice/recordings_test.go` fails until it is recorded. `go run
  ./cmd/pronounce` has a page, `/nye`, for listening to the new ones.
  A line may have several ways to be said (`cheers`, `praises`,
  `Rhymes`): a new one goes last, since the files are numbered in that
  order, and `choice.go` says none again before the others, except
  `favourites`, which come more often.
  A new line an answer can bring goes in `internal/game/readyvoice.go`
  too. The recordings are kept packed, and only those that may be said
  next are unpacked, on a thread of their own (`internal/voice/ready.go`):
  a whole language unpacked takes 50 to 105 MB. `TestLinesAreReady` fails
  for a line that was forgotten; it is said all the same, but unpacked in
  the frame that asks for it.

## The platforms

Each main file in `cmd/gehoer` fills in a `game.Platform`
(`internal/game/platform.go`): the theme, the fingers, the way back, the
clock. What is left out means the game's own way.
`cmd/gehoer/hooks_test.go` reads every platform's file, and wants a
reason for each thing left out.

Two build tags choose the code:

- `touch`: the phone's layout, for fingers. Without it, the Mac's.
- `tinyweb`: the browser's build, made with TinyGo.

The end of a file's name often tells the same: `_touch.go` and `_mac.go`
are the two layouts, `_tinyweb.go` the browser, `_gl.go` all but the
browser.

A third, `audiodebug`, is for finding what makes the sound crackle on
Android ([AUDIO](AUDIO.md)); players never get it.

For Android raylib-go is a copy with a few places changed
(`cmd/patchraylib/changes.go`), made by every script that builds for it
(`scripts/raylib-android.sh`).

One of the changes is how the game gets something to draw on
(`native/display.h`). It asks for a surface with smoothed edges (four
samples), and where the phone has none, for less, a step at a time. The log
tells which step it was: `adb logcat | grep "GEHOER: picture"`. A phone with
nothing to draw on gets a message, with EGL's error in it, and the game
closes (`internal/game/nopicture.go`).

In the browser TinyGo turns the game into LLVM's code, and Emscripten
joins it with raylib (`scripts/build-wasm.sh`; `cmd/irfix` mends the
calls between the two). `cmd/webpage` makes the page from
`web/index.html`. TinyGo's memory is slow to clean up, so code that runs
every frame should allocate nothing.

The first time a build starts, the game copies what is saved before it
reads it (`internal/drill/copies.go`, called from `internal/game/saved.go`).
The copies lie in `copies/` beside the saved files, and in a browser under
`gehoer-copies/` in localStorage.

Android backs up all that lies in the app's storage but what
`android/res/xml/backup_rules_12.xml` names (`backup_rules.xml` on Android
11): the game's own files, and a trial's `rhythm.json`, measured on that phone
alone. More than 25 MB and it would back up nothing.

The game's own files lie in the APK, and raylib reads them from the disk, so
a start writes them out, once for each build (`cmd/gehoer/gamefiles.go`).
Beside them a file, `.whole`, holds the stamp of the build whose set is all
there. It is taken away before the first file is written and comes back after
the last, so a start that was cut short is done again by the next. Each start
looks at the names and sizes, and at every byte of the music font, and writes
what does not fit. The log tells: `adb logcat | grep "game's files"`. On a
full phone, or with a music font that cannot be read, the player gets a
message and the game closes.

A save that cannot be read is left as it is; what is played meanwhile is
saved beside it as `.apart` and joined later. The same file,
`internal/drill/twogames.go`, takes in what the game in another tab has
saved. Play that no account has is kept in the browser under
`gehoer-aside/` when the player signs in (`web/account.js`).

The apps can share progress with the web through an account, but it is
switched off until the way to sign in is decided ([ACCOUNTS](ACCOUNTS.md)).

The game in a browser never waits for the server. It asks for the
progress (`gehoerBegin`) and begins with what the browser has. Is the
signed-in account's own progress still to come, it begins at nothing, and
all that is played is that account's. Signed out before the progress
came, that play waits in `gehoer-aside/` with the account's id, and is
laid on top when the account is back. Newer progress is put in place only
at home, between two rounds (`TakeSaved` in `internal/game/saved.go`), with
what was played meanwhile on top. Every request has a time limit, and a
server that fails is asked again later and later, at times that differ from
browser to browser, and never before the time it gives in `Retry-After`.

The page notes where it was last in step with the account
(`gehoer-in-step`): the sums, how long each log was, and who had won what.
What has been played since is laid on top of whatever the account has by
then, so two devices that have played at once need no merging on the
server. Each browser counts what is won in it under a name of its own
(`gehoer-part`), in `earned.json` in what it sends, and so nothing is
counted twice, not even points that no answer tells of. When nobody can
tell what is new, the server keeps both sides and answers `apart`, and the
page then says that saving fails: never «saved» of what the account can't
show.

The game is kept on the device, to open without net. The page fills the
copy while the game runs (`web/keep.js`), one file at a time, and goes on
where it was cut off. Each file is checked by its sum. Only a whole copy is
taken over by the worker (`web/sw.js`); the old copy stays till then. Of
the recordings, the game and the copy fetch only those of the language in
use (`gehoerVoiceOf` in `web/index.html`), and another's when it is chosen.

## The server and the tools

`cmd/server` keeps accounts, progress and classes for those who play in
a browser. Older progress never takes the place of newer there; what two
devices each have of their own is kept in `apart/` (`guard.go`). Started
with `-merge`, it merges the two (`mergeuploads.go`, rules in `merge.go`),
and lays what an account had before its first merge in `before-merge/`.
The way back is the same program without `-merge`, and not an older one:
that does not know whose the points are. Every device names what it wins,
and the sum is exact. Where a page from before the names has gone its own
way, the sum is what the answers tell of: never less than any one device
had, too low at worst, and never too high. When much is sent at once, some
are asked to come back later (`load.go`). Its routes are listed at the top
of `cmd/server/main.go` and `cmd/server/classes.go`. `cmd/analyse`,
Gehørsanalyse, reckons from the answers what each player mixes up, for the teacher's page.

    preview          draws every screen to a picture
    previewcompare   compares two folders of such pictures
    texts            keeps localization.txt and the code in step
    devtools         plays the game in a browser, to time it
    layouttool       a window for moving things about; the build has
                     it draw the pictures to bake
    icon             draws the app's icon, for every build
    fetchraylib, irfix, webpage     parts of the browser build
    patchraylib      raylib-go as the Android builds have it
    try              puts a change on the owner's own Mac and phone
    audioreport      reads the log of the sound's tests on a phone

These three no script runs. Each is for when what it makes is to change:

    chipicons        draws Gehørsanalyse's glyphs, cmd/analyse/hus/sukker
    voicelines       lists what the voice says, for packaging/stemme.py
    pronounce        pages for choosing how the voice says a name, and
                     for hearing new recordings; makes them, with IPA

## The texts

A text is written in nynorsk where it is used. `Tr`
(`internal/kit/kit.go`) gives it in the language shown.

**To change a text, change it in `localization.txt`.** It has five lines
for each: the text as the code has it (`=`, left alone), then what is
shown in nynorsk, bokmål, English and French. Then

    go run ./cmd/texts -apply

writes the game's catalog and the web pages' lists from the file, and
adds to the file any text that is new in the code. Fill in its bokmål,
English and French there and run it again. A text the code no longer has
is moved to the end, under `unused`; `-prune` takes those out. `-check`
changes nothing and fails when something is out of step, or when a text
has no French. CI runs it.

A text put together as the game runs is not in the catalog. In bokmål and
English it is turned word by word, which often reads badly, so prefer
whole texts. In French word by word would be wrong nearly every time: the
adjective comes last and follows its noun («stor ters», «tierce
majeure»). Such a text is taken apart by `internal/localization/french.go`
instead, and one it does not know is shown in nynorsk.
`TestFrenchScreens` (`internal/game`) plays every page in French, English
and bokmål, and fails on such a text and on a word the other two leave in
nynorsk; add its words or its pattern there, or the word to its list.

Until the player chooses a language, the game starts in the first of the
device's that it has, else in English, text and voice alike. Every build
hands over the device's list (`Languages`, `internal/game/platform.go`) and
one function picks (`internal/localization/device.go`). The save holds the
choice in `lang`, and in `langAtStart` whether the game follows the device:
`device`, or the language a player had before the rule (2026-12-28), which
nobody loses (`tongueAtStart`, `internal/game/game.go`) but those who only
opened the game and left (`internal/drill/untouched.go`).

On the web the page picks by the same rule (`web/language.js`), and the
game and the voice ask it (`StartLanguage`). An account's save is shared by
browsers with different languages, so there `langAtStart` is neither read
nor written: each browser has its own in `gehoer-start-language`, which is
never sent. A browser whose storage is cleared is as a new one: with none
of the game's languages it then starts in English, also for a player who
had nynorsk there before.

French, the rest of it:

- The player is «tu» throughout.
- Type an ordinary space before `! ? : ;` and a straight `'`: `-apply`
  puts in the narrow space no line breaks at, and `’`.
- Notes are do ré mi. The letters that press keys stay letters.
- Its recordings (`fr-`) are its own: a line without one is silent, never
  said in another language. The last word of a name is mostly an
  adjective, so it is cut out of a sentence with a noun it agrees with
  (`frenchFall`, `internal/voice/spokenfrench.go`).

## Names that are data

Some Norwegian names must stay, because something outside the code knows
them:

- what the game saves: `framgang.json`, `svar.jsonl`, `bonus.jsonl` and
  their keys; in a browser the same under `/gehoer-lagra/…` in
  localStorage, and `gehoer-namn`, `gehoer-okt` and the like
  (`web/account.js`)
- the server's routes and JSON keys (`/gehoer-lagring/framgang`,
  `klasse`, `bli-med`, `elevar`, `nivaa` …), and the folders of its data
- `sw.js` and `sw-topp.js`: a browser knows a service worker by its
  address
- the recordings in `assets/stemme`, each named after the line it says
- the published addresses (`spel/`, `prøv/`), and `versjon.txt`,
  `versjon-mac.txt` ([UPDATES.md](UPDATES.md)) and `utgaave.txt`, which the
  apps and the release script read
- the tags `slept-1.0.<number>`, one for each release, on the commit it
  was built from. The number is the Mac app's version; in the three
  oldest, up to `slept-1.0.1023623`, it is the Android app's, and that
  last one does not tell what the app was built from
- the dials of the layout tool (`heim.logo.ståande` …), kept in JSON
  files by that name

Rhythm's syllables (`ta`, `ta-a`, `ta-ka`) are the method's own words.
