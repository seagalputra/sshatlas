package ssh

import (
	"fmt"
	"os"
	"path/filepath"
)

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
