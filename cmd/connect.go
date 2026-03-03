package cmd

import (
	"fmt"

	"github.com/maw/pipian/internal/config"
	"github.com/maw/pipian/internal/tunnel"
	"github.com/spf13/cobra"
)

var connectCmd = &cobra.Command{
	Use:   "connect <name>",
	Short: "Connect a tunnel",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(configPath)
		if err != nil {
			return err
		}
		mgr := tunnel.NewManager(cfg, configPath)
		name := args[0]
		if err := mgr.Connect(name); err != nil {
			return err
		}
		fmt.Printf("Connected: %s\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(connectCmd)
}
