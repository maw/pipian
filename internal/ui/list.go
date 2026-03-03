package ui

import (
	"fmt"
	"strings"

	"github.com/maw/pipian/internal/tunnel"
)

// tunnelItem implements list.Item for the bubbles list.
type tunnelItem struct {
	status tunnel.TunnelStatus
}

func (i tunnelItem) Title() string {
	return fmt.Sprintf("%s %s", statusIndicator(i.status.State), i.status.Tunnel.Name)
}

func (i tunnelItem) Description() string {
	fwds := i.status.Tunnel.ResolvedForwards()
	if len(fwds) == 0 {
		return "no forwards configured"
	}
	if len(fwds) == 1 {
		f := fwds[0]
		return fmt.Sprintf(":%d → %s:%d", f.LocalPort, f.RemoteHost, f.RemotePort)
	}
	parts := make([]string, len(fwds))
	for j, f := range fwds {
		parts[j] = fmt.Sprintf(":%d→%s:%d", f.LocalPort, f.RemoteHost, f.RemotePort)
	}
	return strings.Join(parts, "  ")
}

func (i tunnelItem) FilterValue() string {
	return i.status.Tunnel.Name
}
