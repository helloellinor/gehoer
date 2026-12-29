# The Mac app's updates, and how they are signed

The Mac app asks the site for its newest version (`versjon-mac.txt`),
fetches the zip, puts the new app in its own place and gives it the
player's sign-in. Without a signature, whoever can write on the site can
put a program of their own there. With one the app takes only what was
signed on the Mac it is built on.

**Not set up yet.** There are no keys in `internal/files/updatekeys.txt`,
and while there are none the app checks nothing and does as before.
`publish-test.sh` and `release.sh` say so each time.

## What is signed

`versjon-mac.txt` gets two lines more. Apps from before read the first two.

    2098765                      the number
    Gehoer-mac-1.0.2098765.zip   the zip
    9f86d081884c7d65…            the zip's SHA-256
    kX2vB0…                      the signature (Ed25519)

The signature is of the number, the zip's name, its sum, the app's bundle
id and the channel, `test` or `release` (`internal/files/update.go`).

- `publish-test.sh` signs it as a test version. Only an app that follows
  the test place takes that: one on a Mac with a file named `prøv` in the
  game's own folder. It takes releases too.
- `release.sh` sees that what lies in the test place is what was signed
  there, and then signs the same zip as a release. All apps take that. So
  the key must be on the Mac that releases, too.

A test version laid out for everyone, by someone who can write on the site,
is thus taken by none of the friends' apps.

## What the app does (`cmd/gehoer/newversion_mac.go`)

1. A version that is not signed with one of its keys is not offered.
2. The zip's sum is checked before it is unpacked.
3. The app in it must be `local.gehoer`, of the number that was signed.
4. Only then is it put in place, given the sign-in and opened.

If anything is wrong the old app stays, and the browser is not sent after
the zip, as it is without keys. The log says why. Cut off on the way, it can
be tried again. When the app may not replace itself, the zip that was
checked is shown in Finder.

## Setting it up, once

On the Mac the app is built on, with a USB stick or the like:

    scripts/make-update-key.sh /Volumes/STICK

It makes two keys and shows neither: one in use, in
`~/Library/Application Support/Gehoer signing/`, and a spare on the stick,
which is then put away. It writes their public halves into
`updatekeys.txt`. Commit that, and publish as always: `publish-test.sh` and
`release.sh` sign from then on.

The first version with keys is itself fetched by apps that check nothing.

The key has no passphrase: a script could not use it unasked if it had.
Whoever can read the file, or the spare's stick, can sign. It is kept from
other users of the Mac, and lies in no git repository. It is in the Mac's
own backups, if there are any.

## What release.sh stops at

An app checks with the keys of the version it runs. So `release.sh` goes by
the `updatekeys.txt` of the last released commit, the newest `slept-…` tag,
and not by the checkout's. It stops when:

- the apps out there have keys, and the test version has none,
- the key it is signed with is not one that those apps have, as when both
  are replaced at once,
- a key file is damaged,
- the clone has no `slept-…` tag. They are only in the clone that releases
  are made from.

`release.sh -n` does all of this too. Once there are keys it therefore
fetches the whole zip, some 25 MB.

**A damaged key file** is one with the line ends of another system (CR), with
any character but plain ASCII, with a line that is no key, or with a key
that is commented out. It is an error in `make-update-key.sh`,
`publish-test.sh`, `release.sh` and CI, and never the same as no keys. An app
built with one all the same offers no updates, and says why in its log.

## If a key is lost

- **The one in use:** publish with the spare,
  `GEHOER_UPDATE_KEY=<its file> scripts/publish-test.sh`. Let that version
  carry a new spare's public half in `updatekeys.txt`.
- **Both:** the apps out there take no more updates. Each player must fetch
  the app anew from the page.
- **Someone else has it:** take its public half out of `updatekeys.txt`,
  and publish with the spare. An app that has not updated yet still trusts
  the old one.

## What it does not cover

- The first download, from the page.
- The web version and the Android app. Android checks its own signature;
  that key is `~/.android/debug.keystore`, and needs a spare too.
- The Mac it is built on, if someone else runs programs there.
- Being kept from hearing of a new version.
- An earlier version, signed as a release, being served again. An app takes
  it if it is newer than its own. So one who has 1 can be given 2 when 3 is
  out, but never something older than what they have.
