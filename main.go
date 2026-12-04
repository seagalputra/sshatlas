package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
)

var version = "dev"

func main() {
	var cfgPath string
	flag.StringVar(&cfgPath, "config", "", "path to ssh_config (default: ~/.ssh/config)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("sshatlas", version)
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

	p := tea.NewProgram(newModel(abs))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "sshatlas:", err)
		os.Exit(1)
	}
}
