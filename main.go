// Command sshatlas is a TUI atlas for your SSH config.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
	"github.com/seagalputra/sshatlas/internal/tui"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = ""

// versionString falls back to module build info so binaries installed with
// "go install" report their release instead of "dev".
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		v := info.Main.Version
		if v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}

func main() {
	var cfgPath string
	flag.StringVar(&cfgPath, "config", "", "path to ssh_config (default: ~/.ssh/config)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("sshatlas", versionString())
		return
	}

	if cfgPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "sshatlas: cannot find home directory:", err)
			os.Exit(1)
		}
		cfgPath = filepath.Join(home, ".ssh", "config")
	}

	abs, err := filepath.Abs(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sshatlas:", err)
		os.Exit(1)
	}

	store := ssh.NewStore(abs)
	p := tea.NewProgram(tui.New(store, abs))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "sshatlas:", err)
		os.Exit(1)
	}
}
