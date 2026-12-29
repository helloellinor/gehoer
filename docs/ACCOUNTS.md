# Accounts in the apps

How the Mac and Android apps are to share progress with the web. The
player signs in through the browser. An app has it only when it is built
with `GEHOER_ACCOUNTS`; without, nothing shows in the settings.

## What is there

    internal/drill/accountsync.go      whose the files are, and taking in
    internal/drill/accountdocument.go  what is sent, and what comes back
    internal/drill/accountexchange.go  the questions to the server
    internal/drill/accountlines.go     only the lines the other lacks
    internal/game/accountsync.go       when: at the start, after a round,
                                       on leaving the window and on return
    cmd/gehoer/account.go              asks the server (not in a browser)
    cmd/gehoer/signin.go               signing in and out; beside it the
                                       Mac's and Android's own halves
    cmd/server/appsignin.go            the server's side, and its page
    cmd/server/devices.go              where one is signed in
    cmd/server/addedlines.go           takes the new lines
    cmd/server/mergeuploads.go         merges, when started with `-merge`

The game knows only `drill.Account`: a name for the account, a name for
the device, and `Exchange`. It never sees how the player signed in, nor
the key. The sign-in fills in that one interface.

- **Nothing waits.** The net is asked on a thread of its own. What comes
  back is put in place only at home and in the list of lessons, and only
  if nothing was played since it was sent.
- **Without net** nothing is said; a line in the log, and the next round
  asks again.
- **The row in the settings** says «Logg inn» when nobody is. Signed in, it
  has the time they were last in step, or the date, on green. Pressed, it
  asks at once and says «Logg ut» for four seconds; pressed again then, it
  signs out.
- **Refused** (400, 413, 507) the row turns red and the time stands. The
  game asks again after an hour, or when the row is pressed: what is
  refused is most often too much, and would go over the net in vain.
- **Off the drawing.** What comes back is written beside the save, read
  and counted on that thread too. The game's own thread only renames the
  files.
- **Killed midway.** Before the answer has come, nothing has changed. As
  soon as the first file is put in place, `account.json` says so, and the
  next start does the rest before anything is read.
- **Leaving on Android** begins a send at once (`Platform.OnLeave`): the
  game's loop stands still from then on, and only Go's other threads run.
- **Copied first.** Before anything of an account's is taken in for the
  first time, the save is copied to `copies/`.
- **Several accounts.** The progress on the device is one account's at a
  time. Another's lies in `accounts/<id>/` until they are back. Whoever
  signs in first on a device brings what was played there.
- **Signing out** moves nothing. The player plays on, and it is sent when
  that account signs in again.
- **Measured of the device** (`measured/rhythm.json` on the Mac,
  `rhythm.json` on Android, from trial builds) is left out of it all: it
  is not sent, not copied, not laid aside with an account and not taken
  in. Only the files named in `syncedFiles` go with an account, and only
  those named in `copies.go` are copied.
- **Settings of the device** (voice, buzz, reminder, key names) are not
  sent, and the language chosen on the device stands.

## The key on the Mac

macOS lets only the very build that made a keychain item read it, unless
the app is signed by one of Apple's paying developers. The item has a list
of its own for it (`partition_id: cdhash:…`), and a certificate of our own
changes nothing there. So the updated app may not read what the old one
kept: it was refused (−25293) in a keychain in `~/Library/Keychains`, as
the player's own is. A keychain kept elsewhere has no such list, so a
trial there shows nothing.

**So the updater hands the secrets on** (`cmd/gehoer/handover_mac.go`).
When the new app is in place, the old one starts it with
`-take-the-players-secrets`, gives them through a pipe, and the new one
keeps them as its own. Tried with the updater itself, in a keychain like
the player's:

    the new app, after the update      signed in as before
    the old build, started again       signed out
    another program                    refused
    code put into ours (DYLD_…)        kept out
    an item planted under our name     deleted, and made anew

- **The hardened runtime** (`codesign --options runtime`) keeps other
  programs' code out of ours. An app without it has no signing in.
- **Put in place in another way** (`package-mac.sh install`, `cmd/try`, a
  download by hand) the app is handed nothing, and the player signs in
  again. The progress stays. The updater knows what it hands the secrets
  to, since it fetched that app itself a moment before, and checks it once
  updates are signed ([UPDATES.md](UPDATES.md)). An installer would
  have to ask the old app for them, or the old app trust whatever lies in
  its place. Any program running as the player can do both.
- **What is left open:** between the new app being put in place and being
  started, a program already running as the player could swap it.
- **Moved to a new Mac** with all else, the app is signed out there.

## The hardened runtime, for those who have the app

Tried on 2026-12-28 on macOS 27.3: the whole app, under a name and with a
save of its own, updating itself as it does today (`replaceApp`).

- **macOS asked nothing.** The app fetches the zip itself, so it has no
  quarantine mark.
- **Progress and settings stay.** They lie in `~/Library/Application
  Support/gehoer`, which does not depend on the signature.
- **The game runs** with it: sound, files, the update and the drawing. No
  entitlement was needed.
- **Fetched in a browser** the app is refused at first, as today, and the
  player must allow it in System Settings.
- **The way back** to a build from before is an update like any other. It
  has no signing in, and the progress stays.

## The key on Android

A key in the Android Keystore that never leaves it encrypts the token
(AES-GCM), and the result lies in `getNoBackupFilesDir()`, so no backup
has it. Tried on an emulator, not on a phone.

## Measured

On 2026-12-28, with 36,000 answers and 3,000 cards (7.4 MB). A frame is
16 ms. How long the game's own thread is held:

    the Mac, busy with other work   1–12 ms  (before: 242–330)
    its slow cores, held back       2–6 ms   (before: 563–1010)
    the game on an emulator         2.4 ms

The rest takes 0.1–0.9 s on the other thread. The emulator runs on the
Mac's processor. A real phone is not tried.

On an emulator with Android 16, against a server on the Mac:

- After Home, the app's threads went on for 70 seconds with other apps
  opened in between. Then Android froze it. An answer that took 25
  seconds came through.
- Frozen midway, the server keeps what it was sent. The app goes on when
  the player is back, and asks again.
- Killed 16 times at different moments, before the answer, while it was
  made ready and after it was in place, with points won on both sides
  each time: every point and answer was there at the end.
- Go's https works with Android's own certificates.

## Only the new answers

The apps used to send all of the save after each round, and the server
took no more than 8 MB: about 40,000 answers. Now an app asks how the
account's logs begin, and sends the lines after the last place where its
own are the same (`internal/drill/accountlines.go`). The answer comes
back the same way. A file that is the same on both sides is left out.

The server puts its own lines in again, and has the document that would
have been sent whole. It goes the way of every upload. So a lost answer
or the same sent twice changes nothing, and the guard and the merge are
as they were.

    GET  /gehoer-lagring/progress/marks   how the logs begin
    PUT  /gehoer-lagring/progress/added   the new lines, gzipped

Measured on 2026-12-28 with 36,000 answers and 3,000 cards, all
different:

                                    before     now
    the first time, sent            7.8 MB     0.93 MB
    a round of 20 answers, sent     7.8 MB     164 KB
    nothing new, sent               7.8 MB     0.3 KB
    20 from another device, back    7.8 MB     2 KB
    a new device, back              8.1 MB     0.94 MB

Of a round, nearly all is the cards: `kort.json` goes whole when one of
them has changed. With 60,000 answers a round is the same 164 KB. The
server takes some 0.4 s and 130 MB of memory for it, and 1.4 s and 390 MB
with 140,000 answers.

- **The limits.** 8 MB for what is sent and for what is kept, each as it
  is, packed or not. 32 MB for the same unpacked: about 160,000 answers.
  No more than two are unpacked at once.
- **A save of more than 8 MB plain** is kept with its logs packed. That
  needs `-pack`, and a Gehørsanalyse that reads them. Without, it is
  refused (413), and what is kept stands.
- **Decided 2026-12-28, by the user: the server runs without `-pack` for
  now**, because what is packed stays packed. Only an account past 8 MB
  needs it, so the first version does not wait for it. Up to the limit
  all works without.
- **In good time:** as an account's progress grows past 4 MB, and past
  each MB after it, the server's log has a line that begins with
  `NEARLY FULL`, with the size. When the server starts there is one more,
  with how many are past 4 MB already. It does not say whose it is. Whoever
  looks after the server is to be told of the line for each MB; the player
  is not. The one at the start says nothing new after a restart, so the
  watch passes it over.
  A browser is full first, at some 30,000 answers (about 6 MB), as long
  as it may not pack them. At heim's pace in December 2026, 46 KB a day,
  4 MB is some 80 days away and a full browser some 130.
- **Two devices that each fit, and together do not:** the second is laid
  beside (`apart/`) and told 413, so its row turns red. Nothing is lost,
  and they are joined at an upload once there is room.
- **The browsers** send to `framgang` as before, and read packed logs
  since before 5c018de5.
- **The way back.** The server of 5c018de5 answers 404 to the two routes,
  and the app sends it the whole. It keeps and gives out what is packed.
  A save of more than 8 MB it refuses, until the newer runs again. Tried
  with both programs in turn on one folder: nothing was lost.

## Signing in

Decided 2026-12-28, by the user: Gehør's own server. The passkey belongs
to the site, so it is used in the browser, never in the app (RFC 8252,
with PKCE).

    GET  /gehoer-lagring/app/sign-in    the page that asks
    POST /gehoer-lagring/app/proof      the passkey or the code, just used
    POST /gehoer-lagring/app/allow      yes: a one-time code
    POST /gehoer-lagring/app/token      the code: the app's session
    POST /gehoer-lagring/app/sign-out   the app's session ends

- **The app** makes a secret and opens the page with the secret's hash and
  a word of its own (the state). They stand after the `#`, which is sent
  to no server and comes in no log.
- **The page** says what is asking and what the device calls itself. Only
  a press on «Ja», with the passkey or the code there and then, lets it
  in. That the browser is signed in already is not enough.
- **The one-time code** lasts three minutes and one try. It goes only to
  the browser that said yes, and from there to the app on the same device:
  on the Mac to a port on 127.0.0.1 the app listens on, on Android to
  `no.gehoer:/signed-in`. The page can't choose another place.
- **The app** trades it and the secret for a session. If the same code
  comes again, two have it, and the session ends.
- **An app's session** ends when it has not been used for 180 days.
- **At most 30** questions a minute from one address, on `proof`, `allow`
  and `token` together, apart from the count for progress. One who has
  IPv6 counts as one with the whole /64.
- **At most 6** proofs, and 6 one-time codes, wait for one account. One
  more takes the oldest away. There is no limit for all accounts together,
  for a stranger could fill it and keep everyone out.
- **The address** is the first in `X-Forwarded-For`. From outside it is
  right, since Funnel writes it itself. Whoever has a shell on the machine
  can ask 127.0.0.1 and write what they like there, and so pass by these
  limits.
- **From the machine itself** is what comes from 127.0.0.1 with no header
  that begins with `X-Forwarded-`. The studio's reader asks so, and has
  places of its own that nobody outside can fill. What comes through
  Funnel comes from 127.0.0.1 too, but always with the header, and a
  visitor who sends one of their own gets no further: any at all makes it
  a visitor.

## When many ask at once

What is too much is told «busy» (503), and never waits in line for long.
A player plays on, and is in step later.

- **1000 requests** open at once, and 100 from one address, so that no one
  takes them all. `konto` counts like the others. Signing out and the
  health check are always answered, and the machine itself has 100 places
  of its own.
- **Four at a time** read the folders of codes and sessions, which `konto`
  and `devices` need, and two more from the machine itself.
- **200,000 entries** in what is sent: cards, answers and the like. Fifty
  years of a test each week is 137,000. It stops a document of tiny
  pieces, which takes far more memory than room on the disk.
- **Known, and left so:** someone with ten or so IPv6 networks (/64) can
  hold all 1000. The others are then told «busy» as long as it lasts, and
  play on.

## What a token may do

Gehør's progress, and nothing else. An app's session is kept in a folder
of its own, `appsessions/`, and not in `okter/`. The routes there were
look only in `okter/`, so an app's token opens none of them: not the
passkeys, the code, the classes or the studio's reader. Only `framgang`,
`progress/…` and ending itself take it.

## A lost phone

The page `/gehoer-lagring/app/devices` lists where the account is signed
in, and signs out one, or all the others.

    GET  /gehoer-lagring/devices             the devices of the account
    POST /gehoer-lagring/devices/end         {id}: that one is signed out
    POST /gehoer-lagring/devices/end-others  all but the browser that asks

- **What is kept** of an app: the account, the app, the device's name and
  when it signed in. The file's own time is the day it was last used. A
  browser's session holds the account's name and nothing more, as before,
  so it is listed as «Nettlesar» with the day it signed in.
- **The id** in the list is made from the session's hash. It can end a
  session and never open one.
- **Who may.** Only a browser that has used the passkey or the code within
  ten minutes. A session will not do, for it may be the lost phone's.
- **What the lost phone does then.** It gets 401 at its next exchange and
  asks no more. What is saved on it stays on it: this ends its way to the
  account, and does not wipe the phone.
- **The rest of a lost phone.** If the account's code was kept on it, it
  must be replaced (`byt-kode`). A passkey is taken away where the phone
  keeps its passkeys.
- **The way back.** A server from before does not know `appsessions/`. The
  apps are then signed out, and keep their progress. With the newer server
  again they are signed in as they were.

## Looked for, and what is left

Gone through on 2026-12-28, each with a test or a trial.

- **A stolen or a sent link.** The code goes to an app on the device where
  «Ja» was pressed, and never to who made the link. That app refuses it,
  for it did not ask (the state).
- **A code used twice** ends the session it gave. One tried without the
  secret is used up.
- **Another app that takes our link** on Android gets a code without the
  secret. On the Mac there is no link to take.
- **A page that tricks.** No page may frame ours, «Ja» needs the passkey or
  the code each time, and what the device calls itself is shown as text.
- **Logs and backups.** The server's log, the app's and Android's have no
  token, code or secret. The server keeps only their hashes. Android's
  backup leaves the secrets out.
- **Ended or idle** sessions get 401 at once. The row turns red, and the
  progress stays.

What is left:

- **A hostile app may start a sign-in of its own** and call itself Gehør.
  The page can't tell. If the player says yes, it reaches the progress,
  and nothing else. On Android a verified link would stop it: a file on
  the domain (`assetlinks.json`), and an https address to come back to.
- **Whoever can change a page on the domain** can ask for the passkey in
  our name. So it was before, too.
- **A browser's session** can add a passkey or change the code without
  proving anything anew, as before. After a lost phone: sign out the
  others, then look at the passkeys and make a new code.
- **A server put back from a backup** has the sessions that were ended
  since. Empty `appsessions/` then, and all apps sign in again. Each
  browser sends what the backup lacks the next time it is open. One that
  signs out and in again before that takes the older progress in place of
  its own, for it believes that the server had it all: open the page once,
  and wait until it is saved, before signing out.
- **The count per address** trusts `X-Forwarded-For`, which Funnel writes
  itself («Signing in», above). Only someone with a shell on the machine
  can make one up.
- **Programs running as the player** can read the save itself, signed in or
  not.

## Putting it out, and taking it back

Five steps, in this order. Each has its own check and its own way back, and
**each waits for her yes**.

`scripts/release.sh undo` goes back one release, and no further. If a step
took two releases, it gives the first of them and not the step before. Run it
from the clone that released; from another, look first (UPDATES.md, «Undo»).

1. **What the server is built from is in `main`**: the points that count
   once (#349, #352, #359), and the log that tells of a nearly full
   account in time (#351).
   - Check: CI is green on the very commit that is built, both «Go» and
     «Browser build».
   - Back: nothing runs from it yet.
2. **The new server, and `-merge` the same evening** («The server's step»,
   below). First without `-merge`, for a short check only: it then does as
   today's, and two that differ are laid beside each other. The limits on
   load and time, and the new routes (`progress/…`, `app/…`, `devices`),
   are there from the start.
   - Check, before `-merge`: the list under «Look», and that a browser
     which is signed in saves a round.
   - Back, before `-merge`: `lagring.before` and `vakt.sh.before`. The
     newer server's files stay, and today's does not look at them. Take
     the line for `gehoer-plass` out of `~/tilstand.conf` too: the watch
     that keeps it fresh is gone, and the light would turn red.
   - Check, with `-merge`: the command line ends in `-merge`. An account
     played on in two browsers has the answers of both, and the points no
     lower than either had. The log has no «could not merge» for it.
   - Read the log's start line once, by hand. The log goes on from start to
     start, so it is the last two of these that count:

         grep -aE 'at the start,|nearly full:|lagring svarar' lagring.logg |
             tail -n 2

     `NEARLY FULL: at the start` right before the last «lagring svarar»
     tells how many accounts are past 4 MB. If it is not there, none are,
     unless the line there says that it can't tell. The light passes it
     over: an account past 4 MB already does not turn it red until it passes
     its next whole MB, some three weeks at heim's pace. Nor does one whose
     very first upload is that large, and that one is in the start line only
     from the next restart.
   - Back, with `-merge`: the line without it. What was merged stays, and
     an account's progress from before is `0.json` in its folder in
     `before-merge/`.
3. **The friends' web page, a day or two after** (`scripts/release.sh`, of
   a test version without accounts in the apps). Never before the server.
   - Check: one signed-in browser plays a round, and says it is saved. The
     points are the same when the page is opened again.
   - Back: `scripts/release.sh undo`. The server stays.
4. **Signed Mac updates** (UPDATES.md): her yes to the key, and a place for
   the spare, come first.
   - Check: `publish-test.sh` says that it is signed, and a test app of the
     version before takes it and starts. `release.sh -n` says that the apps
     out there will take it.
   - Back: `scripts/release.sh undo`, as long as the version it goes back
     to is signed too. The one from before the keys is not: an app that has
     the keys stays as it is and takes the next signed one. So mend it
     with a new version, signed with the same key.
5. **Accounts in the apps, on one of her devices first.** A trial build:
   `GEHOER_ACCOUNTS=1` when the apps are built. Without it an app has no
   row and asks no server. The save is copied to `copies/` before anything
   comes in.
   - Check: the app and the web have the same points and answers, before
     and after a round on each.
   - Back: sign out, and the player plays on with what is there; or the
     build of before.
   - **From now on `-merge` stays on.** Switched off and on again with apps
     about, 2 of 100 random runs ended with a wrong total. If something is
     wrong with the merging, take the accounts out of the apps first.
   - Then for all: `scripts/release.sh -with-accounts`, with the same
     check. Back: a release without them. The sessions lie unused, and end
     after 180 days.

A trial does not become a release by mistake. `publish-test.sh` notes in
`accounts.txt` which apps have accounts, and `release.sh` then refuses
without `-with-accounts`. What `GEHOER_ACCOUNTS` was set to in the shell
does not count there.

**What may be counted wrong on the way.** No answer is lost, and no device
shows fewer points than it did. But an old page does not say whose its
points are. Where two such are merged, the logs decide, and they tell of
less than was won. Made-up players over 14 days, 60 to 120 of each kind, in
this order and with #359:

- One browser, or a browser, a Mac and a phone new from the start: exact.
- Two browsers that share a past: 3.3 % of the points lack. With days of
  the plain server and the page first, as was planned before, it was 7.1 %.
- Two browsers that each began the account: 5.5 %.
- An old save of 103,034 points: exact when only the Mac has it. With a copy
  on one more device 5 % lack, with copies on all three 9 %.
- No run ended above the truth. Without #359, 8 of 120 did, when two
  browsers had each begun the account.

**Never the page before the server.** The new page then names its points,
today's server writes others over them without a name, and `-merge` finds the
same points under two names: 15 of 120 runs with two such browsers ended too
high, by up to 14,878. The same may happen if today's server is put back
after step 3, so it is not, but for a new one that will not run at all.

### The server's step

The server runs in the tmux session `gehoerlagring`, and `~/vakt.sh` starts
it again when it does not answer within 8 seconds. The command that starts
it stands there, so that is where it is changed. Changed by hand in tmux
only, it would be back as before at the next restart.

One line changes, the one with `new-session`. **`gehoer.example.org` stands
here for the domain. Whoever copies a block puts the real one in its
place**, as it is in `vakt.sh` today: the program does not start without
one, gets it from nowhere else, and with a wrong one nobody can sign in.

Before:

```bash
if svarar "http://127.0.0.1:8735/gehoer-lagring/"; then
    logg "gehoerlagringa svarar"
else
    logg "gehoerlagringa svarar ikkje — reiser henne"
    gjer tmux kill-session -t =gehoerlagring
    gjer tmux new-session -d -s gehoerlagring -c "$HOME/gehoer-lagring" -e GEHOER_DOMAIN=gehoer.example.org "bash -c \"./lagring -port 8735 -dir data -analyse http://127.0.0.1:8440 2>&1 | tee -a lagring.logg\""
fi
```

With the new server, for the short check:

```bash
if svarar "http://127.0.0.1:8735/gehoer-lagring/"; then
    logg "gehoerlagringa svarar"
else
    logg "gehoerlagringa svarar ikkje — reiser henne"
    gjer tmux kill-session -t =gehoerlagring
    gjer tmux new-session -d -s gehoerlagring -c "$HOME/gehoer-lagring" -e GEHOER_DOMAIN=gehoer.example.org -e GOMEMLIMIT=1GiB "bash -c \"choom -n 500 -p \\\$\\\$ >>lagring.logg 2>&1; ./lagring -port 8735 -dir data -analyse http://127.0.0.1:8440 2>&1 | tee -a lagring.logg\""
fi
```

And the same evening, with ` -merge` after the analysis's address:

```bash
if svarar "http://127.0.0.1:8735/gehoer-lagring/"; then
    logg "gehoerlagringa svarar"
else
    logg "gehoerlagringa svarar ikkje — reiser henne"
    gjer tmux kill-session -t =gehoerlagring
    gjer tmux new-session -d -s gehoerlagring -c "$HOME/gehoer-lagring" -e GEHOER_DOMAIN=gehoer.example.org -e GOMEMLIMIT=1GiB "bash -c \"choom -n 500 -p \\\$\\\$ >>lagring.logg 2>&1; ./lagring -port 8735 -dir data -analyse http://127.0.0.1:8440 -merge 2>&1 | tee -a lagring.logg\""
fi
```

`choom` sets it on the `bash` that then starts the server, which inherits
it. It is a command by itself, so the server starts though `choom` fails or
is not there; the log then says so. The three backslashes are for the two
shells on the way: only the last is to read `$$`, its own number.
`TestStartLine` runs the blocks from this page, in a tmux of its own.

In `~/gehoer-lagring`:

1. Build the new program beside the old, as `lagring.new`.
2. `cp -p ~/vakt.sh ~/vakt.sh.before`, `cp lagring lagring.before` and
   `cp -a data data.before`.
3. Change the line in `~/vakt.sh`, and see that `bash -n ~/vakt.sh` says
   nothing, and that `grep example.org ~/vakt.sh` finds nothing.
4. `mv lagring.new lagring`, then `tmux kill-session -t =gehoerlagring` and
   `~/vakt.sh`, which starts it with the new line. Start it in no other
   way: by hand it is easily without the domain.
5. Look, with `p=/proc/$(pgrep -x lagring)`: `tr '\0' ' ' <$p/cmdline` ends
   in `8440`, `grep -z GOMEMLIMIT $p/environ` finds it,
   `cat $p/oom_score_adj` says 500, and `/gehoer-lagring/` answers.

**Back** from there:

```sh
cp lagring.before lagring.new && mv lagring.new lagring
cp ~/vakt.sh.before ~/vakt.sh
tmux kill-session -t =gehoerlagring; ~/vakt.sh
```

`-merge` is 3 to 5 again, with the third block and no new program, after
`cp -p ~/vakt.sh ~/vakt.sh.plain`. The command line then ends in `-merge`.
**Back** from it is with the new program kept:

```sh
cp ~/vakt.sh.plain ~/vakt.sh
tmux kill-session -t =gehoerlagring; ~/vakt.sh
```

From then on, `lagring.before` is only for a new program that will not
run at all. `data.before` is not to be put back: what was played since
would be lost.

**Told of a nearly full account.** This goes in `vakt.sh` too, after the
block that starts the server, at the same time as it:

```bash
# each new NEARLY FULL in the server's log is one line in vakt.logg, and
# gehoer-plass says OK no more until someone has taken it away. A dry run
# (TORR=1) tells of them and writes nothing, so they are new the next time.
# What the server says when it starts is passed over: it is said each time
full_told="$HOME/gehoer-lagring/nearly-full.told"
full_light="$HOME/tilstand/gehoer-plass"
full_lines=$(grep -aE '^[0-9/]+ [0-9:]+ NEARLY FULL: ' \
    "$HOME/gehoer-lagring/lagring.logg" 2>/dev/null |
    grep -av 'NEARLY FULL: at the start' || true)
full_now=$(printf '%s' "$full_lines" | grep -c '' || true)
full_before=$(cat "$full_told" 2>/dev/null || true)
case $full_before in '' | *[!0-9]*) full_before=0 ;; esac
# a log begun anew has fewer
if [ "$full_now" -lt "$full_before" ]; then full_before=0; fi
if [ "$full_now" -gt "$full_before" ]; then
    printf '%s\n' "$full_lines" | tail -n "+$((full_before + 1))" |
        while read -r _ _ full_text; do
            logg "gehoerlagringa: $full_text"
        done
fi
if [ "${TORR:-}" != 1 ]; then
    mkdir -p "$HOME/tilstand"
    if [ "$full_now" -gt "$full_before" ]; then
        printf '%s\n' "$full_lines" | tail -n 1 >"$full_light"
    elif [ ! -e "$full_light" ] || grep -q '^OK' "$full_light"; then
        echo OK >"$full_light"
    fi
    echo "$full_now" >"$full_told"
fi
```

And one line in `~/tilstand.conf`, beside the watch's own:

    gehoer · Plass i Gehør-lagringa · fersk ~/tilstand/gehoer-plass 15m OK · kategori=Jobbar

The light in Tilstand then turns red by itself at the first such line, and
stays red until someone has read `gehoer-plass` and taken it away. It is
also red if the watch has stopped. The line has the size, and names no
player. `TestNearlyFullIsPassedOn` runs the block from this page.

A block from before #364 counted the start lines too. Where that one has run,
take `~/gehoer-lagring/nearly-full.told` away as this one is put in. It then
tells of the real lines in the log once more, and the light turns red for
them, which is no new warning. With the old count left there, a real line
that comes just then may never be told. Where no block has run before,
there is nothing to take away.

`GOMEMLIMIT` makes Go tidy up sooner as the memory nears it. It stops
nothing: what does is the limits in the program. `choom` has the machine
end this server before the others, if it runs out all the same.

**At the worst it takes some 1.1 GB**, and heim had 10.4 GB free when it
was looked at. Measured on a Mac with 8 cores (2026-12-28), two merges
under way all the time:

- 300 callers of `konto` at once, among large, slow, packed and hung
  requests, and accounts of 36,000 answers, about all there is room for:
  1.09 GB without `GOMEMLIMIT`, and 1.07 to 1.13 with it at 1 GiB.
- The same with 5000 answers for each: 670 MB.
- `/gehoer-lagring/` answered within 24 ms, where `vakt.sh` waits 8 s, and
  `GET konto` within 131 ms.
- One free account that opens `konto` or `devices` all it can, with 5000
  codes in the folder:

        open at once                     1500       5000
        the most memory                 80 MB      80 MB
        /gehoer-lagring/                14 ms      74 ms
        the studio's reader: konto     210 ms     229 ms
        logg-ut                         63 ms      71 ms

  Before four at a time read the codes, the reader got no answer within
  its 5 seconds, and the memory went to 592 MB.
- Documents of tiny pieces took up to 1.46 GB, eight at a time. With the
  limit on entries, 419 MB.
- At rest: 12 MB.

It is measured again with `GEHOER_MEASURE=5000`, `GEHOER_MEASURE_OPEN=1500`
or `GEHOER_MEASURE_TINY=1` and `go test ./cmd/server -run TestMeasure -v`,
never against a server that anyone uses. The memory of the connections
themselves is the machine's, and not in these numbers.

### Later: a service of its own

A user service can have a limit that holds, and does not need `vakt.sh`
to come up again. It needs lingering for the user (`loginctl enable-linger`,
which may take an administrator), or it ends when the last session does.
`~/.config/systemd/user/gehoer-lagring.service`, where `WorkingDirectory`
is the folder that holds `lagring` and `data`:

```ini
[Service]
WorkingDirectory=%h/gehoer-lagring
ExecStart=%h/gehoer-lagring/lagring -port 8735 -dir data \
  -analyse http://127.0.0.1:8440 -merge
Environment=GOMEMLIMIT=1GiB
# and GEHOER_DOMAIN, in a file that only the user can read
EnvironmentFile=%h/gehoer-lagring/domain
MemoryMax=2G
OOMScoreAdjust=500
Restart=always
RestartSec=2

[Install]
WantedBy=default.target
```

The limit is then the service's alone, and not that of the scope which the
server shares with others today. In `vakt.sh` the kill and the start become
`systemctl --user restart gehoer-lagring`, in the same step, or there would
be two servers for one port. Cron must set
`XDG_RUNTIME_DIR=/run/user/$(id -u)` for it.
