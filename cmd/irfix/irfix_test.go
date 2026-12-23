package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// go test ./cmd/irfix -update writes each case's want.ll anew from what
// irfix makes now; read the change before it is committed.
var update = flag.Bool("update", false, "write testdata/*/want.ll anew")

// The golden cases, one folder each in testdata: in.ll as TinyGo writes
// it, truth.ll as clang declares the same C functions, want.ll what
// irfix makes of them. With them, how many C functions are mended and
// how many calls.
var golden = []struct {
	name         string
	funcs, calls int
}{
	{"byval", 2, 2},     // a whole struct: a pointer to a copy
	{"joined", 2, 2},    // split fields joined again, then byval
	{"sret", 2, 3},      // a struct given back through a pointer
	{"single", 2, 2},    // a struct of one field: the field alone
	{"nested", 1, 1},    // fields counted through types and arrays
	{"untouched", 0, 0}, // nothing to mend: out as it went in
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGolden(t *testing.T) {
	for _, g := range golden {
		t.Run(g.name, func(t *testing.T) {
			testGolden(t, g.name, g.funcs, g.calls)
		})
	}
}

func testGolden(t *testing.T, name string, funcs, calls int) {
	dir := filepath.Join("testdata", name)
	in := read(t, filepath.Join(dir, "in.ll"))
	truth := read(t, filepath.Join(dir, "truth.ll"))
	got, gotFuncs, gotCalls, err := fixModule(in, truth)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(dir, "want.ll")
	if *update {
		err := os.WriteFile(wantPath, []byte(got), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	if gotFuncs != funcs || gotCalls != calls {
		t.Errorf("mended %d functions and %d calls, want %d and %d",
			gotFuncs, gotCalls, funcs, calls)
	}
	diffLines(t, got, read(t, wantPath))
}

// diffLines reports the first line where got and want part.
func diffLines(t *testing.T, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}
		if i < len(w) {
			wl = w[i]
		}
		if gl != wl {
			t.Fatalf("line %d:\n got: %q\nwant: %q", i+1, gl, wl)
		}
	}
}

// The untouched case is the module itself, byte for byte.
func TestUntouchedIsSame(t *testing.T) {
	dir := filepath.Join("testdata", "untouched")
	in := read(t, filepath.Join(dir, "in.ll"))
	truth := read(t, filepath.Join(dir, "truth.ll"))
	got, _, _, err := fixModule(in, truth)
	if err != nil {
		t.Fatal(err)
	}
	diffLines(t, got, in)
}

// A declaration that cannot be laid against clang's is an error, not a
// module mended wrong.
func TestMismatch(t *testing.T) {
	for _, c := range []struct{ name, in, truth, want string }{{
		"fewer parameters than clang's",
		"declare void @ClearBackground()",
		"declare void @ClearBackground(ptr byval({ i8, i8, i8, i8 }))",
		"too few parameters",
	}, {
		"fewer split fields than the struct has",
		"declare void @DrawCircleV(float)",
		"declare void @DrawCircleV(ptr byval({ float, float }))",
		"too few fields",
	}} {
		_, _, _, err := fixModule(c.in, c.truth)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q",
				c.name, err, c.want)
		}
	}
}
