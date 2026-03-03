package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/maw/pipian/internal/config"
	"github.com/maw/pipian/internal/tunnel"
	"github.com/maw/pipian/internal/ui"
	"github.com/spf13/cobra"
)

var configPath string

var rootCmd = &cobra.Command{
	Use:   "ppn",
	Short: "SSH tunnel manager",
	Long:  "ppn is a TUI-based SSH tunnel manager using systemd user units.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(configPath)
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		mgr := tunnel.NewManager(cfg, configPath)
		m := ui.New(mgr)
		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "C", "", "config file path (default: ~/.config/ppn/config.toml)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
