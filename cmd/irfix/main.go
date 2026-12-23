// irfix mends the calls TinyGo makes into C, in its LLVM IR as text,
// for the browser build that binds Go and raylib into one program
// (build-wasm.sh, Sak 206).
//
// TinyGo hands a struct to a C function as a whole value, or, when it
// is small, split into its fields; and takes one back as a whole value.
// Clang, which built raylib, does as the WebAssembly C ABI says: a
// struct goes by a pointer to a copy (byval), one comes back through a
// pointer the caller gives first (sret), and a struct of one field goes
// as that field. irfix reads how clang declares each C function (the
// truth: clang's IR of a file that names them all) and rewrites
// TinyGo's declaration and each call to match: the struct, put back
// together if split, stored on the stack and its address passed; the
// stack given back after the call.
//
// Usage: irfix <in.ll> <truth.ll> <out.ll>
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// types are the named types of the module, by name: their bodies.
var types = map[string]string{}

var typeDef = regexp.MustCompile(`^(%[^ ]+) = type (.*)$`)

// cName is a name as C writes it.
var cName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "irfix: "+f+"\n", a...)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 4 {
		fail("usage: irfix <in.ll> <truth.ll> <out.ll>")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail("%v", err)
	}
	truth, err := os.ReadFile(os.Args[2])
	if err != nil {
		fail("%v", err)
	}
	out, funcs, calls, err := fixModule(string(data), string(truth))
	if err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(os.Args[3], []byte(out), 0o644); err != nil {
		fail("%v", err)
	}
	fmt.Fprintf(os.Stderr, "irfix: %d C functions, %d calls\n",
		funcs, calls)
}

// fixModule rewrites the module src, TinyGo's IR as text, by truth,
// clang's IR of the same C functions: the module, how many C functions
// were mended, and how many calls.
func fixModule(src, truthSrc string) (string, int, int, error) {
	types = map[string]string{}
	truth := readTruth(truthSrc)
	lines := strings.Split(src, "\n")
	for _, l := range lines {
		if m := typeDef.FindStringSubmatch(l); m != nil {
			types[m[1]] = m[2]
		}
	}
	// the C functions whose signature differs from clang's
	sigs := map[string]*sig{}
	for i, l := range lines {
		if !strings.HasPrefix(l, "declare ") {
			continue
		}
		s, ok := parseDeclare(l)
		if !ok || !cName.MatchString(s.name) {
			continue // LLVM's intrinsics and Go's own are left
		}
		c, ok := truth[s.name]
		if !ok {
			continue
		}
		if err := s.plan(c); err != nil {
			return "", 0, 0, fmt.Errorf("%s: %v", s.name, err)
		}
		if s.mended() {
			sigs[s.name] = s
			lines[i] = s.declare()
		}
	}
	var out []string
	n, calls := 0, 0 // a counter for new names; calls mended
	for _, l := range lines {
		s, ok := sigs[calledName(l)]
		if !ok {
			out = append(out, l)
			continue
		}
		mended, err := s.mendCall(l, &n)
		if err != nil {
			err = fmt.Errorf("%s: %v\n  %s", s.name, err, l)
			return "", 0, 0, err
		}
		out = append(out, mended...)
		calls++
	}
	if calls > 0 {
		out = append(out, "declare ptr @llvm.stacksave.p0()",
			"declare void @llvm.stackrestore.p0(ptr)")
	}
	return strings.Join(out, "\n"), len(sigs), calls, nil
}
