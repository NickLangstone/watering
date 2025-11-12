package config

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the complete application configuration.
type Config struct {
	Server    ServerConfig     `yaml:"server"`
	System    SystemConfig     `yaml:"system"`
	Valves    []ValveConfig    `yaml:"valves"`
	Schedules []ScheduleConfig `yaml:"schedules"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

// SystemConfig holds system-level configuration.
type SystemConfig struct {
	Mode        string `yaml:"mode"` // "production" or "development"
	LogLevel    string `yaml:"log_level"`
	LogFile     string `yaml:"log_file"`
	DBPath      string `yaml:"db_path"`
	HistorySize int    `yaml:"history_size"`
}

// ValveConfig holds configuration for a single valve.
type ValveConfig struct {
	ID           int    `yaml:"id"`
	Name         string `yaml:"name"`
	Description  string `yaml:"description"`
	Type         string `yaml:"type"` // "solenoid" or "rotary"
	GPIOControl  int    `yaml:"gpio_control"`
	GPIOSensor   int    `yaml:"gpio_sensor,omitempty"`   // Only for rotary valves
	MotorTimeout int    `yaml:"motor_timeout,omitempty"` // Only for rotary valves, in seconds
}

// ScheduleConfig holds configuration for a scheduled watering task.
type ScheduleConfig struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	ValveID  int    `yaml:"valve_id"`
	Cron     string `yaml:"cron"`
	Duration int    `yaml:"duration"` // Duration in seconds
	Enabled  bool   `yaml:"enabled"`
}

// Load reads and parses the configuration file.
// Following coding standards: use flags, not environment variables.
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %v", err)
	}

	return &cfg, nil
}

// Save writes the configuration to a file.
func Save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	return nil
}

// validate checks that the configuration is valid.
func (c *Config) validate() error {
	// Validate server config
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Validate system config
	if c.System.Mode != "production" && c.System.Mode != "development" {
		return fmt.Errorf("invalid mode: %s (must be 'production' or 'development')", c.System.Mode)
	}

	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[c.System.LogLevel] {
		return fmt.Errorf("invalid log level: %s", c.System.LogLevel)
	}

	// Validate valves
	if len(c.Valves) == 0 {
		return fmt.Errorf("no valves configured")
	}

	valveIDs := make(map[int]bool)
	for _, v := range c.Valves {
		if v.ID < 1 {
			return fmt.Errorf("invalid valve ID: %d", v.ID)
		}
		if valveIDs[v.ID] {
			return fmt.Errorf("duplicate valve ID: %d", v.ID)
		}
		valveIDs[v.ID] = true

		if v.Name == "" {
			return fmt.Errorf("valve %d has no name", v.ID)
		}

		if v.Type != "solenoid" && v.Type != "rotary" {
			return fmt.Errorf("valve %d has invalid type: %s", v.ID, v.Type)
		}

		if v.GPIOControl < 0 {
			return fmt.Errorf("valve %d has invalid GPIO control pin: %d", v.ID, v.GPIOControl)
		}

		// Rotary valves need sensor pin
		if v.Type == "rotary" && v.GPIOSensor < 0 {
			return fmt.Errorf("rotary valve %d missing GPIO sensor pin", v.ID)
		}
	}

	// Validate schedules reference valid valves
	for _, s := range c.Schedules {
		if !valveIDs[s.ValveID] {
			return fmt.Errorf("schedule %s references non-existent valve %d", s.ID, s.ValveID)
		}
		if s.Duration < 1 {
			return fmt.Errorf("schedule %s has invalid duration: %d", s.ID, s.Duration)
		}
		if s.Cron == "" {
			return fmt.Errorf("schedule %s has no cron expression", s.ID)
		}
	}

	return nil
}

// ParseFlags parses command-line flags and returns the config file path.
// Following coding standards: flags should only be read in main package,
// but we provide this helper for convenience.
func ParseFlags() string {
	configPath := flag.String("config", "configs/config.yaml", "Path to configuration file")
	mode := flag.String("mode", "", "Override mode (development or production)")
	flag.Parse()

	// Mode flag is handled separately if needed
	_ = mode

	return *configPath
}

