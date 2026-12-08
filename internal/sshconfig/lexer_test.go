package sshconfig

import (
	"slices"
	"testing"
)

func TestParseDirective(t *testing.T) {
	tests := []struct {
		line string
		key  string
		rest string
		ok   bool
	}{
		{
			line: "Host foo",
			key:  "Host",
			rest: "foo",
			ok:   true,
		},
		{
			line: "  Host   foo bar  ",
			key:  "Host",
			rest: "foo bar",
			ok:   true,
		},
		{
			line: "Host=foo",
			key:  "Host",
			rest: "foo",
			ok:   true,
		},
		{
			line: "User = alice",
			key:  "User",
			rest: "alice",
			ok:   true,
		},
		{
			line: "\tPort\t2222",
			key:  "Port",
			rest: "2222",
			ok:   true,
		},
		{
			line: `IdentityFile "~/.ssh/key one"`,
			key:  "IdentityFile",
			rest: `"~/.ssh/key one"`,
			ok:   true,
		},
		{
			line: "Host",
			key:  "Host",
			rest: "",
			ok:   true,
		},
		{
			line: "",
			key:  "",
			rest: "",
			ok:   false,
		},
		{
			line: "   ",
			key:  "",
			rest: "",
			ok:   false,
		},
		{
			line: "# comment",
			key:  "",
			rest: "",
			ok:   false,
		},
		{
			line: "  # indented comment",
			key:  "",
			rest: "",
			ok:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			key, rest, ok := parseDirective(tt.line)
			if key != tt.key || rest != tt.rest || ok != tt.ok {
				t.Fatalf("parseDirective(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tt.line, key, rest, ok, tt.key, tt.rest, tt.ok)
			}
		})
	}
}

func TestStripInlineComment(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{
			line: "Host foo",
			want: "Host foo",
		},
		{
			line: "Host foo # trailing",
			want: "Host foo ",
		},
		{
			line: "Host foo\t# trailing",
			want: "Host foo\t",
		},
		{
			line: "# full line",
			want: "",
		},
		{
			line: "Host foo#bar",
			want: "Host foo#bar",
		},
		{
			line: `IdentityFile "a#b"`,
			want: `IdentityFile "a#b"`,
		},
		{
			line: `IdentityFile "a\"#b"`,
			want: `IdentityFile "a\"#b"`,
		},
		{
			line: `IdentityFile "a" # c`,
			want: `IdentityFile "a" `,
		},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := stripInlineComment(tt.line); got != tt.want {
				t.Fatalf("stripInlineComment(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestSplitFields(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{
			in:   "alpha beta",
			want: []string{"alpha", "beta"},
		},
		{
			in:   "  alpha   beta  ",
			want: []string{"alpha", "beta"},
		},
		{
			in:   "alpha\tbeta",
			want: []string{"alpha", "beta"},
		},
		{
			in:   `"key one" two`,
			want: []string{"key one", "two"},
		},
		{
			in:   `"a \"b\" c"`,
			want: []string{`a "b" c`},
		},
		{
			in:   `"unterminated`,
			want: []string{"unterminated"},
		},
		{
			in:   "",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := splitFields(tt.in); !slices.Equal(got, tt.want) {
				t.Fatalf("splitFields(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestUnquote(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{
			in:   `"~/.ssh/key one"`,
			want: "~/.ssh/key one",
		},
		{
			in:   `'single quoted'`,
			want: "single quoted",
		},
		{
			in:   `"a\nb"`,
			want: "a\nb",
		},
		{
			in:   `"a\"b"`,
			want: `a"b`,
		},
		{
			in:   `"unterminated`,
			want: `"unterminated`,
		},
		{
			in:   `'it''s'`,
			want: `'it''s'`,
		},
		{
			in:   `plain`,
			want: "plain",
		},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := unquote(tt.in); got != tt.want {
				t.Fatalf("unquote(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
