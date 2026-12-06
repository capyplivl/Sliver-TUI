package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/capy/sliver-tui/internal/client"
	"github.com/capy/sliver-tui/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var configPath string
	defaultCfg := filepath.Join(os.Getenv("HOME"), ".sliver-client", "configs")
	flag.StringVar(&configPath, "config", "", "path to a Sliver operator config (.cfg)")
	flag.Parse()

	if configPath == "" {
		configPath = firstConfig(defaultCfg)
	}
	if configPath == "" {
		fmt.Fprintln(os.Stderr, "no operator config found; pass -config <file.cfg>")
		os.Exit(1)
	}

	c, err := client.Connect(configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	defer c.Close()

	p := tea.NewProgram(tui.New(c), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tui:", err)
		os.Exit(1)
	}
}

func firstConfig(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".cfg" {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}
