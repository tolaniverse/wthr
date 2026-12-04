// Package config loads and saves the user's wthr preferences.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"

	"github.com/BurntSushi/toml"

	"github.com/tolaniverse/wthr/internal/weather"
)

// Config is the on-disk preferences file.
type Config struct {
	City         string `toml:"city,omitempty"`
	Unit         string `toml:"unit,omitempty"`
	Experimental bool   `toml:"experimental,omitempty"`
}

// Path returns the config file location:
// $WTHR_CONFIG, else $XDG_CONFIG_HOME/wthr/config.toml, else
// %AppData%\wthr\config.toml on Windows and ~/.config/wthr/config.toml elsewhere.
func Path(getenv func(string) string) (string, error) {
	if p := getenv("WTHR_CONFIG"); p != "" {
		return p, nil
	}
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "wthr", "config.toml"), nil
	}
	if runtime.GOOS == "windows" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("find config dir: %w", err)
		}
		return filepath.Join(dir, "wthr", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home dir: %w", err)
	}
	return filepath.Join(home, ".config", "wthr", "config.toml"), nil
}

// Load reads the config at path. A missing file is not an error.
func Load(path string) (Config, error) {
	var c Config
	_, err := toml.DecodeFile(path, &c)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	if c.Unit != "" {
		if _, err := weather.ParseUnit(c.Unit); err != nil {
			return Config{}, fmt.Errorf("config %s: %w", path, err)
		}
	}
	return c, nil
}

// Save writes c to path atomically, creating parent directories.
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if err := toml.NewEncoder(tmp).Encode(c); err != nil {
		tmp.Close()
		return fmt.Errorf("encode config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// Keys lists the settable keys.
func Keys() []string {
	keys := []string{"city", "unit", "experimental"}
	sort.Strings(keys)
	return keys
}

var errUnknownKey = errors.New("unknown config key")

// Get returns the value of key as a string.
func (c Config) Get(key string) (string, error) {
	switch key {
	case "city":
		return c.City, nil
	case "unit":
		return c.Unit, nil
	case "experimental":
		return strconv.FormatBool(c.Experimental), nil
	}
	return "", fmt.Errorf("%w %q (valid: %v)", errUnknownKey, key, Keys())
}

// Set validates and stores value under key.
func (c *Config) Set(key, value string) error {
	switch key {
	case "city":
		c.City = value
	case "unit":
		u, err := weather.ParseUnit(value)
		if err != nil {
			return err
		}
		c.Unit = u.String()
	case "experimental":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("experimental must be true or false, got %q", value)
		}
		c.Experimental = b
	default:
		return fmt.Errorf("%w %q (valid: %v)", errUnknownKey, key, Keys())
	}
	return nil
}
