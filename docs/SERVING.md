# Serving the web page faster

`scripts/package-web.sh` lays two things beside the game's files for the
web server. The page works the same without them.

- `index.wasm.gz` and so on: packed copies of the program, the data, the
  scripts and the fonts. With `brotli` on the Mac that builds, `.br` too,
  which are smaller. The HTML pages have none, since `publish-test.sh`
  still changes one of them.
- `v/<build>`: a small file named after the build. It tells the server
  that `?v=<build>` is the build that lies here now.

## What the server must do

1. Send the packed copy to a browser that takes one (`Accept-Encoding`),
   with `Content-Encoding`, `Vary: Accept-Encoding` and the
   `Content-Type` of the file itself. `.wasm` must be `application/wasm`.
2. Send `Cache-Control: public, max-age=604800, immutable` when the
   address has `?v=<build>` and `v/<build>` is there.
3. Send `Cache-Control: no-cache` with everything else. The browser then
   asks each time, and gets a short «unchanged» for what it has.
4. Go on sending `Cross-Origin-Opener-Policy: same-origin` and
   `Cross-Origin-Embedder-Policy: require-corp` with every file.
   Without them the game does not start.

Rule 3 also cures an old fault: with no `Cache-Control`, a browser may
show last week's page for hours after a release.

Rule 2 looks for the file because `rsync` lays a release out over some
seconds, when an address can have another build's file behind it.
`release.sh` and `publish-test.sh` take `v/` away first and lay the new
one last, so in between rule 3 holds for everything. A browser that kept
the wrong file would meet it when the release is undone. The offline
worker keeps the game itself.

## nginx

Not tried on heim: run `nginx -t` before it is loaded. `WWW` is the folder
that holds `gehoer/`. In `http { }`:

    # the game's folder in an address: gehoer/spel, gehoer/prøv/spel …
    map $uri $gehoer_dir {
        default                                    "none";
        "~^/ellinorlinnea/(?<gdir>gehoer/(.*/)?spel)/"  $gdir;
    }
    # the build an address names; anything else is no build
    map $arg_v $gehoer_build {
        default              "none";
        "~^[0-9a-f]{12}$"    $arg_v;
    }

In the `location` that serves the game now:

    set $gehoer_cache "no-cache";
    if (-f "WWW/$gehoer_dir/v/$gehoer_build") {
        set $gehoer_cache "public, max-age=604800, immutable";
    }
    add_header Cache-Control $gehoer_cache;

    gzip_static on;       # the .gz files
    gzip on;              # the HTML pages; heim does this already
    gzip_vary on;
    gzip_proxied any;
    # brotli_static on;   # the .br files, if nginx has that module

The trap: `add_header` in a `location` drops every `add_header` from
outside it. The two `Cross-Origin` lines must stand in the same
`location` as this one, also if they stood in `server { }` before.

## Looking that it is right

With `S` set to the address of `spel/`, and `V` to the build:

    V=$(curl -s "$S" | sed -n 's/.*gehoer-versjon" content="\([^"]*\).*/\1/p')
    h() { curl -s -o /dev/null -D - -H 'Accept-Encoding: gzip' "$@" |
        grep -iE '^(HTTP|content-(type|enc)|cache|cross|vary)'; }
    h "${S}finger/index.wasm?v=$V"             # gzip, a week, wasm
    h "${S}finger/index.wasm?v=000000000000"   # no-cache
    h "$S"                                     # no-cache

All three must have both `Cross-Origin` lines.

## Undoing it

Take the lines out and load nginx again. The page needs none of them, and
what a browser has kept is right for its address. The packed copies then
lie unused.
