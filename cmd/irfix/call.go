package main

import (
	"fmt"
	"regexp"
	"strings"
)

// The calls: each call to a mended function, rewritten.

var callRe = regexp.MustCompile(`call [^@]*@("[^"]+"|[^ (]+)\(`)

func calledName(l string) string {
	if !strings.Contains(l, "call ") {
		return ""
	}
	if m := callRe.FindStringSubmatch(l); m != nil {
		return m[1]
	}
	return ""
}

// call is one call being rewritten: lines before it and after it.
type call struct {
	ind           string
	n             *int
	before, after []string
	args          []string
}

func (c *call) fresh() string {
	*c.n++
	return fmt.Sprintf("%%irfix%d", *c.n)
}

func (c *call) pre(f string, a ...any) {
	c.before = append(c.before, c.ind+fmt.Sprintf(f, a...))
}

func (c *call) post(f string, a ...any) {
	c.after = append(c.after, c.ind+fmt.Sprintf(f, a...))
}

func (c *call) arg(f string, a ...any) {
	c.args = append(c.args, fmt.Sprintf(f, a...))
}

// mendCall rewrites one call to s, as lines.
func (s *sig) mendCall(l string, n *int) ([]string, error) {
	at := strings.Index(l, "@"+s.name+"(")
	open := at + len(s.name) + 1
	end := matching(l, open)
	if end < 0 {
		return nil, fmt.Errorf("the end of the arguments was not found")
	}
	head, argStr, tail := l[:at], l[open+1:end], l[end+1:]
	c := &call{ind: head[:len(head)-len(strings.TrimLeft(head, " "))],
		n: n}
	// the result's name, if any: "%x = "
	result := ""
	cl := strings.TrimSpace(head)
	if i := strings.Index(cl, " = "); i >= 0 && cl[0] == '%' {
		result, cl = cl[:i], cl[i+3:]
	}
	// cl holds "[tail ]call [attrs ]RET"
	_, callHead := lastType(cl)
	callHead = strings.TrimSpace(callHead)
	save := c.fresh()
	c.pre("%s = call ptr @llvm.stacksave.p0()", save)
	ret := s.ret
	switch k, f := s.retKind(); k {
	case byval:
		slot := c.fresh()
		c.pre("%s = alloca %s", slot, s.ret)
		c.arg("ptr sret(%s) %s", s.ret, slot)
		if result != "" {
			c.post("%s = load %s, ptr %s", result, s.ret, slot)
		}
		ret, result = "void", ""
	case single:
		if result != "" {
			v := c.fresh()
			c.post("%s = insertvalue %s poison, %s %s, 0",
				result, s.ret, f, v)
			result = v
		}
		ret = f
	}
	args := splitTop(argStr)
	vals := make([]string, len(args))
	typs := make([]string, len(args))
	for i, a := range args {
		t, rest := firstType(a)
		typs[i], vals[i] = t, valueOf(rest)
	}
	for _, g := range s.groups {
		if g.from >= len(args) {
			break
		}
		s.mendArg(c, g, args, typs, vals)
	}
	lead := ""
	if result != "" {
		lead = result + " = "
	}
	mid := c.ind + fmt.Sprintf("%s%s %s @%s(%s)%s", lead, callHead, ret,
		s.name, strings.Join(c.args, ", "), tail)
	c.post("call void @llvm.stackrestore.p0(ptr %s)", save)
	return append(append(c.before, mid), c.after...), nil
}

// mendArg passes one C parameter as clang does.
func (s *sig) mendArg(c *call, g group, args, typs, vals []string) {
	switch g.kind {
	case byval:
		slot := c.fresh()
		t, v := typs[g.from], vals[g.from]
		c.pre("%s = alloca %s", slot, t)
		c.pre("store %s %s, ptr %s", t, v, slot)
		c.arg("ptr byval(%s) %s", g.typ, slot)
	case joined:
		// the fields put back into the struct, then as byval
		agg := "poison"
		for k := 0; k < g.count; k++ {
			v := c.fresh()
			t, val := typs[g.from+k], vals[g.from+k]
			c.pre("%s = insertvalue %s %s, %s %s, %d",
				v, g.typ, agg, t, val, k)
			agg = v
		}
		slot := c.fresh()
		c.pre("%s = alloca %s", slot, g.typ)
		c.pre("store %s %s, ptr %s", g.typ, agg, slot)
		c.arg("ptr byval(%s) %s", g.typ, slot)
	case single:
		v := c.fresh()
		t, val := typs[g.from], vals[g.from]
		c.pre("%s = extractvalue %s %s, 0", v, t, val)
		c.arg("%s %s", g.field, v)
	default:
		c.arg("%s", args[g.from])
	}
}
