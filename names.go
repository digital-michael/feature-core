package featurecore

import (
	"fmt"
	"strings"
)

// validPart reports whether s is one part of an id: lower case letters, digits, '-' and '_', starting with a letter or digit.
func validPart(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case (r == '-' || r == '_') && i > 0:
		default:
			return false
		}
	}
	return true
}

// ValidID reports whether id is a well-formed feature id: one or more valid parts joined by '.'.
func ValidID(id string) bool {
	for _, p := range strings.Split(id, ".") {
		if !validPart(p) {
			return false
		}
	}
	return true
}

// pattern is a parsed name: an exact id or a pattern with '*'.
type pattern struct {
	parts []string
	rest  bool // the last part is '*': everything beneath, at least one part
	exact bool // no '*' anywhere
}

// parsePattern parses a name without a namespace. A '*' alone is every feature; as the last part it is the rest; elsewhere it is one part.
func parsePattern(name string) (pattern, error) {
	if name == "*" {
		return pattern{rest: true}, nil
	}
	parts := strings.Split(name, ".")
	p := pattern{parts: parts, exact: true}
	for i, part := range parts {
		if part == "*" {
			p.exact = false
			if i == len(parts)-1 {
				p.rest = true
				p.parts = parts[:i]
			}
			continue
		}
		if !validPart(part) {
			return pattern{}, fmt.Errorf("%q is not a valid name: parts are lower case letters, digits, '-' and '_', and '*' stands for a whole part", name)
		}
	}
	return p, nil
}

// literals is how specific the pattern is: the number of parts that are not '*'.
func (p pattern) literals() int {
	n := 0
	for _, part := range p.parts {
		if part != "*" {
			n++
		}
	}
	return n
}

// matches reports whether the pattern covers the id.
func (p pattern) matches(id string) bool {
	parts := strings.Split(id, ".")
	if p.rest {
		if len(parts) <= len(p.parts) {
			return false
		}
		parts = parts[:len(p.parts)]
	} else if len(parts) != len(p.parts) {
		return false
	}
	for i, part := range p.parts {
		if part != "*" && part != parts[i] {
			return false
		}
	}
	return true
}

// splitNamespace separates "ns:name" into its parts. A name with no ':' has an empty namespace.
func splitNamespace(name string) (ns, rest string) {
	if i := strings.IndexByte(name, ':'); i >= 0 {
		return name[:i], name[i+1:]
	}
	return "", name
}

// ParseSwitch reads an on/off word: on, true, 1 and off, false, 0 in any case. ok is false for anything else, including empty.
func ParseSwitch(s string) (on, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "true", "1":
		return true, true
	case "off", "false", "0":
		return false, true
	}
	return false, false
}
