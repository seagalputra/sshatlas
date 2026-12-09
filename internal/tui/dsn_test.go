package tui

import (
	"testing"
)

func TestParseDSN(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want dsn
	}{
		{
			name: "user host port",
			dsn:  "user@127.0.0.1:4989",
			want: dsn{
				User: "user",
				Host: "127.0.0.1",
				Port: "4989",
			},
		},
		{
			name: "host port",
			dsn:  "127.0.0.1:4989",
			want: dsn{
				Host: "127.0.0.1",
				Port: "4989",
			},
		},
		{
			name: "user host",
			dsn:  "deploy@prod",
			want: dsn{
				User: "deploy",
				Host: "prod",
			},
		},
		{
			name: "host",
			dsn:  "prod",
			want: dsn{
				Host: "prod",
			},
		},
		{
			name: "ipv6",
			dsn:  "user@[::1]:2222",
			want: dsn{
				User: "user",
				Host: "::1",
				Port: "2222",
			},
		},
		{
			name: "ipv6 without port",
			dsn:  "[::1]",
			want: dsn{
				Host: "::1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDSN(tt.dsn)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("parseDSN(%q) = %+v, want %+v", tt.dsn, got, tt.want)
			}
		})
	}
}

func TestParseDSNInvalid(t *testing.T) {
	for _, dsn := range []string{
		"",
		"@host",
		"user@",
		"host:",
		"host:0",
		"host:70000",
		"host:abc",
		"::1",
		"[]:22",
		"host with space",
		"[::1]x",
		"[::1]:",
	} {
		t.Run(dsn, func(t *testing.T) {
			if _, err := parseDSN(dsn); err == nil {
				t.Fatalf("parseDSN(%q) should fail", dsn)
			}
		})
	}
}

func TestFormatDSN(t *testing.T) {
	tests := []struct {
		name string
		user string
		host string
		port string
		want string
	}{
		{
			name: "full",
			user: "deploy",
			host: "10.0.0.1",
			port: "22",
			want: "deploy@10.0.0.1:22",
		},
		{
			name: "host only",
			host: "prod",
			want: "prod",
		},
		{
			name: "ipv6",
			host: "::1",
			port: "2222",
			want: "[::1]:2222",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatDSN(tt.user, tt.host, tt.port); got != tt.want {
				t.Fatalf("formatDSN = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAutoAlias(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		port     string
		existing []string
		want     string
	}{
		{
			name: "host and port",
			host: "127.0.0.1",
			port: "4989",
			want: "127.0.0.1-4989",
		},
		{
			name: "default port",
			host: "127.0.0.1",
			port: "22",
			want: "127.0.0.1",
		},
		{
			name:     "collision",
			host:     "prod",
			existing: []string{"prod"},
			want:     "prod-2",
		},
		{
			name:     "second collision",
			host:     "prod",
			existing: []string{"prod", "prod-2"},
			want:     "prod-3",
		},
		{
			name: "ipv6 sanitized",
			host: "::1",
			port: "2222",
			want: "1-2222",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := autoAlias(tt.host, tt.port, tt.existing); got != tt.want {
				t.Fatalf("autoAlias = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizeAlias(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{
			in:   "127.0.0.1",
			want: "127.0.0.1",
		},
		{
			in:   "::1",
			want: "1",
		},
		{
			in:   "host name",
			want: "host-name",
		},
		{
			in:   "host//name",
			want: "host-name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := sanitizeAlias(tt.in); got != tt.want {
				t.Fatalf("sanitizeAlias(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestAutoAliasAvoidsExisting(t *testing.T) {
	if got := autoAlias("prod", "", []string{"prod", "prod-2", "prod-3"}); got != "prod-4" {
		t.Fatalf("autoAlias = %q, want prod-4", got)
	}
}
