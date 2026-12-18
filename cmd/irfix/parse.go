package main

import (
	"strings"
)

// Reading LLVM IR as text: types, values and their attributes.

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
