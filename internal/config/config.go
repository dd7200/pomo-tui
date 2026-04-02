package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	FocusMinutes      int  `json:"focus_minutes"`
	BreakMinutes      int  `json:"break_minutes"`
	LongBreakMinutes  int  `json:"long_break_minutes"`
	CyclesBeforeLong  int  `json:"cycles_before_long_break"`
	NotifyEnabled     bool `json:"notify_enabled"`
}

func Default() Config {
	return Config{
		FocusMinutes:     25,
		BreakMinutes:     5,
		LongBreakMinutes: 15,
		CyclesBeforeLong: 4,
		NotifyEnabled:    true,
	}
}

func configPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "pomo-tui", "config.json"), nil
}

func Load() Config {
	path, err := configPath()
	if err != nil {
		return Default()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Default()
	}
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default()
	}
	return cfg
}

func (c Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
