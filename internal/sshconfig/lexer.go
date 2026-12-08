package sshconfig

import (
	"strconv"
	"strings"
)

// parseDirective splits a config line into a directive key and its unparsed
// arguments. Blank lines and full-line comments yield ok == false.
func parseDirective(line string) (key, rest string, ok bool) {
	s := strings.TrimSpace(line)
	if s == "" || s[0] == '#' {
		return "", "", false
	}

	i := strings.IndexAny(s, " \t=")
	if i < 0 {
		return s, "", true
	}
	key = s[:i]
	if key == "" {
		return "", "", false
	}
	rest = strings.TrimSpace(s[i:])
	rest = strings.TrimPrefix(rest, "=")
	rest = strings.TrimSpace(rest)
	return key, rest, true
}

// stripInlineComment removes an unquoted "#" comment that starts a token.
// Full-line comments are handled by parseDirective as well.
func stripInlineComment(line string) string {
	inQuote := false
	escaped := false
	for i, r := range line {
		switch {
		case escaped:
			escaped = false
		case r == '\\' && inQuote:
			escaped = true
		case r == '"':
			inQuote = !inQuote
		case r == '#' && !inQuote && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return line[:i]
		}
	}
	return line
}

// splitFields splits space- or tab-separated fields, honouring double quotes
// and backslash escapes inside them.
func splitFields(s string) []string {
	var out []string
	var b strings.Builder
	inQuote := false
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			b.WriteRune(r)
			escaped = false
		case r == '\\' && inQuote:
			escaped = true
		case r == '"':
			inQuote = !inQuote
		case (r == ' ' || r == '\t') && !inQuote:
			if b.Len() > 0 {
				out = append(out, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// unquote removes matching double or single quotes from a value.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' && !strings.Contains(s[1:len(s)-1], "'") {
		return s[1 : len(s)-1]
	}
	return s
}

// isPattern reports whether a Host argument is a pattern rather than a
// concrete alias.
func isPattern(s string) bool {
	return s == "" || strings.ContainsAny(s, "*?![]")
}

// hasGlobMeta reports whether a path contains glob metacharacters.
func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
}
