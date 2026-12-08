package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seagalputra/sshatlas/internal/sshconfig"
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

func TestHostItemPresentation(t *testing.T) {
	dir := t.TempDir()
	root := writeTemp(t, dir, "config", `Host prod
    HostName 1.2.3.4
    User deploy
    Port 2200
    IdentityFile ~/.ssh/id_ed25519
`)

	loader := sshconfig.Loader{
		IncludeBase: dir,
	}
	cfg, err := loader.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	item := hostItem{
		host: cfg.Hosts[0],
		cfg:  cfg,
	}

	if item.Title() != "prod" {
		t.Fatalf("title = %q", item.Title())
	}
	if desc := item.Description(); !strings.Contains(desc, "deploy@1.2.3.4:2200") {
		t.Fatalf("description = %q", desc)
	}
	for _, want := range []string{"prod", "1.2.3.4", "deploy", "2200", "id_ed25519"} {
		if !strings.Contains(item.FilterValue(), want) {
			t.Fatalf("filter value %q missing %q", item.FilterValue(), want)
		}
	}
}

func TestDescribeSSHResult(t *testing.T) {
	msg, isErr := describeSSHResult(sshFinishedMsg{
		alias: "prod",
	})
	if isErr {
		t.Fatal("clean exit should not be an error")
	}
	if !strings.Contains(msg, "disconnected from prod") {
		t.Fatalf("message = %q", msg)
	}
}
