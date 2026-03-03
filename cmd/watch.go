package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/maw/pipian/internal/netwatch"
	"github.com/maw/pipian/internal/systemd"
	"github.com/spf13/cobra"
)

var watchInstall bool

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch for network changes and restart tunnels",
	Long:  "Monitors netlink route and address changes, then restarts all ppn tunnel units. Intended to run as a systemd user service.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if watchInstall {
			return installWatcherUnit()
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sig
			cancel()
		}()

		return netwatch.Watch(ctx)
	},
}

func init() {
	watchCmd.Flags().BoolVar(&watchInstall, "install", false, "install the netwatch systemd user service")
	rootCmd.AddCommand(watchCmd)
}

func installWatcherUnit() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("finding executable path: %w", err)
	}

	content, err := systemd.GenerateWatcherUnit(exe)
	if err != nil {
		return err
	}

	if err := systemd.Install(systemd.WatcherUnitName, content); err != nil {
		return err
	}
	if err := systemd.Enable(systemd.WatcherUnitName); err != nil {
		return err
	}
	if err := systemd.Start(systemd.WatcherUnitName); err != nil {
		return err
	}

	fmt.Println("Installed and started ppn-netwatch.service")
	return nil
}
