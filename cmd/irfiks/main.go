// irfiks mends the calls TinyGo makes into C, in its LLVM IR as text,
// for the browser build that binds Go and raylib into one program
// (package-tinyweb.sh, Sak 206).
//
// TinyGo hands a struct to a C function as a whole value, or, when it
// is small, split into its fields; and takes one back as a whole value.
// Clang, which built raylib, does as the WebAssembly C ABI says: a
// struct goes by a pointer to a copy (byval), one comes back through a
// pointer the caller gives first (sret), and a struct of one field goes
// as that field. irfiks reads how clang declares each C function (the
// truth: clang's IR of a file that names them all) and rewrites
// TinyGo's declaration and each call to match: the struct, put back
// together if split, stored on the stack and its address passed; the
// stack given back after the call.
//
// Usage: irfiks <in.ll> <truth.ll> <out.ll>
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
	fmt.Fprintf(os.Stderr, "irfiks: "+f+"\n", a...)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 4 {
		fail("bruk: irfiks <inn.ll> <sanning.ll> <ut.ll>")
	}
	truth := readTruth(os.Args[2])
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail("%v", err)
	}
	lines := strings.Split(string(data), "\n")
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
			fail("%s: %v", s.name, err)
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
			fail("%s: %v\n  %s", s.name, err, l)
		}
		out = append(out, mended...)
		calls++
	}
	if calls > 0 {
		out = append(out, "declare ptr @llvm.stacksave.p0()",
			"declare void @llvm.stackrestore.p0(ptr)")
	}
	err = os.WriteFile(os.Args[3], []byte(strings.Join(out, "\n")), 0o644)
	if err != nil {
		fail("%v", err)
	}
	fmt.Fprintf(os.Stderr, "irfiks: %d C-funksjonar, %d kall\n",
		len(sigs), calls)
}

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
		fmt.Sscanf(t, "[%d x", &k)
		e := t[strings.Index(t, " x ")+3 : len(t)-1]
		return k * leaves(e)
	}
	return 1
}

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
			return fmt.Errorf("for få parametrar")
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
				return fmt.Errorf("for få felt")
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
	return fmt.Sprintf("%%irfiks%d", *c.n)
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
		return nil, fmt.Errorf("fann ikkje slutten på argumenta")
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

// valueOf is the value at the end of an argument after its type:
// attributes such as noundef go before it.
func valueOf(rest string) string {
	rest = strings.TrimSpace(rest)
	for {
		f := strings.SplitN(rest, " ", 2)
		if len(f) < 2 || !isAttr(f[0]) {
			return rest
		}
		rest = strings.TrimSpace(f[1])
	}
}

func isAttr(w string) bool {
	switch w {
	case "noundef", "nonnull", "zeroext", "signext", "inreg",
		"noalias", "nocapture", "readonly", "writeonly", "returned":
		return true
	}
	return strings.HasPrefix(w, "align") ||
		strings.HasPrefix(w, "dereferenceable") ||
		strings.HasPrefix(w, "captures(")
}

// firstType splits a type off the front of s: the rest follows it.
func firstType(s string) (string, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	switch s[0] {
	case '{', '[', '<':
		e := matching(s, 0)
		return s[:e+1], s[e+1:]
	}
	if strings.HasPrefix(s, "%\"") {
		e := strings.Index(s[2:], "\"") + 2
		return s[:e+1], s[e+1:]
	}
	i := strings.IndexAny(s, " ,")
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i:]
}

// lastType splits the type off the end of s, and what stands before.
func lastType(s string) (string, string) {
	s = strings.TrimSpace(s)
	if c := s[len(s)-1]; c == '}' || c == ']' || c == '>' {
		depth := 0
		for i := len(s) - 1; i >= 0; i-- {
			switch s[i] {
			case '}', ']', '>':
				depth++
			case '{', '[', '<':
				depth--
				if depth == 0 {
					j := i
					if j > 0 && s[j-1] == '<' {
						j--
					}
					return s[j:], s[:j]
				}
			}
		}
	}
	if strings.HasSuffix(s, "\"") {
		i := strings.LastIndex(s[:len(s)-1], "%\"")
		return s[i:], s[:i]
	}
	i := strings.LastIndex(s, " ")
	return s[i+1:], s[:i+1]
}

// matching is the index of the bracket that closes the one at open.
func matching(s string, open int) int {
	depth, quoted := 0, false
	for i := open; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		switch c {
		case '(', '{', '[', '<':
			depth++
		case ')', '}', ']', '>':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitTop splits s at the commas that stand outside any brackets.
func splitTop(s string) []string {
	var out []string
	depth, start, quoted := 0, 0, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		switch c {
		case '(', '{', '[', '<':
			depth++
		case ')', '}', ']', '>':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if t := strings.TrimSpace(s[start:]); t != "" {
		out = append(out, t)
	}
	return out
}
