# Accounts in the apps

How the Mac and Android apps are to share progress with the web. The way
to sign in is not decided, so all of it is switched off: no build sets
`Platform.Account`, and nothing shows in the settings.

## What is there

    internal/drill/accountsync.go      whose the files are, and taking in
    internal/drill/accountdocument.go  what is sent, and what comes back
    internal/game/accountsync.go       when: at the start, after a round,
                                       on leaving the window and on return
    cmd/gehoer/account.go              asks the server (not in a browser)
    cmd/server/mergeuploads.go         merges, when started with `-merge`

The game knows only `drill.Account`: a name for the account, a name for
the device, and `Exchange`. It never sees how the player signed in, nor
the key. Whichever way is chosen, it fills in that one interface.

- **Nothing waits.** The net is asked on a thread of its own. What comes
  back is put in place only at home and in the list of lessons, and only
  if nothing was played since it was sent.
- **Without net** nothing is said; a line in the log, and the next round
  asks again.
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
  and saved, and the update was looked for, fetched and put in place. No
  entitlement was needed. The window is not tried yet: the Mac's screen
  was asleep, and raylib opens none then.
- **Fetched in a browser** the app is refused at first, as today, and the
  player must allow it in System Settings. Gatekeeper refuses an ad hoc
  signature and a certificate of our own alike. Only Apple's own
  (Developer ID, notarised) changes that.
- **The way back** to an ad hoc build is an update like any other, but
  that build may not read the token: the player signs in again.
- `package-mac.sh` signs with `--sign -`. It needs the certificate's name
  there and `-o runtime`, and must stop when the certificate is missing.
  An ad hoc build let out by mistake signs everyone out.
- **Not made, worth having:** the updater puts in place whatever the site
  gives. With a certificate it could first ask `codesign --verify` for
  ours, and refuse another's.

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

**Too large:** the server takes 8 MB. That is about 40,000 answers. A
larger save is refused each time (400), and only the log says so. The
browsers may send their logs packed (`-pack`). The apps should do the
same before they are let out. It also spares the net: all of it is sent
after each round.

## What a token may do

Gehør's progress, and nothing else. An app's session is kept in a folder
of its own, `appsessions/`, and not in `okter/`. The routes there are today
look only in `okter/`, so an app's token opens none of them: not the
passkeys, the code, the classes or the studio's reader. Only `framgang`,
and ending itself, look in both.

## A lost phone

Planned, not made. It comes with the first version of the sign-in, if the
way chosen is the server's own. (Nøklar already lists devices and signs
each one out.)

    GET  /gehoer-lagring/devices             the devices of the account
    POST /gehoer-lagring/devices/end         {id}: that one is signed out
    POST /gehoer-lagring/devices/end-others  all but the one that asks

- **What is kept.** A session's file holds the account's name and nothing
  more, and `signedIn` demands that. So what the list needs lies beside,
  in `devices/<hash>.json`: the account, the app, the device's name, when
  it signed in, and the day it was last used. Sessions from before have
  none; they are listed as «a browser», and can be ended all the same.
- **The id** in the list is made from the session's hash. It can end a
  session and never open one.
- **Who may.** Only a browser that has just used the passkey or the code
  again. An app's token may not: else whoever has the lost phone could
  sign out everyone else.
- **What the lost phone does then.** It gets 401 at its next exchange and
  asks no more. What is saved on it stays on it: this ends its way to the
  account, and does not wipe the phone.
- **The rest of a lost phone.** If the account's code was kept on it, it
  must be replaced (`byt-kode`). A passkey is taken away where the phone
  keeps its passkeys.
- **The way back.** A server from before does not know `appsessions/`. The
  apps are then signed out, and keep their progress.

To be tried: one account can't see or end another's devices; an ended one
gets 401 at once; `end-others` leaves the one that asked; an app's token
is refused on every route but its two; an id made up or from another list
does nothing.
