package config

import (
	"log"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration
type Config struct {
	Devices  DevicesConfig  `yaml:"devices"`
	Scenario ScenarioConfig `yaml:"scenario"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// DevicesConfig defines device fleet settings
type DevicesConfig struct {
	ListenPort     int `yaml:"listen_port"`
	MaxConnections int `yaml:"max_connections"`
	MaxRecords     int `yaml:"max_records"`

	// SharedQueue reproduces the real Accura3700: one event queue per IP,
	// shared by every TCP connection. Set false only to reproduce the old
	// per-connection behaviour for comparison.
	SharedQueue bool `yaml:"shared_queue"`
}

// SlotConfig is one (MODULE_ID, CHANNEL) pair the generator may emit.
// Keep these aligned with the collector's equipment mapping so events actually map.
type SlotConfig struct {
	Module  uint16 `yaml:"module"`
	Channel uint16 `yaml:"channel"`
}

// ScenarioConfig defines auto-event generation settings
type ScenarioConfig struct {
	Enabled      bool `yaml:"enabled"`
	IntervalMs   int  `yaml:"interval_ms"`
	InitialCount int  `yaml:"initial_count"`

	// DeviceIP is the address this simulator pretends to be.
	// The real device reports its own 3rd/4th octets in Device Info 1/2.
	DeviceIP string `yaml:"device_ip"`

	// Slots restricts generated events to known (module, channel) pairs.
	// Empty means random, which will not match any 기준정보.
	Slots []SlotConfig `yaml:"slots"`

	// SameTimestampGroup emits N events sharing one timestamp on each tick,
	// which exercises the EVENT_SEQ increment rule. 1 = one event per tick.
	SameTimestampGroup int `yaml:"same_timestamp_group"`
}

// LoggingConfig defines log level
type LoggingConfig struct {
	Level string `yaml:"level"`
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		Devices: DevicesConfig{
			ListenPort:     10502,
			MaxConnections: 100,
			MaxRecords:     100,
			SharedQueue:    true,
		},
		Scenario: ScenarioConfig{
			Enabled:            true,
			IntervalMs:         5000,
			InitialCount:       10,
			DeviceIP:           "192.168.1.1",
			SameTimestampGroup: 1,
		},
		Logging: LoggingConfig{
			Level: "info",
		},
	}
}

// DeviceInfo returns the 3rd and 4th octets of the configured device IP,
// matching what the real Accura3700 reports in registers 62307/62308.
func (s ScenarioConfig) DeviceInfo() (uint16, uint16) {
	var a, b, c, d int
	if n, err := parseIPv4(s.DeviceIP, &a, &b, &c, &d); err != nil || n != 4 {
		return 0, 0
	}
	return uint16(c), uint16(d)
}

// ResolveConfigPath finds config file next to the executable
func ResolveConfigPath(name string) string {
	// 1. Check if the file exists as-is (CWD-relative or absolute)
	if _, err := os.Stat(name); err == nil {
		abs, _ := filepath.Abs(name)
		return abs
	}

	// 2. Check next to the executable
	exe, err := os.Executable()
	if err == nil {
		p := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return name
}

// Load reads config from YAML file, falling back to defaults
func Load(path string) (Config, error) {
	cfg := DefaultConfig()

	resolved := ResolveConfigPath(path)
	log.Printf("[CONFIG] Loading from: %s", resolved)

	data, err := os.ReadFile(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[CONFIG] WARNING: %s not found, using defaults", resolved)
			return cfg, nil
		}
		return cfg, err
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	if cfg.Scenario.SameTimestampGroup < 1 {
		cfg.Scenario.SameTimestampGroup = 1
	}
	if len(cfg.Scenario.Slots) == 0 {
		log.Printf("[CONFIG] WARNING: scenario.slots is empty; events will use random module/channel and will not match 기준정보")
	}

	log.Printf("[CONFIG] Loaded successfully")
	return cfg, nil
}
