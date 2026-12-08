// Package sshconfig loads OpenSSH client configuration files.
//
// It reads a root config, follows top-level Include directives, and produces a
// flat list of concrete host aliases plus the global defaults that apply to
// them. Parse problems that would otherwise hide hosts are collected as
// warnings instead of failing the whole load.
package sshconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Option is a single key/value pair from an SSH config file.
type Option struct {
	Key   string
	Value string
}

// Host is a concrete SSH host alias.
type Host struct {
	Alias    string
	Patterns []string
	Options  []Option
	Source   string
	Included bool
}

// Endpoint is the connection target derived from a host and its defaults.
type Endpoint struct {
	User     string
	Hostname string
	Port     string
}

// Warning is a recoverable problem found while loading a config file.
type Warning struct {
	Path    string
	Message string
}

// Error implements error. The pointer receiver keeps Warning itself from
// implementing error, so the intended form is unambiguous.
func (w *Warning) Error() string {
	if w.Path == "" {
		return w.Message
	}
	return ShortenPath(w.Path) + ": " + w.Message
}

// Config is the result of loading an SSH config file and its includes.
type Config struct {
	Path     string
	Hosts    []*Host
	Defaults []Option
	// Warnings holds recoverable problems. Each entry is a *Warning.
	Warnings []error
}

const defaultMaxIncludeDepth = 16

// Loader controls how config files and their includes are read. The zero value
// is ready to use and reads the user's config the same way OpenSSH does.
type Loader struct {
	// HomeDir is used for tilde expansion and as the base of the default
	// IncludeBase. Empty means os.UserHomeDir.
	HomeDir string
	// IncludeBase resolves relative Include paths. Empty means
	// filepath.Join(HomeDir, ".ssh").
	IncludeBase string
	// MaxIncludeDepth bounds nested includes. Zero or negative means the
	// default of 16.
	MaxIncludeDepth int
}

// Load reads path and every top-level Include it references using the default
// Loader. The file is never modified. A missing file is reported as a warning,
// not an error.
func Load(path string) (*Config, error) {
	loader := Loader{}
	return loader.Load(path)
}

// Load reads path and every top-level Include it references. The file is never
// modified. A missing file is reported as a warning, not an error.
func (l Loader) Load(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve config path: %w", err)
	}

	l = l.withDefaults()
	cfg := &Config{
		Path: abs,
	}
	p := parser{
		cfg:    cfg,
		loader: l,
		active: make(map[string]bool, 4),
	}
	p.file(abs, 0)
	dedupeHosts(cfg)
	return cfg, nil
}

func (l Loader) withDefaults() Loader {
	if l.HomeDir == "" {
		l.HomeDir, _ = os.UserHomeDir()
	}
	if l.IncludeBase == "" && l.HomeDir != "" {
		l.IncludeBase = filepath.Join(l.HomeDir, ".ssh")
	}
	if l.MaxIncludeDepth <= 0 {
		l.MaxIncludeDepth = defaultMaxIncludeDepth
	}
	return l
}

// ShortenPath replaces the user's home directory with ~ for display.
func ShortenPath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+string(os.PathSeparator)) {
		return "~" + p[len(home):]
	}
	return p
}
