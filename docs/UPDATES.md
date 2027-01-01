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

Without a stick, when an encrypted copy of the Mac is kept elsewhere:

    scripts/make-update-key.sh -copied-elsewhere

The spare then lies beside the one in use, as `gehoer-spare-update.key`, and
the whole folder goes into the copy. Three things must be true first:

- it is encrypted before it leaves the Mac,
- what opens it is not on the server that the key is to protect against,
- and it is also somewhere else than on this Mac.

**What the spare covers then** is a Mac that is lost or damaged: both keys
come back from the copy. It does not cover theft. Whoever takes the Mac with
its keys, or the copy with what opens it, has both. Then no key is good any
more, and everyone must fetch the app by hand from the page («If a key is
lost»).

**Try the copy before the public halves are committed.**

1. `mktemp -d` makes a new folder that only you can read, outside any git
   repository, and prints its name.
2. Take the keys' folder out of a finished copy, into that one.
3. `sh scripts/try-update-keys.sh THAT_FOLDER`, which finds the keys in it.
   They must be the same as this Mac's, and each signs a made-up update that
   the apps must take. It says «All 2 work», or what is wrong.
4. Take the folder away.

Never print a key, and never give one on a command line.

**If `make-update-key.sh` was stopped on its way,** the next one says so and
makes nothing. It takes away only what it made itself, so it is for you to
move away what was left. It tells which files, and when not to.

The key has no passphrase: a script could not use it unasked if it had.
Whoever can read the file, or the spare, can sign. It is kept from other
users of the Mac, and lies in no git repository.

## The first signed release

The apps people have check nothing, so they fetch the first version with
keys as they always have. The first one is thus no safer than those before:
what is on the site is what they get. From then on, on every Mac that has it:

- a version signed as a release, by either key, is taken,
- one that is not signed, or signed by someone else, is not offered. The app
  stays as it is, says nothing, and the reason is in its log,
- a test version is taken only on the tester's Mac, and there too it must be
  signed.

Someone who skips the first one and takes a later one is in the same place.
The web version and the Android app are not touched by this.

Step by step. Each release still waits for the owner's yes:

1. `updatekeys.txt` with the two keys is in `main`, the copy is tried, and
   CI is green. Release from the clone that releases, with `main` and
   `git fetch --tags`.
2. `scripts/publish-test.sh -n` says «Would sign the Mac app with». If it
   says that signing is not set up, this checkout has no keys: stop.
3. `scripts/publish-test.sh`. `versjon-mac.txt` in the test place now has
   four lines.
4. On the tester's Mac the app from before takes it and opens, and the
   player is still signed in with the same points. That Mac takes only
   signed versions from now on.
5. `scripts/release.sh -n` says «The Mac app is signed, and the apps out
   there will take it».
6. `scripts/release.sh`. The site's own `versjon-mac.txt` has four lines too.
7. On a Mac with the version before, the app takes it and opens.

From then on **every** version is made from a checkout with the keys.
`release.sh` refuses one without them. `publish-test.sh` can't know: from an
old branch it lays out an unsigned one, which the tester's app does not
take.

**If it must be undone:** `release.sh undo` puts the one before back for
those who have not updated. Those who have keep the one with keys. They are
offered nothing until there is a newer one that is signed, so make that.

## What release.sh stops at

An app checks with the keys of the version it runs, and not everyone has the
last one: someone may have skipped it, or have one that was undone. So
`release.sh` goes by the `updatekeys.txt` of every released version, the
`slept-1.0.…` tags, and not by the checkout's. It stops when:

- some released version has keys, and the test version has none,
- a released version with keys does not know the key it is signed with. It
  says which. Sign with one that they all know, or say with `-leave-behind`
  that those who still have them must fetch the app anew from the page,
- a key file is damaged,
- the version people have now, by the site's `versjon-mac.txt`, has no tag.

So a new key can sign once every released version knows it. Until then the
one in use before it does, or the spare.

`release.sh -n` does all of this too. Once there are keys it therefore
fetches the whole zip, some 25 MB.

## Undo, and a release that was cut off

**Undo from the clone that released** (its worktrees count as the same).
Only that one knows of a release that was cut off before heim began to copy.
From another, `undo` then takes away the version people have, which is one
too many. So look first, from any other clone:

    ssh heim 'head -1 www/gehoer/versjon-mac.txt; ls www/gehoer/spel/v'

If the number is still the old one, and `spel/v` has its file, the release
changed nothing. Then there is nothing to undo. Look again if the line is cut
before an `undo` has answered: it may have been done, and the next one goes a
version further.

If the line to heim is cut while it releases, the version may be out. Run
`release.sh` again, or give it up with `release.sh undo`. What people had
before is kept until the new one is whole.

If the release was cut off before it changed anything for people, there is
nothing to undo, and `undo` stops and says so. The next `undo` takes away the
version they have. `release.sh undo -n` tells which one is out, which one
undo would put back, and if it would stop.

When the line is cut, the commands on heim may go on alone. `release.sh` then
does nothing until they are done, and tells how to see them, and how to end
them if they hang.

**An older checkout.** Release and undo only from an updated `main`. An older
`release.sh` does not know what a cut release leaves on heim (`gehoer-forre`
with `.new`, `.old` and `.pid`). This one stops when `main` on GitHub has a
newer one, and that stops an `undo` too. Those from before 29 December 2026
do not look. Get the newer one, and run it again:

    git merge origin/main

Git refuses if `scripts/release.sh` has changes here that are not committed.
Put them aside in a file first:

    git diff HEAD -- scripts/release.sh > ../release.patch
    git restore --staged --worktree scripts/release.sh
    git merge origin/main

`git apply -3 ../release.patch` brings them back afterwards.

## The tags, and one that is missing

`release.sh` sets the tag just before it lays the files out, so a version
that may be out has one.

If the line to heim never came up, the tag is there all the same. It does no
harm when that version is released later. If it never will be, its keys count
too, as if someone had it. Look first that the site's `versjon-mac.txt` has
another number, and that the tag is not on GitHub. Then take it away here:

    git ls-remote --tags origin slept-1.0.NUMBER
    git tag -d slept-1.0.NUMBER

A release that was cut off may be out. If it isn't run again, and the next
one is a newer version, nothing pushes the older one's tag. Do that by hand:

    git push origin refs/tags/slept-1.0.NUMBER

The tags are on GitHub. A fresh clone that releases are to be made from
needs them all: `git fetch --tags`. `release.sh` pushes its new tag itself
when the release is out. If that fails, it says so, with the command to run,
and the release still counts.

If a tag is not on GitHub either, it must be set by hand, for every released
version that has keys. For the one people have now:

1. The number is the first line of `versjon-mac.txt` on the site, and the
   commit is `utgaave.txt` beside it.
2. The site's word is not enough for the commit: anyone who can write there
   can have changed it. Fetch the zip that `versjon-mac.txt` names, unpack
   it, and look at what the program was built with, without opening it. If
   there is a zip from the build itself, look at that one.

       go version -m Gehør.app/Contents/MacOS/gehoer | grep -a game.Commit

   It must be the same commit, and one that is in `main`:

       git merge-base --is-ancestor COMMIT origin/main && echo yes

3. `git tag slept-1.0.NUMBER COMMIT`, and
   `git push origin refs/tags/slept-1.0.NUMBER`. Never with force: a tag is
   not moved.

The version before it is in `gehoer-forre/` on heim, in the same way. For
those before that there is only what was written down when they went out.

**A damaged key file** is one with the line ends of another system (CR), with
any character but plain ASCII, with a line that is no key, or with a key
that is commented out. It is an error in `make-update-key.sh`,
`publish-test.sh`, `release.sh` and CI, and never the same as no keys. An app
built with one all the same offers no updates, and says why in its log.

## If a key is lost

- **The one in use:** the spare takes its place, and gets a new spare.
  1. If a damaged `update.key` is there, move it away. Then move the spare
     to `~/Library/Application Support/Gehoer signing/update.key`.
  2. Take the lost one's line out of `updatekeys.txt`. Take the whole line
     out: one that is commented out counts as damaged.
  3. `scripts/make-update-key.sh -new-spare -copied-elsewhere`, or with the
     folder of a stick in place of the last word.
  4. Try the copy again, commit `updatekeys.txt`, and publish as always. The
     apps out there know the old spare, so they take it.
- **This Mac, with both:** take them out of the encrypted copy, as above, and
  put them in the same folder, readable by you only.
- **Both, and the copy too:** the apps out there take no more updates. Each
  player must fetch the app anew from the page.
- **Someone may have both:** two new ones, in this order.
  1. Take the lines of both old halves out of `updatekeys.txt`.
  2. Move both old private files away, to a place outside any git
     repository.
  3. `scripts/make-update-key.sh`, as the first time. Try the copy again,
     and commit.
  4. `publish-test.sh`, and `release.sh -leave-behind`.

  No app out there takes what the new ones sign, so each player must fetch
  the app anew from the page. Until they do, their apps trust the old keys.
- **Someone else has the one in use, and not the spare:** the same as when it
  is lost. An app that has not updated yet still trusts the old one.

## What it does not cover

- The first download, from the page.
- The web version and the Android app. Android checks its own signature;
  that key is `~/.android/debug.keystore`, and needs a spare too.
- The Mac it is built on, if someone else runs programs there.
- Being kept from hearing of a new version.
- `utgaave.txt` and `accounts.txt`, which lie unsigned in the test place
  and tell `release.sh` which commit the test version is, and whether its
  apps have accounts. Whoever can write on the site can change them. Apps
  with keys still take no program of theirs, for the zip is signed. But they
  can
  - name another commit in `utgaave.txt`, one that the clone has and whose
    keys fit the signature. The tag is then set on that one. A later release
    may then be signed with a key that these apps do not have, and they
    refuse it. In git it looks as if people have other code than they do,
  - take away `accounts.txt`. A trial with accounts is then released to
    everyone, if `release.sh` is run while it lies in the test place,
  - put one there, and `release.sh` stops when it should not.

  So see that the commit `release.sh -n` tells of is the one that was
  published, and that what is in the test place is no trial.
- An earlier version, signed as a release, being served again. An app takes
  it if it is newer than its own. So one who has 1 can be given 2 when 3 is
  out, but never something older than what they have.
