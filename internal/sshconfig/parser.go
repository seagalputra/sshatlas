package sshconfig

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type hostBlock struct {
	patterns []string
	options  []Option
	source   string
}

type parser struct {
	cfg    *Config
	loader Loader
	active map[string]bool
}

// fileState tracks the Host/Match context while scanning one config file.
type fileState struct {
	source  string
	depth   int
	block   *hostBlock
	inMatch bool
}

func (p *parser) file(path string, depth int) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = filepath.Clean(path)
	}
	if depth > p.loader.MaxIncludeDepth {
		p.warn(abs, "include depth limit reached")
		return
	}
	if p.active[abs] {
		p.warn(abs, "include cycle skipped")
		return
	}
	p.active[abs] = true
	defer delete(p.active, abs)

	f, err := os.Open(abs)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			p.warn(abs, "config file not found")
		} else {
			p.warn(abs, "%v", err)
		}
		return
	}
	defer func() { _ = f.Close() }()

	state := &fileState{
		source: abs,
		depth:  depth,
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		p.parseLine(state, strings.TrimSuffix(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		p.warn(abs, "%v", err)
	}
	p.finishBlock(state)
}

func (p *parser) parseLine(state *fileState, line string) {
	line = stripInlineComment(line)
	key, rest, ok := parseDirective(line)
	if !ok {
		return
	}

	switch {
	case strings.EqualFold(key, "Host"):
		p.finishBlock(state)
		state.inMatch = false
		patterns := splitFields(rest)
		if len(patterns) == 0 {
			p.warn(state.source, "host directive has no patterns")
			return
		}
		state.block = &hostBlock{
			patterns: patterns,
			source:   state.source,
		}

	case strings.EqualFold(key, "Match"):
		p.finishBlock(state)
		state.inMatch = true

	case strings.EqualFold(key, "Include"):
		if state.block != nil || state.inMatch {
			p.warn(state.source, "include inside host/match is ignored for listing")
			return
		}
		p.expandIncludes(rest, state.source, state.depth)

	default:
		opt := Option{
			Key:   key,
			Value: unquote(rest),
		}
		switch {
		case state.block != nil:
			state.block.options = append(state.block.options, opt)
		case !state.inMatch:
			p.cfg.Defaults = append(p.cfg.Defaults, opt)
		}
	}
}

func (p *parser) finishBlock(state *fileState) {
	if state.block == nil {
		return
	}
	p.finalizeBlock(state.block)
	state.block = nil
}

func (p *parser) finalizeBlock(b *hostBlock) {
	hasWildcard := false
	for _, pattern := range b.patterns {
		if isPattern(pattern) {
			hasWildcard = true
			continue
		}
		p.cfg.Hosts = append(p.cfg.Hosts, &Host{
			Alias:    pattern,
			Patterns: b.patterns,
			Options:  b.options,
			Source:   b.source,
			Included: b.source != p.cfg.Path,
		})
	}
	if hasWildcard {
		p.cfg.Defaults = append(p.cfg.Defaults, b.options...)
	}
}

func (p *parser) expandIncludes(raw, source string, depth int) {
	for _, token := range splitFields(raw) {
		pattern := unquote(token)
		if pattern == "" {
			continue
		}
		var ok bool
		pattern, ok = p.expandTilde(pattern)
		if !ok {
			continue
		}
		if !filepath.IsAbs(pattern) {
			pattern = filepath.Join(p.loader.IncludeBase, pattern)
		}

		matches, err := filepath.Glob(pattern)
		if err != nil {
			p.warn(source, "bad include pattern %q: %v", pattern, err)
			continue
		}
		if len(matches) == 0 {
			if !hasGlobMeta(pattern) {
				p.warn(source, "include %q not found", ShortenPath(pattern))
			}
			continue
		}
		slices.Sort(matches)
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil || info.IsDir() {
				continue
			}
			p.file(match, depth+1)
		}
	}
}

func (p *parser) expandTilde(s string) (string, bool) {
	switch {
	case s == "~":
		return p.loader.HomeDir, p.loader.HomeDir != ""
	case strings.HasPrefix(s, "~/"):
		if p.loader.HomeDir == "" {
			return "", false
		}
		return filepath.Join(p.loader.HomeDir, strings.TrimPrefix(s, "~/")), true
	default:
		return s, true
	}
}

func (p *parser) warn(path, format string, args ...any) {
	p.cfg.Warnings = append(p.cfg.Warnings, &Warning{
		Path:    path,
		Message: fmt.Sprintf(format, args...),
	})
}

func dedupeHosts(cfg *Config) {
	seen := make(map[string]*Host, len(cfg.Hosts))
	out := cfg.Hosts[:0]
	for _, h := range cfg.Hosts {
		if prev, ok := seen[h.Alias]; ok {
			cfg.Warnings = append(cfg.Warnings, &Warning{
				Path: h.Source,
				Message: fmt.Sprintf(
					"duplicate host %q ignored (first defined at %s)",
					h.Alias, ShortenPath(prev.Source),
				),
			})
			continue
		}
		seen[h.Alias] = h
		out = append(out, h)
	}
	cfg.Hosts = out
}
