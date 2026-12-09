package ssh

import "fmt"

// Store reads and edits one OpenSSH config file and its include files.
type Store struct {
	path   string
	loader Loader
}

// NewStore returns a store for the config at path.
func NewStore(path string) *Store {
	return &Store{
		path: path,
	}
}

// Load reads the root config and every top-level include.
func (s *Store) Load() (*Config, error) {
	return s.loader.Load(s.path)
}

// Create adds a host block to the root config.
func (s *Store) Create(in HostInput) error {
	if err := in.Validate(); err != nil {
		return err
	}
	cfg, err := s.Load()
	if err != nil {
		return err
	}
	if cfg.Host(in.Alias) != nil {
		return fmt.Errorf("%w: %s", ErrDuplicateAlias, in.Alias)
	}
	return addHost(cfg.Path, in)
}

// Update changes a host block in the file that defines it.
func (s *Store) Update(alias string, in HostInput) error {
	if err := in.Validate(); err != nil {
		return err
	}
	cfg, err := s.Load()
	if err != nil {
		return err
	}
	h := cfg.Host(alias)
	if h == nil {
		return fmt.Errorf("%w: %s", ErrHostNotFound, alias)
	}
	if in.Alias != alias && cfg.Host(in.Alias) != nil {
		return fmt.Errorf("%w: %s", ErrDuplicateAlias, in.Alias)
	}
	return updateHost(h.Source, alias, in)
}

// Delete removes a host block or one alias from a shared block.
func (s *Store) Delete(alias string) error {
	cfg, err := s.Load()
	if err != nil {
		return err
	}
	h := cfg.Host(alias)
	if h == nil {
		return fmt.Errorf("%w: %s", ErrHostNotFound, alias)
	}
	return deleteHost(h.Source, alias)
}
