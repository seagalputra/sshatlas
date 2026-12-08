package sshconfig

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func loadFiles(t *testing.T, root string, files map[string]string) *Config {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeTemp(t, dir, name, content)
	}

	loader := Loader{
		IncludeBase: dir,
	}
	cfg, err := loader.Load(filepath.Join(dir, root))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func aliases(cfg *Config) []string {
	out := make([]string, 0, len(cfg.Hosts))
	for _, h := range cfg.Hosts {
		out = append(out, h.Alias)
	}
	return out
}

func hasWarning(cfg *Config, substr string) bool {
	for _, w := range cfg.Warnings {
		if strings.Contains(w.Error(), substr) {
			return true
		}
	}
	return false
}

func TestLoadHosts(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": `# leading comment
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
`,
	})

	if got, want := aliases(cfg), []string{"alpha", "beta", "gamma"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if len(cfg.Defaults) == 0 {
		t.Fatal("expected Host * defaults")
	}

	alpha := cfg.Hosts[0]
	if alpha.Included {
		t.Fatal("alpha should not be marked included")
	}
	if !slices.Equal(alpha.Patterns, []string{"alpha", "beta"}) {
		t.Fatalf("alpha patterns = %v", alpha.Patterns)
	}
	if v, ok := cfg.First(alpha, "User"); !ok || v != "alice" {
		t.Fatalf("alpha user = %q, %v", v, ok)
	}
	if v, ok := alpha.First("IdentityFile"); !ok || v != "~/.ssh/key one" {
		t.Fatalf("alpha identity = %q, %v", v, ok)
	}
	wantAlpha := Endpoint{
		User:     "alice",
		Hostname: "10.0.0.1",
		Port:     "2222",
	}
	if ep := cfg.Effective(alpha); ep != wantAlpha {
		t.Fatalf("alpha effective = %+v", ep)
	}

	gamma := cfg.Hosts[2]
	if v, ok := gamma.First("HostName"); !ok || v != "gamma.example.com" {
		t.Fatalf("gamma hostname = %q, %v", v, ok)
	}
	if ep := cfg.Effective(gamma); ep.User != "bob" || ep.Port != "22" {
		t.Fatalf("gamma effective = %+v", ep)
	}
	if _, ok := gamma.First("Port"); ok {
		t.Fatal("gamma should not have an explicit port")
	}
}

func TestLoadLineSyntax(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": "Host crlf # trailing comment\r\n    HostName 5.5.5.5\r\n",
	})

	if got, want := aliases(cfg), []string{"crlf"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if v, _ := cfg.First(cfg.Hosts[0], "HostName"); v != "5.5.5.5" {
		t.Fatalf("hostname = %q", v)
	}
}

func TestLoadWildcards(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": `Host web-*
    User deploy
Host !internal *
    User other
Host concrete
    HostName 4.4.4.4
`,
	})

	if got, want := aliases(cfg), []string{"concrete"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if ep := cfg.Effective(cfg.Hosts[0]); ep.User != "deploy" {
		t.Fatalf("concrete user = %q, want deploy", ep.User)
	}
}

func TestLoadMatchIgnored(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": `Host before
    HostName 1.1.1.1
Match host example.com
    User ignored
Host after
    HostName 2.2.2.2
`,
	})

	if got, want := aliases(cfg), []string{"before", "after"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
}

func TestLoadDuplicateHosts(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": "Host dup\n    User a\nHost dup\n    User b\n",
	})

	if got, want := aliases(cfg), []string{"dup"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if v, _ := cfg.Hosts[0].First("User"); v != "a" {
		t.Fatalf("first duplicate should win, user = %q", v)
	}
	if !hasWarning(cfg, "duplicate host") {
		t.Fatalf("expected duplicate warning, got %v", cfg.Warnings)
	}
}

func TestLoadDuplicateAcrossIncludes(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config":     "Include extra.conf\nHost dup\n    User root\n",
		"extra.conf": "Host dup\n    User included\n",
	})

	if got, want := aliases(cfg), []string{"dup"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if v, _ := cfg.Hosts[0].First("User"); v != "included" {
		t.Fatalf("first definition should win, user = %q", v)
	}
	if !hasWarning(cfg, "duplicate host") {
		t.Fatalf("expected duplicate warning, got %v", cfg.Warnings)
	}
}

func TestLoadMissingRoot(t *testing.T) {
	dir := t.TempDir()
	loader := Loader{
		IncludeBase: dir,
	}
	cfg, err := loader.Load(filepath.Join(dir, "nope"))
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

func TestShortenPathWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")

	const p = "/etc/ssh/ssh_config"
	if got := ShortenPath(p); got != p {
		t.Fatalf("ShortenPath(%q) = %q, want unchanged", p, got)
	}
}

func TestWarningsAsErrors(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": "Include missing.conf\n",
	})

	joined := errors.Join(cfg.Warnings...)
	if joined == nil {
		t.Fatal("errors.Join returned nil")
	}
	if !errors.Is(joined, cfg.Warnings[0]) {
		t.Fatal("joined warnings do not match the original warning")
	}
	if !strings.Contains(joined.Error(), "not found") {
		t.Fatalf("joined error = %q", joined)
	}
}

func TestLoadIncludes(t *testing.T) {
	cfg := loadFiles(t, "config", map[string]string{
		"config": `Include conf.d/*.conf

Host first
    HostName 1.1.1.1

Host last
    HostName 3.3.3.3
`,
		"conf.d/10-middle.conf": "Include extra.conf\nHost middle\n    HostName 2.2.2.2\n",
		"conf.d/20-late.conf":   "Host late\n",
		"extra.conf":            "Host nested\n",
	})

	got := aliases(cfg)
	want := []string{"nested", "middle", "late", "first", "last"}
	if !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	for i := 0; i < 3; i++ {
		if !cfg.Hosts[i].Included {
			t.Fatalf("host %q should be marked included", cfg.Hosts[i].Alias)
		}
	}
	for i := 3; i < 5; i++ {
		if cfg.Hosts[i].Included {
			t.Fatalf("root host %q must not be marked included", cfg.Hosts[i].Alias)
		}
	}
}

func TestLoadIncludeEdgeCases(t *testing.T) {
	tests := []struct {
		name         string
		root         string
		files        map[string]string
		wantAliases  []string
		wantWarnings []string
	}{
		{
			name:         "missing file",
			root:         "Include missing.conf\n",
			wantWarnings: []string{"not found"},
		},
		{
			name: "glob with no matches",
			root: "Include conf.d/*.conf\n",
		},
		{
			name:         "malformed glob",
			root:         "Include [\n",
			wantWarnings: []string{"bad include pattern"},
		},
		{
			name:        "include inside host",
			root:        "Host foo\n    Include other.conf\n",
			files:       map[string]string{"other.conf": "Host bar\n"},
			wantAliases: []string{"foo"},
			wantWarnings: []string{
				"include inside host/match",
			},
		},
		{
			name:        "include inside match",
			root:        "Match host example.com\n    Include other.conf\nHost bar\n",
			files:       map[string]string{"other.conf": "Host nested\n"},
			wantAliases: []string{"bar"},
			wantWarnings: []string{
				"include inside host/match",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := make(map[string]string, len(tt.files)+1)
			for name, content := range tt.files {
				files[name] = content
			}
			files["config"] = tt.root
			cfg := loadFiles(t, "config", files)

			if got := aliases(cfg); !slices.Equal(got, tt.wantAliases) {
				t.Fatalf("aliases = %v, want %v", got, tt.wantAliases)
			}
			if len(tt.wantWarnings) == 0 {
				if len(cfg.Warnings) != 0 {
					t.Fatalf("warnings = %v, want none", cfg.Warnings)
				}
				return
			}
			for _, want := range tt.wantWarnings {
				if !hasWarning(cfg, want) {
					t.Fatalf("warnings = %v, missing %q", cfg.Warnings, want)
				}
			}
		})
	}
}

func TestLoadIncludeCycle(t *testing.T) {
	cfg := loadFiles(t, "a.conf", map[string]string{
		"a.conf": "Include b.conf\nHost alpha\n",
		"b.conf": "Include a.conf\nHost beta\n",
	})

	if got, want := aliases(cfg), []string{"beta", "alpha"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if !hasWarning(cfg, "cycle") {
		t.Fatalf("expected cycle warning, got %v", cfg.Warnings)
	}
}

func TestLoadIncludeDepth(t *testing.T) {
	dir := t.TempDir()
	writeTemp(t, dir, "config", "Include 0.conf\n")
	writeTemp(t, dir, "0.conf", "Include 1.conf\nHost h0\n")
	writeTemp(t, dir, "1.conf", "Include 2.conf\nHost h1\n")
	writeTemp(t, dir, "2.conf", "Host h2\n")

	loader := Loader{
		IncludeBase:     dir,
		MaxIncludeDepth: 2,
	}
	cfg, err := loader.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}

	got := aliases(cfg)
	slices.Sort(got)
	if want := []string{"h0", "h1"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
	if !hasWarning(cfg, "depth limit") {
		t.Fatalf("expected depth warning, got %v", cfg.Warnings)
	}
}

func TestLoadTildeInclude(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	writeTemp(t, home, "extra.conf", "Host tildehost\n")
	root := writeTemp(t, dir, "config", "Include ~/extra.conf\n")

	loader := Loader{
		HomeDir:     home,
		IncludeBase: dir,
	}
	cfg, err := loader.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := aliases(cfg), []string{"tildehost"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
}

func TestLoadHelper(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	root := writeTemp(t, dir, "config", "Host prog\n    User me\n")

	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := aliases(cfg), []string{"prog"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
}

func TestShortenPath(t *testing.T) {
	t.Setenv("HOME", "/home/tester")

	tests := []struct {
		in   string
		want string
	}{
		{
			in:   "/home/tester",
			want: "~",
		},
		{
			in:   "/home/tester/.ssh/config",
			want: "~/.ssh/config",
		},
		{
			in:   "/home/testering/.ssh/config",
			want: "/home/testering/.ssh/config",
		},
		{
			in:   "/etc/ssh/ssh_config",
			want: "/etc/ssh/ssh_config",
		},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := ShortenPath(tt.in); got != tt.want {
				t.Fatalf("ShortenPath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
