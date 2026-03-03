# ppn — SSH Tunnel Manager

## Overview
ppn is a TUI-based SSH tunnel manager. Tunnels are managed via systemd user units
so they persist after ppn exits and auto-restart on failure. A netlink watcher service
detects network changes and bounces tunnels for fast reconnection.

## Architecture
- **Config**: TOML file at `~/.config/ppn/config.toml`
- **Systemd**: User units at `~/.config/systemd/user/ppn-tunnel-<name>.service`
- **TUI**: Bubbletea-based, stateless (reads config + queries systemd on start)
- **Netlink watcher**: Separate service, not part of the TUI

## Directory Layout
```
main.go                    Entry point
cmd/
  root.go                  Root command (no args = launch TUI)
  connect.go               ppn connect <name>
  disconnect.go            ppn disconnect <name>
  watch.go                 ppn watch (netlink watcher)
internal/
  config/config.go         TOML config structs + load/save
  systemd/unit.go          Generate/install/remove systemd user units
  tunnel/manager.go        High-level tunnel operations
  netwatch/watcher.go      Netlink route/addr subscription
  ui/                      Bubbletea TUI (model, list, keys, form, styles)
```

## Build
```
go build -o ppn .
```

## Key Design Decisions
- SSH options via `-o` flags — ppn never touches `~/.ssh/config`
- systemd user units — no PID files, no control sockets
- TUI is stateless — reads config + queries systemd every time
- Netlink watcher is a separate process/service

## Dependencies
- bubbletea, bubbles, lipgloss, log (Charm stack for TUI)
- cobra (CLI framework)
- BurntSushi/toml (config)
- vishvananda/netlink (network change detection)
