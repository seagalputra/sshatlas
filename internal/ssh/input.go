package ssh

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	// ErrHostNotFound reports an alias that is not present in the config.
	ErrHostNotFound = errors.New("host not found")
	// ErrDuplicateAlias reports an alias that already exists in the config.
	ErrDuplicateAlias = errors.New("duplicate host alias")
	// ErrInvalidInput reports an invalid host form value.
	ErrInvalidInput = errors.New("invalid host input")
)

// HostInput is the editable connection part of a host block.
type HostInput struct {
	Alias    string
	HostName string
	User     string
	Port     string
}

// Validate checks the alias, hostname, user, and port.
func (in HostInput) Validate() error {
	if in.Alias == "" {
		return fmt.Errorf("%w: alias is required", ErrInvalidInput)
	}
	if strings.ContainsAny(in.Alias, " \t\r\n#\"'=*?![]") {
		return fmt.Errorf("%w: alias contains invalid characters", ErrInvalidInput)
	}
	if in.HostName == "" {
		return fmt.Errorf("%w: hostname is required", ErrInvalidInput)
	}
	if strings.ContainsAny(in.HostName, " \t\r\n") {
		return fmt.Errorf("%w: hostname contains whitespace", ErrInvalidInput)
	}
	if strings.ContainsAny(in.User, "\r\n") || strings.ContainsAny(in.User, " \t") {
		return fmt.Errorf("%w: user contains whitespace", ErrInvalidInput)
	}
	if in.Port != "" {
		port, err := strconv.Atoi(in.Port)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("%w: port must be between 1 and 65535", ErrInvalidInput)
		}
	}
	return nil
}

func (in HostInput) options() []Option {
	fields := []struct {
		key   string
		value string
	}{
		{
			key:   "HostName",
			value: in.HostName,
		},
		{
			key:   "User",
			value: in.User,
		},
		{
			key:   "Port",
			value: in.Port,
		},
	}
	opts := make([]Option, 0, len(fields))
	for _, f := range fields {
		if f.value == "" {
			continue
		}
		opts = append(opts, Option{
			Key:   f.key,
			Value: f.value,
		})
	}
	return opts
}
