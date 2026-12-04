package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func aliases(cfg *Config) []string {
	out := make([]string, 0, len(cfg.Hosts))
	for _, h := range cfg.Hosts {
		out = append(out, h.Alias)
	}
	return out
}

func TestLoadBasic(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `# leading comment
Host *
    ServerAliveInterval 60
    User defaultuser

Host alpha beta
    HostName 10.0.0.1
    User alice
    Port 2222
    IdentityFile "~/.ssh/key one"

Host gamma
    HostName=gamma.example.com
    User=bob
`)

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	got := aliases(cfg)
	want := []string{"alpha", "beta", "gamma"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if len(cfg.Defaults) == 0 {
		t.Fatal("expected Host * defaults")
	}

	alpha := cfg.Hosts[0]
	if alpha.Included {
		t.Fatal("alpha should not be marked included")
	}
	if v, ok := cfg.First(alpha, "User"); !ok || v != "alice" {
		t.Fatalf("alpha user = %q, %v", v, ok)
	}
	if v, ok := alpha.First("IdentityFile"); !ok || v != "~/.ssh/key one" {
		t.Fatalf("alpha identity = %q, %v", v, ok)
	}
	if user, host, port := cfg.Effective(alpha); user != "alice" || host != "10.0.0.1" || port != "2222" {
		t.Fatalf("alpha effective = %s@%s:%s", user, host, port)
	}

	gamma := cfg.Hosts[2]
	if v, ok := gamma.First("HostName"); !ok || v != "gamma.example.com" {
		t.Fatalf("gamma hostname = %q, %v", v, ok)
	}
	if user, _, port := cfg.Effective(gamma); user != "bob" || port != "22" {
		t.Fatalf("gamma effective = %s:%s", user, port)
	}
	if _, ok := gamma.First("Port"); ok {
		t.Fatal("gamma should not have an explicit port")
	}
}

func TestIncludeOrderAndFlags(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `Include conf.d/*.conf

Host first
    HostName 1.1.1.1

Host last
    HostName 3.3.3.3
`)
	writeTemp(t, dir, "conf.d/10-middle.conf", "Host middle\n    HostName 2.2.2.2\n")

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	got := aliases(cfg)
	want := []string{"middle", "first", "last"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if cfg.Hosts[0].Included != true {
		t.Fatal("middle should be marked included")
	}
	if cfg.Hosts[1].Included || cfg.Hosts[2].Included {
		t.Fatal("root hosts must not be marked included")
	}
}

func TestIncludeCycle(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.conf", "Include b.conf\nHost alpha\n")
	writeTemp(t, dir, "b.conf", "Include a.conf\nHost beta\n")

	cfg, err := loadConfig(a, dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(cfg.Hosts) != 2 {
		t.Fatalf("hosts = %v, want alpha and beta", aliases(cfg))
	}
	if !hasWarning(cfg, "cycle") {
		t.Fatalf("expected cycle warning, got %v", cfg.Warnings)
	}
}

func TestIncludeInsideHostIsIgnored(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host foo\n    Include other.conf\n")
	writeTemp(t, dir, "other.conf", "Host bar\n")

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := aliases(cfg); len(got) != 1 || got[0] != "foo" {
		t.Fatalf("aliases = %v, want [foo]", got)
	}
	if !hasWarning(cfg, "Include inside Host") {
		t.Fatalf("expected include warning, got %v", cfg.Warnings)
	}
}

func TestDuplicateHosts(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host dup\n    User a\nHost dup\n    User b\n")

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := aliases(cfg); len(got) != 1 || got[0] != "dup" {
		t.Fatalf("aliases = %v, want [dup]", got)
	}
	if !hasWarning(cfg, "duplicate host") {
		t.Fatalf("expected duplicate warning, got %v", cfg.Warnings)
	}
}

func TestMissingConfig(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(filepath.Join(dir, "nope"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Hosts) != 0 {
		t.Fatalf("hosts = %v, want none", aliases(cfg))
	}
	if !hasWarning(cfg, "not found") {
		t.Fatalf("expected not found warning, got %v", cfg.Warnings)
	}
}

func TestWildcardsAreNotListed(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host web-*\n    User deploy\nHost concrete\n    HostName 4.4.4.4\n")

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := aliases(cfg); len(got) != 1 || got[0] != "concrete" {
		t.Fatalf("aliases = %v, want [concrete]", got)
	}
	if user, _, _ := cfg.Effective(cfg.Hosts[0]); user != "deploy" {
		t.Fatalf("concrete user = %q, want deploy", user)
	}
}

func TestCRLFAndInlineComment(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host crlf # trailing comment\r\n    HostName 5.5.5.5\r\n")

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := aliases(cfg); len(got) != 1 || got[0] != "crlf" {
		t.Fatalf("aliases = %v, want [crlf]", got)
	}
	if v, _ := cfg.First(cfg.Hosts[0], "HostName"); v != "5.5.5.5" {
		t.Fatalf("hostname = %q", v)
	}
}

func TestMatchBlockIgnored(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `Host before
    HostName 1.1.1.1
Match host example.com
    User ignored
Host after
    HostName 2.2.2.2
`)

	cfg, err := loadConfig(root, dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := aliases(cfg); strings.Join(got, ",") != "before,after" {
		t.Fatalf("aliases = %v", got)
	}
}

func hasWarning(cfg *Config, substr string) bool {
	for _, w := range cfg.Warnings {
		if strings.Contains(w, substr) {
			return true
		}
	}
	return false
}
