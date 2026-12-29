package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"gehoer/internal/game"
)

// reasons are the hooks of game.Platform a build leaves unset on
// purpose, each with the reason why.
type reasons map[string]string

// and gives r with the reasons of more added.
func (r reasons) and(more reasons) reasons {
	all := maps.Clone(r)
	maps.Copy(all, more)
	return all
}

var (
	// everywhere: what no build of the game itself sets
	everywhere = reasons{
		"PointScale": "for the layout tool",
		"AfterDraw":  "for the tools",
	}
	// mouse: where there are no fingers and no phone
	mouse = everywhere.and(reasons{
		"OnLeave":      "the game goes on behind other windows",
		"Taps":         "raylib has the pointer",
		"Finger":       "raylib has the pointer",
		"Haptic":       "nothing in it can buzz",
		"ScreenCorner": "a window on a desk has no round corner",
		"Cutout":       "a window on a desk has no camera hole",
	})
	desktop = mouse.and(reasons{
		"Intro":         "opens in half a second",
		"DrawScale":     "raylib knows it",
		"WindowSize":    "raylib knows it",
		"StartLanguage": "nobody else has the save",

		"Back":        "Escape goes back",
		"WantBack":    "Escape goes back",
		"Remind":      "the reminder is Android's",
		"ReviewAsked": "the reminder is Android's",
		"Build":       "it has a version",
		"RestoreWish": "cmd/try reaches the copies itself",
	})
	apps = reasons{"TakeSaved": "nobody else has the save"}
	page = reasons{
		"Account":        "the page itself does it (web/account.js)",
		"SignIn":         "the page itself does it (web/account.js)",
		"SignOut":        "the page itself does it (web/account.js)",
		"Device":         "the page itself does it (web/account.js)",
		"OnLeave":        "the page itself does it (web/account.js)",
		"Intro":          "the page has a loading picture of its own",
		"WindowSize":     "raylib knows it",
		"Basso":          "a sound of the Mac's own",
		"Remind":         "the reminder is Android's",
		"ReviewAsked":    "the reminder is Android's",
		"NewerVersion":   "a page is new each time it is opened",
		"FetchNewer":     "a page is new each time it is opened",
		"NewerBusy":      "a page is new each time it is opened",
		"Languages":      "StartLanguage tells",
		"FormerLanguage": "StartLanguage tells",
		"KeepResult":     "the phone and the Mac are measured",
	}
)

// targets are the builds of the game: the system and the tags that
// choose the files of each, and what it leaves unset.
var targets = []struct {
	name, goos string
	tags       []string
	unset      reasons
}{
	{"Mac", "darwin", nil, desktop.and(apps)},
	{"other desktop", "linux", nil, desktop.and(apps).and(reasons{
		"NewerVersion": "nothing is published for it",
		"FetchNewer":   "nothing is published for it",
		"NewerBusy":    "nothing is published for it",
		"DownAt":       "the frame is near enough",
		"KeepResult":   "the phone and the Mac are measured",
		"Account":      "nowhere to keep the secrets",
		"Device":       "nowhere to keep the secrets",
		"SignIn":       "nowhere to keep the secrets",
		"SignOut":      "nowhere to keep the secrets",
	})},
	{"Android", "android", nil, everywhere.and(apps).and(reasons{
		"Build":         "it has a version",
		"Finger":        "raylib's pointer does not lag there",
		"StartLanguage": "nobody else has the save",
		"Basso":         "a sound of the Mac's own",
		"NewerBusy":     "the phone's browser fetches and shows it",
		"DownAt":        "Taps has the fingers' moments",
	})},
	{"browser with a mouse", "wasip1", []string{"tinyweb"},
		page.and(mouse)},
	{"browser with fingers", "wasip1", []string{"tinyweb", "touch"},
		page.and(everywhere)},
}

// Every build sets every hook of game.Platform, or says above why not. A
// hook forgotten on one platform is no error to the compiler: it is nil,
// which means the game's own way, and only who plays there notices.
//
// The builds for the other platforms cannot run here, so their source is
// read instead: from prepare, and on into each function that is handed
// its Platform.
func TestHooks(t *testing.T) {
	var hooks []string
	platform := reflect.TypeFor[game.Platform]()
	for _, f := range reflect.VisibleFields(platform) {
		if !f.Anonymous {
			hooks = append(hooks, f.Name)
		}
	}
	for _, b := range targets {
		t.Run(b.name, func(t *testing.T) {
			set := hooksSet(t, b.goos, b.tags)
			t.Log("sets", slices.Sorted(maps.Keys(set)))
			compare(t, hooks, set, b.unset)
		})
	}
}

// compare fails for each hook that is neither set nor has a reason, and
// for each reason that is no longer true.
func compare(t *testing.T, hooks []string, set map[string]bool,
	unset reasons) {
	for _, h := range hooks {
		why, left := unset[h]
		if !set[h] && !left {
			t.Errorf("%s is not set: set it in prepare, or say"+
				" why not in targets", h)
		}
		if set[h] && left {
			t.Errorf("%s is set, though targets says why not: %s",
				h, why)
		}
	}
	for h := range unset {
		if !slices.Contains(hooks, h) {
			t.Errorf("%s is no hook", h)
		}
	}
}

// hooksSet reads the files of the build for goos with tags, and gives
// the hooks they set.
func hooksSet(t *testing.T, goos string, tags []string) map[string]bool {
	ctx := build.Default
	ctx.GOOS, ctx.BuildTags, ctx.CgoEnabled = goos, tags, true
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	r := reader{t, map[string]*ast.FuncDecl{}, map[string]bool{}}
	for _, name := range files {
		in, err := ctx.MatchFile(".", name)
		if err != nil {
			t.Fatal(err)
		}
		if !in {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
				r.funcs[fn.Name.Name] = fn
			}
		}
	}
	r.read("prepare")
	return r.set
}

// reader follows one Platform through the functions of a build.
type reader struct {
	t     *testing.T
	funcs map[string]*ast.FuncDecl
	set   map[string]bool
}

// read notes every hook the function called name sets on its Platform,
// the one it takes or returns.
func (r reader) read(name string) {
	fn := r.funcs[name]
	if fn == nil {
		r.t.Fatalf("this build has no function %s", name)
	}
	p := platformOf(fn)
	if p == "" {
		return // it gives its Platform no name, so it sets nothing
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			r.assigned(n, p)
		case *ast.CallExpr:
			r.handedOn(n, p)
		}
		return true
	})
}

// assigned notes the hooks of p that n sets: p.Back = …
func (r reader) assigned(n *ast.AssignStmt, p string) {
	for i, to := range n.Lhs {
		if named(to, p) {
			r.t.Fatalf("%s is set whole; this test reads one hook"+
				" at a time", p)
		}
		s, ok := to.(*ast.SelectorExpr)
		if !ok || !named(s.X, p) {
			continue
		}
		if i < len(n.Rhs) && named(n.Rhs[i], "nil") {
			continue
		}
		r.set[s.Sel.Name] = true
	}
}

// handedOn reads the function n calls, when it is given p to fill in:
// fingers(&p), or fingers(p) where p is a pointer already.
func (r reader) handedOn(n *ast.CallExpr, p string) {
	for _, a := range n.Args {
		u, ok := a.(*ast.UnaryExpr)
		if !named(a, p) && (!ok || u.Op != token.AND ||
			!named(u.X, p)) {
			continue
		}
		if to, ok := n.Fun.(*ast.Ident); ok {
			r.read(to.Name)
		}
	}
}

// named tells whether e is just the name given.
func named(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// platformOf is the name of fn's Platform among what it takes and
// returns, "" if it has none.
func platformOf(fn *ast.FuncDecl) string {
	fields := slices.Clone(fn.Type.Params.List)
	if fn.Type.Results != nil {
		fields = append(fields, fn.Type.Results.List...)
	}
	for _, f := range fields {
		typ := f.Type
		if star, ok := typ.(*ast.StarExpr); ok {
			typ = star.X
		}
		s, ok := typ.(*ast.SelectorExpr)
		if ok && s.Sel.Name == "Platform" && len(f.Names) == 1 {
			return f.Names[0].Name
		}
	}
	return ""
}
