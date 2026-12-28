# Accounts in the apps

How the Mac and Android apps are to share progress with the web. The
server can sign them in; the apps can not yet, so nothing shows in the
settings.

## What is there

    internal/drill/accountsync.go      whose the files are, and taking in
    internal/drill/accountdocument.go  what is sent, and what comes back
    internal/drill/accountexchange.go  the questions to the server
    internal/drill/accountlines.go     only the lines the other lacks
    internal/game/accountsync.go       when: at the start, after a round,
                                       on leaving the window and on return
    cmd/gehoer/account.go              asks the server (not in a browser)
    cmd/server/addedlines.go           takes the new lines
    cmd/server/mergeuploads.go         merges, when started with `-merge`

The game knows only `drill.Account`: a name for the account, a name for
the device, and `Exchange`. It never sees how the player signed in, nor
the key. Whichever way is chosen, it fills in that one interface.

- **Nothing waits.** The net is asked on a thread of its own. What comes
  back is put in place only at home and in the list of lessons, and only
  if nothing was played since it was sent.
- **Without net** nothing is said; a line in the log, and the next round
  asks again.
- **The row in the settings** is there only where there is an account. It
  has the time they were last in step, or the date, on green.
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

Tried on 2026-12-28 with small programs and a keychain made for it.

An app signed as ours is today (ad hoc) owns its keychain item only until
it is updated: the next build may not read it. Going through
`/usr/bin/security` works across updates, but then every program that runs
as the player can ask the same tool for the token, unseen.

**Better, and it works with what we have:** sign the app with a
certificate of our own, made once on the Mac that builds. No Apple account
is needed. The app then keeps the token itself, through the Security
framework. In the trial:

    our app, and our updated app           read it
    a program signed by another            refused
    one signed ad hoc with our app's name  refused
    one of ours by another name            refused
    /usr/bin/security                      must ask the player first

No command is run, so there is no command line for others to list. (With
the `security` tool the token can go in on standard input. It did not show
in the list of processes then either.)

Sign with the hardened runtime as well (`codesign -o runtime`). Without
it, any program could start ours with code of its own put in and read the
token that way. With it, the trial's was kept out. The game itself runs
with it, and needs no entitlements: see «The change of signature».

What is left:

- Whoever can use the certificate's private key can sign a program that
  reads the token. It lies in the login keychain of the Mac that builds,
  and must ask before each use.
- A program running as the player can still ask for the token with a
  dialog, and the player may say yes.
- An app from before the certificate has no token to bring along, so
  nothing is lost in the change.
- With the certificate gone, a new one makes every Mac sign in once more.

## The change of signature, for those who have the app

Tried on 2026-12-28 on macOS 27.3: the whole app, under a name and with a
save of its own, a certificate in a keychain made for it, and a site on
the same Mac. The app updated itself as it does today (`replaceApp`),
from ad hoc to the certificate, and then to the next with the
certificate.

- **macOS asked nothing**, in either step. The app fetches the zip
  itself, so it has no quarantine mark. The system's log has only silent
  look-ups, and none about changing other apps.
- **Progress and settings stay.** They lie in `~/Library/Application
  Support/gehoer`, which does not depend on the signature. Points, stars
  and settings were the same after both steps.
- **With the hardened runtime** the sound device opened, files were read
  and saved, the update was looked for, fetched and put in place, and
  the game drew, in a hidden window with OpenGL on the Mac's graphics
  processor. No entitlement was needed.
- **Fetched in a browser** the app is refused at first, as today, and the
  player must allow it in System Settings. Gatekeeper refuses an ad hoc
  signature and a certificate of our own alike. Only Apple's own
  (Developer ID, notarised) changes that.
- **The way back** to an ad hoc build is an update like any other, but
  that build may not read the token: the player signs in again.
- `package-mac.sh` signs with `--sign -`. It needs the certificate's name
  there and `-o runtime`, and must stop when the certificate is missing.
  An ad hoc build let out by mistake signs everyone out.
- **After the certificate, a step of its own** (Foreman's, who has the
  updater): `replaceApp` puts in place whatever the site gives. It is to
  refuse an app not signed by us, before the old one is moved:

      codesign --verify --deep --strict -R='identifier "local.gehoer"
        and certificate leaf = H"<our certificate>"' <the new app>

  Not before the first version with the certificate is out: an app from
  before it can't ask for it, and one that asks takes no ad hoc build
  again. A new certificate must be let in by a version signed with the
  old one, or no one can update.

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
- **In good time:** as an account's progress grows past 6 MB, and again
  past 7, the server's log has a line that begins with `NEARLY FULL`,
  with the size. It does not say whose it is.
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
  limits. The studio's reader asks from there, without the header. The two
  routes it uses, `konto` and `logg-ut`, have no limit.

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
