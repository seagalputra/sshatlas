package ssh

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	// #nosec G304 -- test helper reads files created under t.TempDir.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestStoreCreate(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "config")
	store := NewStore(root)

	err := store.Create(HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
		User:     "deploy",
		Port:     "4989",
	})
	if err != nil {
		t.Fatal(err)
	}

	want := "Host prod\n    HostName 1.2.3.4\n    User deploy\n    Port 4989\n"
	if got := readFile(t, root); got != want {
		t.Fatalf("config = %q, want %q", got, want)
	}

	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	h := cfg.Host("prod")
	if h == nil {
		t.Fatal("prod not loaded")
	}
	if h.Source != root {
		t.Fatalf("source = %q, want %q", h.Source, root)
	}
	info, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o600); got != want {
		t.Fatalf("mode = %v, want %v", got, want)
	}

	if err := store.Create(HostInput{
		Alias:    "other",
		HostName: "5.6.7.8",
	}); err != nil {
		t.Fatal(err)
	}
	data := readFile(t, root)
	if !strings.Contains(data, "Port 4989\n\nHost other\n") {
		t.Fatalf("hosts not separated by a blank line:\n%s", data)
	}
}

func TestStoreCreateDuplicate(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host prod\n    User deploy\n")
	store := NewStore(root)

	err := store.Create(HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
	})
	if !errors.Is(err, ErrDuplicateAlias) {
		t.Fatalf("error = %v, want ErrDuplicateAlias", err)
	}
}

func TestStoreCreateDuplicateAcrossInclude(t *testing.T) {
	dir := t.TempDir()
	writeTemp(t, dir, "config", "Include extra.conf\n")
	writeTemp(t, dir, "extra.conf", "Host prod\n    User deploy\n")
	store := NewStore(filepath.Join(dir, "config"))
	store.loader = Loader{
		IncludeBase: dir,
	}

	err := store.Create(HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
	})
	if !errors.Is(err, ErrDuplicateAlias) {
		t.Fatalf("error = %v, want ErrDuplicateAlias", err)
	}
}

func TestStoreUpdatePreservesUnknownOptionsAndComments(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `# top
Host prod
    # keep this
    HostName 1.2.3.4
    User deploy
    ProxyJump bastion
    Port 22

Host other
    User root
`)
	store := NewStore(root)

	err := store.Update("prod", HostInput{
		Alias:    "prod",
		HostName: "10.0.0.1",
		User:     "alice",
		Port:     "2200",
	})
	if err != nil {
		t.Fatal(err)
	}

	data := readFile(t, root)
	for _, want := range []string{
		"# top\n",
		"    # keep this\n",
		"    HostName 10.0.0.1\n",
		"    User alice\n",
		"    ProxyJump bastion\n",
		"    Port 2200\n",
		"Host other\n    User root\n",
	} {
		if !strings.Contains(data, want) {
			t.Fatalf("config missing %q:\n%s", want, data)
		}
	}
}

func TestStoreUpdateRenamesAlias(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host prod\n    HostName 1.2.3.4\n")
	store := NewStore(root)

	err := store.Update("prod", HostInput{
		Alias:    "production",
		HostName: "1.2.3.4",
	})
	if err != nil {
		t.Fatal(err)
	}

	if got, want := readFile(t, root), "Host production\n    HostName 1.2.3.4\n"; got != want {
		t.Fatalf("config = %q, want %q", got, want)
	}

	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := aliases(cfg), []string{"production"}; !slices.Equal(got, want) {
		t.Fatalf("aliases = %v, want %v", got, want)
	}
}

func TestStoreUpdateRejectsDuplicateRename(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host a\n    User one\nHost b\n    User two\n")
	store := NewStore(root)

	err := store.Update("a", HostInput{
		Alias:    "b",
		HostName: "1.2.3.4",
	})
	if !errors.Is(err, ErrDuplicateAlias) {
		t.Fatalf("error = %v, want ErrDuplicateAlias", err)
	}
}

func TestStoreUpdateRemovesClearedOptions(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host prod\n    HostName 1.2.3.4\n    User deploy\n    Port 2200\n")
	store := NewStore(root)

	err := store.Update("prod", HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
	})
	if err != nil {
		t.Fatal(err)
	}

	want := "Host prod\n    HostName 1.2.3.4\n"
	if got := readFile(t, root); got != want {
		t.Fatalf("config = %q, want %q", got, want)
	}
}

func TestStoreUpdateEqualsHeaderSyntax(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host=prod\n    User deploy\n")
	store := NewStore(root)

	err := store.Update("prod", HostInput{
		Alias:    "production",
		HostName: "1.2.3.4",
		User:     "deploy",
	})
	if err != nil {
		t.Fatal(err)
	}

	data := readFile(t, root)
	if !strings.Contains(data, "Host production\n") {
		t.Fatalf("header was not renamed:\n%s", data)
	}
	if !strings.Contains(data, "HostName 1.2.3.4\n") {
		t.Fatalf("hostname was not added:\n%s", data)
	}
}

func TestStoreUpdateMissingHost(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host prod\n")
	store := NewStore(root)

	err := store.Update("missing", HostInput{
		Alias:    "missing",
		HostName: "1.2.3.4",
	})
	if !errors.Is(err, ErrHostNotFound) {
		t.Fatalf("error = %v, want ErrHostNotFound", err)
	}
}

func TestStoreDeleteSingleBlock(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `Host prod
    HostName 1.2.3.4

Host other
    User root
`)
	store := NewStore(root)

	if err := store.Delete("prod"); err != nil {
		t.Fatal(err)
	}

	want := "Host other\n    User root\n"
	if got := readFile(t, root); got != want {
		t.Fatalf("config = %q, want %q", got, want)
	}
}

func TestStoreDeleteSharedPattern(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host alpha beta\n    HostName 1.1.1.1\n")
	store := NewStore(root)

	if err := store.Delete("alpha"); err != nil {
		t.Fatal(err)
	}
	if got, want := readFile(t, root), "Host beta\n    HostName 1.1.1.1\n"; got != want {
		t.Fatalf("config = %q, want %q", got, want)
	}

	if err := store.Delete("beta"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root); got != "" {
		t.Fatalf("config = %q, want empty", got)
	}
}

func TestStoreUpdateIncludedHost(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Include extra.conf\nHost root\n    User me\n")
	extra := writeTemp(t, dir, "extra.conf", "Host prod\n    HostName 1.2.3.4\n")
	store := NewStore(root)
	store.loader = Loader{
		IncludeBase: dir,
	}

	err := store.Update("prod", HostInput{
		Alias:    "prod",
		HostName: "10.0.0.1",
		User:     "deploy",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, extra); !strings.Contains(got, "HostName 10.0.0.1") {
		t.Fatalf("included config was not updated: %q", got)
	}
	if got := readFile(t, root); strings.Contains(got, "10.0.0.1") {
		t.Fatalf("root config was updated instead: %q", got)
	}
}

func TestStoreDeleteIncludedHost(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Include extra.conf\nHost root\n    User me\n")
	extra := writeTemp(t, dir, "extra.conf", "Host prod\n    User deploy\n")
	store := NewStore(root)
	store.loader = Loader{
		IncludeBase: dir,
	}

	if err := store.Delete("prod"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, extra); got != "" {
		t.Fatalf("included config = %q, want empty", got)
	}
	if got := readFile(t, root); !strings.Contains(got, "Host root") {
		t.Fatalf("root config changed: %q", got)
	}
}

func TestStoreUpdatePreservesCRLF(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", "Host prod\r\n    User deploy\r\n")
	store := NewStore(root)

	err := store.Update("prod", HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
		User:     "deploy",
		Port:     "2200",
	})
	if err != nil {
		t.Fatal(err)
	}

	// #nosec G304 -- test reads the config it wrote under t.TempDir.
	data, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("\r\n")) {
		t.Fatal("CRLF line endings were not preserved")
	}
	if bytes.Contains(bytes.ReplaceAll(data, []byte("\r\n"), nil), []byte("\n")) {
		t.Fatal("config contains bare LF line endings")
	}
}

func TestStoreUpdatePreservesModeAndSymlink(t *testing.T) {
	dir := t.TempDir()
	target := writeTemp(t, dir, "target", "Host prod\n    User deploy\n")
	// #nosec G302 -- the test needs a non-default mode to verify preservation.
	if err := os.Chmod(target, 0o640); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	store := NewStore(link)
	err := store.Update("prod", HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
		User:     "deploy",
	})
	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("config symlink was replaced")
	}
	info, err = os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o640); got != want {
		t.Fatalf("mode = %v, want %v", got, want)
	}
	if got := readFile(t, target); !strings.Contains(got, "HostName 1.2.3.4") {
		t.Fatalf("target was not updated: %q", got)
	}
}

func TestStoreCreateMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(filepath.Join(dir, "missing", "config"))

	err := store.Create(HostInput{
		Alias:    "prod",
		HostName: "1.2.3.4",
	})
	if err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "plain",
			value: "deploy",
			want:  "deploy",
		},
		{
			name:  "space",
			value: "deploy user",
			want:  `"deploy user"`,
		},
		{
			name:  "hash",
			value: "value#1",
			want:  `"value#1"`,
		},
		{
			name:  "path",
			value: "~/.ssh/id_ed25519",
			want:  "~/.ssh/id_ed25519",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatValue(tt.value); got != tt.want {
				t.Fatalf("formatValue(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
