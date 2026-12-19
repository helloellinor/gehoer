package main

import (
	"fmt"
	"os"
	"strings"
)

// Clang's side: how it declares each C function.

// cParam is one of a C function's parameters as clang passes it.
type cParam struct {
	byval  bool
	leaves int // a struct's fields, all the way down
}

// cSig is how clang declares a C function.
type cSig struct {
	sret   bool
	params []cParam
}

var cTypes = map[string]string{}

// readTruth reads clang's declarations of the C functions.
func readTruth(path string) map[string]cSig {
	data, err := os.ReadFile(path)
	if err != nil {
		fail("%v", err)
	}
	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		if m := typeDef.FindStringSubmatch(l); m != nil {
			cTypes[m[1]] = m[2]
		}
	}
	out := map[string]cSig{}
	for _, l := range lines {
		m := declareRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		var c cSig
		for _, p := range splitTop(m[3]) {
			c.add(p)
		}
		out[m[2]] = c
	}
	return out
}

// add takes one of clang's parameters into c.
func (c *cSig) add(p string) {
	switch {
	case strings.Contains(p, " sret("):
		c.sret = true
	case strings.Contains(p, " byval("):
		i := strings.Index(p, "byval(") + len("byval")
		t := p[i+1 : matching(p, i)]
		cp := cParam{byval: true, leaves: leaves(t)}
		c.params = append(c.params, cp)
	default:
		c.params = append(c.params, cParam{})
	}
}

// leaves counts the plain fields of a C type, all the way down.
func leaves(t string) int {
	t = strings.TrimSpace(t)
	if b, ok := cTypes[t]; ok {
		t = b
	}
	switch {
	case strings.HasPrefix(t, "{") || strings.HasPrefix(t, "<{"):
		inner := t[strings.Index(t, "{")+1 : strings.LastIndex(t, "}")]
		n := 0
		for _, f := range splitTop(inner) {
			n += leaves(f)
		}
		return n
	case strings.HasPrefix(t, "["):
		var k int
		if _, err := fmt.Sscanf(t, "[%d x", &k); err != nil {
			fail("an array type without its length: %s", t)
		}
		e := t[strings.Index(t, " x ")+3 : len(t)-1]
		return k * leaves(e)
	}
	return 1
}
