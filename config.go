package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Option is a single key/value pair from an SSH config file.
type Option struct {
	Key    string
	Value  string
	Source string
	Line   int
}

// Host is a concrete SSH host alias.
type Host struct {
	Alias    string
	Patterns []string
	Options  []Option
	Source   string
	Line     int
	Included bool
}

// Config is the result of loading an SSH config file and its includes.
type Config struct {
	Path     string
	Hosts    []*Host
	Defaults []Option
	Warnings []string
}

// LoadConfig reads path and every top-level Include it references. The file is
// never modified. A missing file is reported as a warning, not an error.
func LoadConfig(path string) (*Config, error) {
	home, _ := os.UserHomeDir()
	includeBase := path
	if home != "" {
		includeBase = filepath.Join(home, ".ssh")
	}
	return loadConfig(path, includeBase)
}

func loadConfig(path, includeBase string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{Path: abs}
	loadFile(cfg, abs, includeBase, 0, map[string]bool{})
	dedupeHosts(cfg)
	return cfg, nil
}

// First returns the first explicit value for key in the host block.
func (h *Host) First(key string) (string, bool) {
	for _, o := range h.Options {
		if strings.EqualFold(o.Key, key) {
			return o.Value, true
		}
	}
	return "", false
}

// All returns every explicit value for key in the host block.
func (h *Host) All(key string) []string {
	var out []string
	for _, o := range h.Options {
		if strings.EqualFold(o.Key, key) {
			out = append(out, o.Value)
		}
	}
	return out
}

// First returns the first value for key, falling back to config-wide defaults
// such as Host * and global options.
func (c *Config) First(h *Host, key string) (string, bool) {
	if v, ok := h.First(key); ok {
		return v, true
	}
	for _, o := range c.Defaults {
		if strings.EqualFold(o.Key, key) {
			return o.Value, true
		}
	}
	return "", false
}

// Effective returns the values used for the host summary line.
func (c *Config) Effective(h *Host) (user, hostname, port string) {
	hostname = h.Alias
	if v, ok := c.First(h, "HostName"); ok && v != "" {
		hostname = v
	}

	user = os.Getenv("USER")
	if user == "" {
		user = "user"
	}
	if v, ok := c.First(h, "User"); ok && v != "" {
		user = v
	}

	port = "22"
	if v, ok := c.First(h, "Port"); ok && v != "" {
		port = v
	}
	return user, hostname, port
}

// IdentityFile returns the first identity file that applies to the host.
func (c *Config) IdentityFile(h *Host) string {
	v, _ := c.First(h, "IdentityFile")
	return v
}

// Inherited returns defaults that the host does not override itself.
func (c *Config) Inherited(h *Host) []Option {
	var out []Option
	for _, o := range c.Defaults {
		if _, ok := h.First(o.Key); ok {
			continue
		}
		out = append(out, o)
	}
	return out
}

// shortPath replaces the user's home directory with ~ for display.
func shortPath(p string) string {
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
