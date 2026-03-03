package systemd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/maw/pipian/internal/config"
)

const unitTemplate = `[Unit]
Description=ppn SSH tunnel: {{.Name}}
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart={{.ExecStart}}
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
`

const watcherUnitTemplate = `[Unit]
Description=ppn network watcher
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart={{.ExecStart}}
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
`

// UnitName returns the systemd unit name for a tunnel.
func UnitName(tunnelName string) string {
	return fmt.Sprintf("ppn-tunnel-%s.service", tunnelName)
}

// WatcherUnitName is the systemd unit name for the netlink watcher.
const WatcherUnitName = "ppn-netwatch.service"

// unitDir returns the systemd user unit directory.
func unitDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "systemd", "user")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "systemd", "user")
}

// GenerateUnit produces the systemd unit file content for a tunnel.
func GenerateUnit(tunnel *config.Tunnel, defaults *config.Defaults) (string, error) {
	args := []string{
		"/usr/bin/ssh", "-N",
		"-o", fmt.Sprintf("ServerAliveInterval=%d", defaults.ServerAliveInterval),
		"-o", fmt.Sprintf("ServerAliveCountMax=%d", defaults.ServerAliveCountMax),
		"-o", fmt.Sprintf("ConnectTimeout=%d", defaults.ConnectTimeout),
		"-o", "ExitOnForwardFailure=yes",
	}

	if tunnel.SSHPort() != 22 {
		args = append(args, "-p", fmt.Sprintf("%d", tunnel.SSHPort()))
	}

	for _, f := range tunnel.ResolvedForwards() {
		args = append(args, "-L", fmt.Sprintf("%d:%s:%d", f.LocalPort, f.RemoteHost, f.RemotePort))
	}

	args = append(args, fmt.Sprintf("%s@%s", tunnel.User, tunnel.Host))

	tmpl, err := template.New("unit").Parse(unitTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, struct {
		Name      string
		ExecStart string
	}{
		Name:      tunnel.Name,
		ExecStart: strings.Join(args, " "),
	})
	return buf.String(), err
}

// GenerateWatcherUnit produces the systemd unit file content for the netlink watcher.
func GenerateWatcherUnit(ppnBinary string) (string, error) {
	tmpl, err := template.New("watcher").Parse(watcherUnitTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, struct {
		ExecStart string
	}{
		ExecStart: ppnBinary + " watch",
	})
	return buf.String(), err
}

// Install writes a unit file and reloads systemd.
func Install(name, content string) error {
	dir := unitDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating unit dir: %w", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing unit file: %w", err)
	}
	return daemonReload()
}

// Remove stops, disables, deletes a unit file, and reloads.
func Remove(name string) error {
	_ = Stop(name)
	_ = systemctl("disable", name)
	path := filepath.Join(unitDir(), name)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing unit file: %w", err)
	}
	return daemonReload()
}

// Start starts a systemd user unit.
func Start(name string) error {
	return systemctl("start", name)
}

// Stop stops a systemd user unit.
func Stop(name string) error {
	return systemctl("stop", name)
}

// Restart restarts a systemd user unit.
func Restart(name string) error {
	return systemctl("restart", name)
}

// Enable enables a systemd user unit.
func Enable(name string) error {
	return systemctl("enable", name)
}

// Status returns the active state of a systemd user unit.
func Status(name string) (string, error) {
	out, err := exec.Command("systemctl", "--user", "is-active", name).Output()
	state := strings.TrimSpace(string(out))
	if state == "" {
		state = "unknown"
	}
	// is-active returns non-zero for inactive/failed, which is not an error for us
	if err != nil && state != "" {
		return state, nil
	}
	return state, err
}

// ListTunnelUnits returns the names of all ppn-tunnel-* units.
func ListTunnelUnits() ([]string, error) {
	out, err := exec.Command("systemctl", "--user", "list-unit-files", "--no-legend", "ppn-tunnel-*.service").Output()
	if err != nil {
		// No units found is not an error
		return nil, nil
	}
	var units []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 {
			units = append(units, fields[0])
		}
	}
	return units, nil
}

// UnitExists checks if a unit file exists on disk.
func UnitExists(name string) bool {
	path := filepath.Join(unitDir(), name)
	_, err := os.Stat(path)
	return err == nil
}

func daemonReload() error {
	return systemctl("daemon-reload")
}

func systemctl(args ...string) error {
	cmd := exec.Command("systemctl", append([]string{"--user"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl --user %s: %s: %w", strings.Join(args, " "), strings.TrimSpace(string(out)), err)
	}
	return nil
}
