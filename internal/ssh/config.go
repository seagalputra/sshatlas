// Package ssh reads and writes OpenSSH client configuration and prepares
// invocations of the system ssh client.
//
// It reads a root config, follows top-level Include directives, and produces a
// flat list of concrete host aliases plus the global defaults that apply to
// them. Parse problems that would otherwise hide hosts are collected as
// warnings instead of failing the whole load.
package ssh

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
	return w.Path + ": " + w.Message
}

// Config is the result of loading an SSH config file and its includes.
type Config struct {
	Path     string
	Hosts    []*Host
	Defaults []Option
	// Warnings holds recoverable problems. Each entry is a *Warning.
	Warnings []error
}
