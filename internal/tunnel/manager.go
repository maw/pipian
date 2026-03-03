package tunnel

import (
	"fmt"

	"github.com/maw/pipian/internal/config"
	"github.com/maw/pipian/internal/systemd"
)

// TunnelStatus combines config and live state for a tunnel.
type TunnelStatus struct {
	Tunnel config.Tunnel
	Active bool
	State  string // "active", "inactive", "failed", etc.
}

// Manager provides high-level tunnel operations.
type Manager struct {
	Config     *config.Config
	ConfigPath string
}

// NewManager creates a new Manager from the given config.
func NewManager(cfg *config.Config, configPath string) *Manager {
	return &Manager{Config: cfg, ConfigPath: configPath}
}

// Connect generates the systemd unit (if needed), installs it, and starts the tunnel.
func (m *Manager) Connect(name string) error {
	t := m.Config.FindTunnel(name)
	if t == nil {
		return fmt.Errorf("tunnel %q not found in config", name)
	}

	unitContent, err := systemd.GenerateUnit(t, &m.Config.Defaults)
	if err != nil {
		return fmt.Errorf("generating unit: %w", err)
	}

	unitName := systemd.UnitName(name)
	if err := systemd.Install(unitName, unitContent); err != nil {
		return fmt.Errorf("installing unit: %w", err)
	}

	if err := systemd.Enable(unitName); err != nil {
		return fmt.Errorf("enabling unit: %w", err)
	}

	if err := systemd.Start(unitName); err != nil {
		return fmt.Errorf("starting tunnel: %w", err)
	}

	return nil
}

// Disconnect stops the tunnel's systemd unit.
func (m *Manager) Disconnect(name string) error {
	t := m.Config.FindTunnel(name)
	if t == nil {
		return fmt.Errorf("tunnel %q not found in config", name)
	}

	unitName := systemd.UnitName(name)
	if err := systemd.Stop(unitName); err != nil {
		return fmt.Errorf("stopping tunnel: %w", err)
	}

	return nil
}

// Status returns the status of all configured tunnels.
func (m *Manager) Status() []TunnelStatus {
	statuses := make([]TunnelStatus, 0, len(m.Config.Tunnels))
	for _, t := range m.Config.Tunnels {
		unitName := systemd.UnitName(t.Name)
		state, _ := systemd.Status(unitName)
		statuses = append(statuses, TunnelStatus{
			Tunnel: t,
			Active: state == "active",
			State:  state,
		})
	}
	return statuses
}

// ConnectAll connects all configured tunnels.
func (m *Manager) ConnectAll() []error {
	var errs []error
	for _, t := range m.Config.Tunnels {
		if err := m.Connect(t.Name); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// DisconnectAll disconnects all configured tunnels.
func (m *Manager) DisconnectAll() []error {
	var errs []error
	for _, t := range m.Config.Tunnels {
		if err := m.Disconnect(t.Name); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// AddTunnel adds a tunnel to the config and saves it.
func (m *Manager) AddTunnel(t config.Tunnel) error {
	if m.Config.FindTunnel(t.Name) != nil {
		return fmt.Errorf("tunnel %q already exists", t.Name)
	}
	m.Config.Tunnels = append(m.Config.Tunnels, t)
	if err := m.Config.Validate(); err != nil {
		// Roll back
		m.Config.Tunnels = m.Config.Tunnels[:len(m.Config.Tunnels)-1]
		return err
	}
	return config.Save(m.ConfigPath, m.Config)
}

// UpdateTunnel replaces an existing tunnel in the config and saves it.
func (m *Manager) UpdateTunnel(t config.Tunnel) error {
	for i := range m.Config.Tunnels {
		if m.Config.Tunnels[i].Name == t.Name {
			m.Config.Tunnels[i] = t
			if err := m.Config.Validate(); err != nil {
				return err
			}
			return config.Save(m.ConfigPath, m.Config)
		}
	}
	return fmt.Errorf("tunnel %q not found", t.Name)
}
