package cmd

import (
	"fmt"

	"github.com/maw/pipian/internal/config"
	"github.com/maw/pipian/internal/tunnel"
	"github.com/spf13/cobra"
)

var disconnectCmd = &cobra.Command{
	Use:   "disconnect <name>",
	Short: "Disconnect a tunnel",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(configPath)
		if err != nil {
			return err
		}
		mgr := tunnel.NewManager(cfg, configPath)
		name := args[0]
		if err := mgr.Disconnect(name); err != nil {
			return err
		}
		fmt.Printf("Disconnected: %s\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(disconnectCmd)
}
