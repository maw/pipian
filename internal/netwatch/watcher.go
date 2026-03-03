package netwatch

import (
	"context"
	"time"

	"github.com/charmbracelet/log"
	"github.com/maw/pipian/internal/systemd"
	"github.com/vishvananda/netlink"
)

const debounceInterval = 2 * time.Second

// Watch subscribes to netlink route and address changes and restarts
// all ppn tunnel units when the network changes. It blocks until ctx is cancelled.
func Watch(ctx context.Context) error {
	routeCh := make(chan netlink.RouteUpdate)
	addrCh := make(chan netlink.AddrUpdate)
	done := make(chan struct{})

	if err := netlink.RouteSubscribeWithOptions(routeCh, done, netlink.RouteSubscribeOptions{}); err != nil {
		return err
	}
	if err := netlink.AddrSubscribe(addrCh, done); err != nil {
		close(done)
		return err
	}

	log.Info("netwatch: watching for network changes")

	var timer *time.Timer
	resetTimer := func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(debounceInterval, func() {
			restartTunnels()
		})
	}

	for {
		select {
		case <-ctx.Done():
			close(done)
			if timer != nil {
				timer.Stop()
			}
			return ctx.Err()
		case update := <-routeCh:
			log.Info("netwatch: route change detected", "route", update)
			resetTimer()
		case update := <-addrCh:
			log.Info("netwatch: address change detected", "addr", update)
			resetTimer()
		}
	}
}

func restartTunnels() {
	units, err := systemd.ListTunnelUnits()
	if err != nil {
		log.Error("netwatch: failed to list tunnel units", "err", err)
		return
	}

	for _, unit := range units {
		log.Info("netwatch: restarting", "unit", unit)
		if err := systemd.Restart(unit); err != nil {
			log.Error("netwatch: failed to restart", "unit", unit, "err", err)
		}
	}
}
