package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const maxIncludeDepth = 16

type hostBlock struct {
	patterns []string
	options  []Option
	source   string
	line     int
}

func loadFile(cfg *Config, path, includeBase string, depth int, active map[string]bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if depth > maxIncludeDepth {
		cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s: include depth limit reached", shortPath(abs)))
		return
	}
	if active[abs] {
		cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s: include cycle skipped", shortPath(abs)))
		return
	}
	active[abs] = true
	defer delete(active, abs)

	data, err := os.ReadFile(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s: config file not found", shortPath(abs)))
		} else {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s: %v", shortPath(abs), err))
		}
		return
	}

	var block *hostBlock
	inMatch := false

	finish := func() {
		if block == nil {
			return
		}
		finalizeBlock(cfg, block)
		block = nil
	}

	for i, raw := range strings.Split(string(data), "\n") {
		lineNo := i + 1
		line := strings.TrimSuffix(raw, "\r")
		line = stripInlineComment(line)
		key, rest, ok := parseDirective(line)
		if !ok {
			continue
		}

		switch {
		case strings.EqualFold(key, "Host"):
			finish()
			inMatch = false
			patterns := splitFields(rest)
			if len(patterns) == 0 {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s:%d: Host directive has no patterns", shortPath(abs), lineNo))
				continue
			}
			block = &hostBlock{patterns: patterns, source: abs, line: lineNo}

		case strings.EqualFold(key, "Match"):
			finish()
			inMatch = true

		case strings.EqualFold(key, "Include"):
			if block != nil || inMatch {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s:%d: Include inside Host/Match is ignored for listing", shortPath(abs), lineNo))
				continue
			}
			expandIncludes(cfg, rest, includeBase, depth, active, abs, lineNo)

		default:
			opt := Option{Key: key, Value: unquote(rest), Source: abs, Line: lineNo}
			switch {
			case block != nil:
				block.options = append(block.options, opt)
			case !inMatch:
				cfg.Defaults = append(cfg.Defaults, opt)
			}
		}
	}
	finish()
}

func finalizeBlock(cfg *Config, b *hostBlock) {
	hasWildcard := false
	for _, p := range b.patterns {
		if isPattern(p) {
			hasWildcard = true
			continue
		}
		cfg.Hosts = append(cfg.Hosts, &Host{
			Alias:    p,
			Patterns: b.patterns,
			Options:  b.options,
			Source:   b.source,
			Line:     b.line,
			Included: b.source != cfg.Path,
		})
	}
	if hasWildcard {
		cfg.Defaults = append(cfg.Defaults, b.options...)
	}
}

func isPattern(s string) bool {
	return s == "" || strings.ContainsAny(s, "*?![]")
}

func expandIncludes(cfg *Config, raw, includeBase string, depth int, active map[string]bool, source string, line int) {
	home, _ := os.UserHomeDir()
	for _, token := range splitFields(raw) {
		p := unquote(token)
		if p == "" {
			continue
		}
		if p == "~" {
			if home == "" {
				continue
			}
			p = home
		} else if strings.HasPrefix(p, "~/") {
			if home == "" {
				continue
			}
			p = filepath.Join(home, strings.TrimPrefix(p, "~/"))
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(includeBase, p)
		}

		matches, err := filepath.Glob(p)
		if err != nil {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s:%d: bad Include pattern %q: %v", shortPath(source), line, p, err))
			continue
		}
		if len(matches) == 0 {
			if !hasGlobMeta(p) {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s:%d: Include %q not found", shortPath(source), line, shortPath(p)))
			}
			continue
		}
		sort.Strings(matches)
		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil || info.IsDir() {
				continue
			}
			loadFile(cfg, m, includeBase, depth+1, active)
		}
	}
}

func dedupeHosts(cfg *Config) {
	seen := make(map[string]*Host)
	out := cfg.Hosts[:0]
	for _, h := range cfg.Hosts {
		if prev, ok := seen[h.Alias]; ok {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf(
				"duplicate host %q at %s:%d ignored (first defined at %s:%d)",
				h.Alias, shortPath(h.Source), h.Line, shortPath(prev.Source), prev.Line,
			))
			continue
		}
		seen[h.Alias] = h
		out = append(out, h)
	}
	cfg.Hosts = out
}

func parseDirective(line string) (key, rest string, ok bool) {
	s := strings.TrimSpace(line)
	if s == "" || strings.HasPrefix(s, "#") {
		return "", "", false
	}

	i := 0
	for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '=' {
		i++
	}
	key = s[:i]
	if key == "" {
		return "", "", false
	}
	rest = strings.TrimLeft(s[i:], " \t")
	if strings.HasPrefix(rest, "=") {
		rest = strings.TrimLeft(rest[1:], " \t")
	}
	return key, strings.TrimSpace(rest), true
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

func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
}
