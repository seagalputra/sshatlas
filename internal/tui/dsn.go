package tui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// dsn is a destination parsed from the add-host input.
type dsn struct {
	User string
	Host string
	Port string
}

func parseDSN(raw string) (dsn, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return dsn{}, errors.New("dsn is required")
	}
	if strings.ContainsAny(s, " \t\r\n") {
		return dsn{}, errors.New("dsn contains whitespace")
	}

	user := ""
	rest := s
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		user = rest[:i]
		rest = rest[i+1:]
		if user == "" {
			return dsn{}, errors.New("user is required before @")
		}
	}

	host, port, err := splitHostPort(rest)
	if err != nil {
		return dsn{}, err
	}

	d := dsn{
		User: user,
		Host: host,
		Port: port,
	}
	if err := d.validate(); err != nil {
		return dsn{}, err
	}
	return d, nil
}

func (d dsn) validate() error {
	if d.Host == "" {
		return errors.New("host is required")
	}
	if strings.ContainsAny(d.Host, " \t@") {
		return errors.New("host contains invalid characters")
	}
	if strings.ContainsAny(d.User, " \t@") {
		return errors.New("user contains invalid characters")
	}
	if d.Port == "" {
		return nil
	}
	port, err := strconv.Atoi(d.Port)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	return nil
}

func splitHostPort(s string) (string, string, error) {
	if strings.HasPrefix(s, "[") {
		end := strings.Index(s, "]")
		if end < 0 {
			return "", "", errors.New("ipv6 address is missing ]")
		}
		host := s[1:end]
		after := s[end+1:]
		if after == "" {
			return host, "", nil
		}
		if !strings.HasPrefix(after, ":") {
			return "", "", errors.New("unexpected characters after ipv6 address")
		}
		port := after[1:]
		if port == "" {
			return "", "", errors.New("port is empty")
		}
		return host, port, nil
	}

	if strings.Count(s, ":") > 1 {
		return "", "", errors.New("use brackets for ipv6 addresses")
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		host, port := s[:i], s[i+1:]
		if host == "" {
			return "", "", errors.New("host is required")
		}
		if port == "" {
			return "", "", errors.New("port is empty")
		}
		return host, port, nil
	}
	return s, "", nil
}

func formatDSN(user, host, port string) string {
	h := host
	if strings.Contains(h, ":") && !strings.HasPrefix(h, "[") {
		h = "[" + h + "]"
	}
	if port != "" {
		h += ":" + port
	}
	if user != "" {
		h = user + "@" + h
	}
	return h
}

func autoAlias(host, port string, existing []string) string {
	base := sanitizeAlias(host)
	if base == "" {
		base = "host"
	}
	if port != "" && port != "22" {
		base += "-" + port
	}

	alias := base
	for i := 2; slices.Contains(existing, alias); i++ {
		alias = fmt.Sprintf("%s-%d", base, i)
	}
	return alias
}

func sanitizeAlias(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' || r == '-':
			b.WriteRune(r)
			dash = r == '-'
		default:
			if !dash {
				b.WriteRune('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
