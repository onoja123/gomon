package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	// Watch settings
	WatchDir   string   `json:"watch_dir" yaml:"watch_dir"`
	Extensions []string `json:"extensions" yaml:"extensions"`
	Ignore     []string `json:"ignore" yaml:"ignore"`

	// Action flags
	Format  bool `json:"format" yaml:"format"`
	Build   bool `json:"build" yaml:"build"`
	Test    bool `json:"test" yaml:"test"`
	Install bool `json:"install" yaml:"install"`

	// Command settings
	Command []string `json:"command" yaml:"command"`
	Queue   []Queue  `json:"queue" yaml:"queue"`

	// General settings
	Delay      time.Duration `json:"delay" yaml:"delay"`
	Verbose    bool          `json:"verbose" yaml:"verbose"`
	NoColors   bool          `json:"no_colors" yaml:"no_colors"`
	ConfigPath string        `json:"-" yaml:"-"`
}

type Queue struct {
	Name    string   `json:"name" yaml:"name"`
	Command []string `json:"command" yaml:"command"`
}

func Load(path string) (*Config, error) {
	if path == "" {
		// Try default config files
		for _, name := range []string{".gomonrc", ".gomonrc.json", ".gomonrc.yaml", ".gomonrc.yml"} {
			if _, err := os.Stat(name); err == nil {
				path = name
				break
			}
		}
	}

	if path == "" {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	ext := filepath.Ext(path)

	switch ext {
	case ".json":
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	default:
		// Try JSON first, then YAML
		if err := json.Unmarshal(data, cfg); err != nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("unsupported config format")
			}
		}
	}

	return cfg, nil
}

func DefaultConfig() *Config {
	return &Config{
		WatchDir:   ".",
		Extensions: []string{".go"},
		Ignore:     []string{".git", "vendor", "node_modules", "tmp", "*.swp", "*.swo", "*~"},
		Delay:      1 * time.Second,
		Format:     false,
		Build:      false,
		Test:       false,
		Install:    false,
		Verbose:    false,
		NoColors:   false,
	}
}

func Merge(cfg *Config, opts *CLIOptions) *Config {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	if opts.WatchDir != "" {
		cfg.WatchDir = opts.WatchDir
	}
	if opts.Command != nil && len(opts.Command) > 0 {
		cfg.Command = opts.Command
	}
	if opts.Format {
		cfg.Format = true
	}
	if opts.Build {
		cfg.Build = true
	}
	if opts.Test {
		cfg.Test = true
	}
	if opts.Install {
		cfg.Install = true
	}
	if opts.Verbose {
		cfg.Verbose = true
	}
	if opts.NoColors {
		cfg.NoColors = true
	}
	if opts.ConfigPath != "" {
		cfg.ConfigPath = opts.ConfigPath
	}

	return cfg
}

func (c *Config) Validate() error {
	if c.WatchDir == "" {
		return fmt.Errorf("watch directory cannot be empty")
	}
	if _, err := os.Stat(c.WatchDir); os.IsNotExist(err) {
		return fmt.Errorf("watch directory does not exist: %s", c.WatchDir)
	}
	return nil
}

type CLIOptions struct {
	WatchDir   string
	Command    []string
	Format     bool
	Build      bool
	Test       bool
	Install    bool
	Verbose    bool
	NoColors   bool
	ConfigPath string
}
