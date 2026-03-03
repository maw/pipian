package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Forward describes a single port forward (-L flag).
type Forward struct {
	LocalPort  int    `toml:"local_port"`
	RemoteHost string `toml:"remote_host"`
	RemotePort int    `toml:"remote_port"`
}

// Tunnel describes a single SSH tunnel.
// For simple tunnels, use the flat fields (LocalPort, RemoteHost, RemotePort).
// For multi-forward tunnels, use Forwards.
type Tunnel struct {
	Name       string    `toml:"name"`
	Host       string    `toml:"host"`
	User       string    `toml:"user"`
	Port       int       `toml:"port,omitempty"`
	LocalPort  int       `toml:"local_port,omitempty"`
	RemoteHost string    `toml:"remote_host,omitempty"`
	RemotePort int       `toml:"remote_port,omitempty"`
	Forwards   []Forward `toml:"forward,omitempty"`
	Tags       []string  `toml:"tags,omitempty"`
}

// ResolvedForwards returns the list of forwards for this tunnel.
// If Forwards is set, it takes precedence. Otherwise, the flat fields are used.
func (t *Tunnel) ResolvedForwards() []Forward {
	if len(t.Forwards) > 0 {
		return t.Forwards
	}
	if t.LocalPort != 0 && t.RemoteHost != "" && t.RemotePort != 0 {
		return []Forward{{
			LocalPort:  t.LocalPort,
			RemoteHost: t.RemoteHost,
			RemotePort: t.RemotePort,
		}}
	}
	return nil
}

// SSHPort returns the SSH port, defaulting to 22.
func (t *Tunnel) SSHPort() int {
	if t.Port != 0 {
		return t.Port
	}
	return 22
}

// Defaults holds default SSH options applied to all tunnels.
type Defaults struct {
	ServerAliveInterval int `toml:"server_alive_interval,omitempty"`
	ServerAliveCountMax int `toml:"server_alive_count_max,omitempty"`
	ConnectTimeout      int `toml:"connect_timeout,omitempty"`
}

// Config is the top-level configuration.
type Config struct {
	Defaults Defaults `toml:"defaults"`
	Tunnels  []Tunnel `toml:"tunnel"`
}

// ConfigDir returns the ppn config directory.
func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "ppn")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "ppn")
}

// DefaultPath returns the default config file path.
func DefaultPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

// Load reads and parses the config file. If path is empty, uses DefaultPath().
func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultPath()
	}
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	// Apply defaults
	if cfg.Defaults.ServerAliveInterval == 0 {
		cfg.Defaults.ServerAliveInterval = 15
	}
	if cfg.Defaults.ServerAliveCountMax == 0 {
		cfg.Defaults.ServerAliveCountMax = 3
	}
	if cfg.Defaults.ConnectTimeout == 0 {
		cfg.Defaults.ConnectTimeout = 10
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes the config to a TOML file. If path is empty, uses DefaultPath().
func Save(path string, cfg *Config) error {
	if path == "" {
		path = DefaultPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating config file: %w", err)
	}
	defer f.Close()
	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	return nil
}

// Validate checks the config for errors.
func (c *Config) Validate() error {
	names := make(map[string]bool)
	for i, t := range c.Tunnels {
		if t.Name == "" {
			return fmt.Errorf("tunnel %d: name is required", i)
		}
		if names[t.Name] {
			return fmt.Errorf("tunnel %q: duplicate name", t.Name)
		}
		names[t.Name] = true
		if t.Host == "" {
			return fmt.Errorf("tunnel %q: host is required", t.Name)
		}
		if t.User == "" {
			return fmt.Errorf("tunnel %q: user is required", t.Name)
		}
		fwds := t.ResolvedForwards()
		if len(fwds) == 0 {
			return fmt.Errorf("tunnel %q: at least one forward is required", t.Name)
		}
		for j, f := range fwds {
			if err := validateForward(t.Name, j, f); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateForward(tunnelName string, idx int, f Forward) error {
	var errs []error
	if f.LocalPort < 1 || f.LocalPort > 65535 {
		errs = append(errs, fmt.Errorf("local_port %d out of range", f.LocalPort))
	}
	if f.RemoteHost == "" {
		errs = append(errs, fmt.Errorf("remote_host is required"))
	}
	if f.RemotePort < 1 || f.RemotePort > 65535 {
		errs = append(errs, fmt.Errorf("remote_port %d out of range", f.RemotePort))
	}
	if len(errs) > 0 {
		return fmt.Errorf("tunnel %q forward %d: %w", tunnelName, idx, errors.Join(errs...))
	}
	return nil
}

// FindTunnel returns a pointer to the tunnel with the given name, or nil.
func (c *Config) FindTunnel(name string) *Tunnel {
	for i := range c.Tunnels {
		if c.Tunnels[i].Name == name {
			return &c.Tunnels[i]
		}
	}
	return nil
}
