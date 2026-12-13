# Gehør

Intervalltrening og notelesing. Eitt program i Go (med raylib), bygd for
Mac, Android og nettlesar.

## Det som trengst for å byggje

- Go 1.26
- TinyGo og Emscripten (nettutgåva)
- ffmpeg (stemmer pianoopptaka til nettutgåva)
- Xcode-verktøya (Mac-appen), Android SDK og NDK (Android-appen)

## Byggje

    ./package-mac.sh        Mac-appen, i build/Gehør.app
    ./package-android.sh    Android-appen, i build/Gehoer.apk
    ./package-web.sh        bakar bileta (assets/bakt), stemmer pianoet
    ./package-nettside.sh   heile nettsida, i build/tinyweb-side

`package-nettside.sh` treng det `package-web.sh` lagar, so køyr det
fyrst. raylib 5.5 vert henta frå GitHub fyrste gongen
(`cmd/hentraylib`), med to liner retta; kva og kvifor står i den fila.

Testane: `go test ./...`

## Nettutgåva

Go og raylib er eitt WebAssembly-program: TinyGo skriv spelet som LLVM-
bitkode, Emscripten byggjer raylib og bind alt saman
(`package-tinyweb.sh`, limet ligg i `web/tinyweb/`). Ljoden går på ein
eigen tråd. Fingrar får telefonoppsettet (`finger/`), mus og tastatur
får Mac-oppsettet (`mus/`); sida vel sjølv (`web/tinyweb/start.js`).

Sida rundt spelet er `web/index.html`: inngangen, namnet, kontoen,
lastebiletet, heimeskjerm og service worker. Lærarsida er
`web/laerar.html`.

**Tenaren må sende to hovud** med alle filene, elles får ikkje sida
dele minne mellom trådar, og spelet startar ikkje:

    Cross-Origin-Opener-Policy: same-origin
    Cross-Origin-Embedder-Policy: require-corp

Sida må òg liggje på HTTPS (eller localhost).

For å sjå kva ei sein ramme går til, på eininga sjølv:
`TINYWEB_MAAL=1 TINYWEB_TRAD=1 ./package-tinyweb.sh`. Sida sender då
kvar line attende til tenaren som ein spurnad til `/meld`.

## Tenaren for kontoar, framgang og klassar

`cmd/lagring` held ein kopi av framgangen til dei som spelar i
nettlesaren, under ein konto (passkey eller kode), og klassane til
lærarmodusen. Berre standardbiblioteket; data ligg som filer.

    go run ./cmd/lagring -port 8735 -dir data

Ein lærar lagar ei klasse på lærarsida og får ein klassekode. Ein elev
som skriv koden på inngangssida, er med i klassa, og læraren ser då
namnet eleven har skrive og framgangen. Kva kvar elev får til og
blandar, kjem frå Gehørsanalyse (flagget `-analyse`); utan det syner
lærarsida berre oversynet.

## På eit anna domene

Desse stadene nemner domenet spelet ligg på i dag, og må endrast:

- `cmd/lagring/main.go`: `rpID` og `origins` (passkeyane høyrer til
  domenet)
- `web/lagring.js`: `RP`
- `web/index.html`: lina som sender HTTP-adressa vidare til HTTPS
- `oppdatering_mac.go`: kvar Mac-appen spør etter ny utgåve
- `publiser-nett.sh` og `slepp.sh`: kvar filene vert lagde ut

`publiser-nett.sh` legg ei prøveutgåve ut, og `slepp.sh` gjer den
prøvde utgåva til den folk får. Dei er skrivne for éin bestemd tenar;
på ein annan er det nok å leggje `build/tinyweb-side` ut som ei mappe
og køyre `cmd/lagring` bak same domene, under `/gehoer-lagring/`.

## Det som ikkje ligg her enno

- Gehørsanalyse (reknar ut kva ein spelar får til og blandar) er eit
  eige prosjekt utanfor dette repoet.
- Kjelda til `pute/` (bileta i sukker og metall) ligg utanfor og vert
  kopiert inn med `hent-pute.sh`; kopien her er den som vert bygd.
- Den eldre nettutgåva (Go sin eigen WebAssembly, `main_web*.go`,
  `web/index.js`) ligg att i koden, men vert ikkje lagd ut lenger.

## Mappene

    game/         spelet: skjermane, øvingane, teikninga
    sound/        ljoden: pianoet, røysta, effektane
    pute/         bileta i sukker og metall
    engraver/     notesetjinga
    web/          nettsida rundt spelet
    web/tinyweb/  limet mellom spelet og nettlesaren
    cmd/          verktøy og tenaren (kvar har ei forklaring øvst)
    android/      Android-prosjektet

## Lyd

Pianoljoden er Salamander Grand Piano av Alexander Holm, CC BY 3.0
(https://creativecommons.org/licenses/by/3.0/). Opptaka ligg i
`assets/piano`, sjå `LICENSE-Salamander.txt` der.

Lisens: GPL-3.0-or-later (sjå `LICENSE`). Skrifta Leland er under SIL
OFL.
