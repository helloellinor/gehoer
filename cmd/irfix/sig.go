package main

import (
	"fmt"
	"regexp"
	"strings"
)

// TinyGo's side: a C function as TinyGo declared it, laid against
// clang's, and declared again as clang would.

// kind is how a value crosses into C.
type kind int

const (
	plain  kind = iota // as it is
	byval              // a pointer to a copy of a whole struct value
	joined             // TinyGo's split fields, joined into a struct
	single             // a struct of one field: that field
)

// group is one C parameter, and the TinyGo parameters it comes from.
type group struct {
	kind  kind
	from  int    // TinyGo's first parameter
	count int    // how many
	typ   string // the struct, for byval and joined
	field string // the field's type, for single
}

// sig is a C function's signature as TinyGo declared it.
type sig struct {
	name   string
	pre    string // what stands before the return type in the declare
	ret    string
	params []string // their types
	post   string   // what follows the parameter list
	sret   bool
	groups []group
}

// isAgg reports whether t is a struct or array.
func isAgg(t string) bool {
	body := t
	if b, ok := types[t]; ok {
		body = b
	}
	return strings.HasPrefix(body, "{") || strings.HasPrefix(body, "<{") ||
		strings.HasPrefix(body, "[")
}

// oneField is the type of t's only field, if a struct of one.
func oneField(t string) (string, bool) {
	body := t
	if b, ok := types[t]; ok {
		body = b
	}
	if !strings.HasPrefix(body, "{") {
		return "", false
	}
	f := splitTop(strings.TrimSpace(body[1 : len(body)-1]))
	if len(f) == 1 && !isAgg(f[0]) {
		return f[0], true
	}
	return "", false
}

// plan lays TinyGo's parameters against clang's.
func (s *sig) plan(c cSig) error {
	s.sret = c.sret
	j := 0
	add := func(g group) { s.groups = append(s.groups, g) }
	for _, cp := range c.params {
		if j >= len(s.params) {
			return fmt.Errorf("too few parameters")
		}
		t := s.params[j]
		f, one := oneField(t)
		switch {
		case !cp.byval && one:
			add(group{kind: single, from: j, count: 1, field: f})
			j++
		case !cp.byval:
			add(group{from: j, count: 1})
			j++
		case isAgg(t):
			add(group{kind: byval, from: j, count: 1, typ: t})
			j++
		default: // split by TinyGo: join cp.leaves of them
			k := cp.leaves
			if j+k > len(s.params) {
				return fmt.Errorf("too few fields")
			}
			lit := "{ " + strings.Join(s.params[j:j+k], ", ") + " }"
			add(group{kind: joined, from: j, count: k, typ: lit})
			j += k
		}
	}
	for ; j < len(s.params); j++ { // varargs and the like
		add(group{from: j, count: 1})
	}
	return nil
}

func (s *sig) mended() bool {
	if k, _ := s.retKind(); k != plain {
		return true
	}
	for _, g := range s.groups {
		if g.kind != plain {
			return true
		}
	}
	return false
}

// retKind is how the result comes back from C.
func (s *sig) retKind() (kind, string) {
	if s.sret && isAgg(s.ret) {
		return byval, ""
	}
	if f, ok := oneField(s.ret); ok {
		return single, f
	}
	return plain, ""
}

// declare is the declaration as clang would write it.
func (s *sig) declare() string {
	ret := s.ret
	var ps []string
	switch k, f := s.retKind(); k {
	case byval:
		ret = "void"
		ps = append(ps, "ptr sret("+s.ret+")")
	case single:
		ret = f
	}
	for _, g := range s.groups {
		switch g.kind {
		case byval, joined:
			ps = append(ps, "ptr byval("+g.typ+")")
		case single:
			ps = append(ps, g.field)
		default:
			ps = append(ps, s.params[g.from])
		}
	}
	return fmt.Sprintf("declare %s%s @%s(%s)%s", s.pre, ret, s.name,
		strings.Join(ps, ", "), s.post)
}

var declareRe = regexp.MustCompile(
	`^declare (.*?)@("[^"]+"|[^ (]+)\((.*)\)(.*)$`)

func parseDeclare(l string) (*sig, bool) {
	m := declareRe.FindStringSubmatch(l)
	if m == nil {
		return nil, false
	}
	ret, pre := lastType(strings.TrimSpace(m[1]))
	s := &sig{name: m[2], pre: pre, ret: ret, post: m[4]}
	for _, p := range splitTop(m[3]) {
		t, _ := firstType(p)
		s.params = append(s.params, t)
	}
	return s, true
}
