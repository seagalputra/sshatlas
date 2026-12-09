package ssh

import (
	"os"
	"strings"
)

// Host returns the first host with the given alias, or nil.
func (c *Config) Host(alias string) *Host {
	for _, h := range c.Hosts {
		if h.Alias == alias {
			return h
		}
	}
	return nil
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
func (c *Config) Effective(h *Host) Endpoint {
	ep := Endpoint{
		User:     os.Getenv("USER"),
		Hostname: h.Alias,
		Port:     "22",
	}
	if ep.User == "" {
		ep.User = "user"
	}
	if v, ok := c.First(h, "HostName"); ok && v != "" {
		ep.Hostname = v
	}
	if v, ok := c.First(h, "User"); ok && v != "" {
		ep.User = v
	}
	if v, ok := c.First(h, "Port"); ok && v != "" {
		ep.Port = v
	}
	return ep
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
