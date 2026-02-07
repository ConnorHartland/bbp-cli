package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FileConfig represents the YAML configuration file structure.
type FileConfig struct {
	Workspace   string `yaml:"workspace"`
	Repo        string `yaml:"repo"`
	Username    string `yaml:"username"`
	AppPassword string `yaml:"app_password"`
}

// Flags holds CLI flag values.
type Flags struct {
	Workspace string
	Repo      string
	JSON      bool
	Quiet     bool
	NoColor   bool
}

// ResolvedConfig is the final merged configuration.
type ResolvedConfig struct {
	Workspace   string
	Repo        string
	Username    string
	AppPassword string
	JSON        bool
	Quiet       bool
	NoColor     bool
}

// Resolve merges flags, environment variables, and config file (in that priority order).
func Resolve(flags Flags) (*ResolvedConfig, error) {
	file := LoadFileConfig()

	cfg := &ResolvedConfig{
		Workspace:   first(flags.Workspace, os.Getenv("BITBUCKET_WORKSPACE"), file.Workspace),
		Repo:        first(flags.Repo, os.Getenv("BITBUCKET_REPO"), file.Repo),
		Username:    first(os.Getenv("BITBUCKET_USERNAME"), file.Username),
		AppPassword: first(os.Getenv("BITBUCKET_APP_PASSWORD"), file.AppPassword),
		JSON:        flags.JSON,
		Quiet:       flags.Quiet,
		NoColor:     flags.NoColor || os.Getenv("NO_COLOR") != "",
	}

	return cfg, nil
}

// Validate checks that required fields are present.
func (c *ResolvedConfig) Validate() error {
	if c.Workspace == "" {
		return fmt.Errorf("workspace is required (use -w flag, BITBUCKET_WORKSPACE env var, or config file)")
	}
	if c.Repo == "" {
		return fmt.Errorf("repo is required (use -r flag, BITBUCKET_REPO env var, or config file)")
	}
	if c.Username == "" {
		return fmt.Errorf("username is required (use BITBUCKET_USERNAME env var or config file)")
	}
	if c.AppPassword == "" {
		return fmt.Errorf("app password is required (use BITBUCKET_APP_PASSWORD env var or config file)")
	}
	return nil
}

// LoadFileConfig reads the YAML config file from ~/.config/bbp/config.yaml.
func LoadFileConfig() FileConfig {
	var cfg FileConfig

	home, err := os.UserHomeDir()
	if err != nil {
		return cfg
	}

	data, err := os.ReadFile(filepath.Join(home, ".config", "bbp", "config.yaml"))
	if err != nil {
		return cfg
	}

	_ = yaml.Unmarshal(data, &cfg)
	return cfg
}

// OutputMode returns the output mode based on the resolved config.
func (c *ResolvedConfig) OutputMode() string {
	if c.Quiet {
		return "quiet"
	}
	if c.JSON {
		return "json"
	}
	return "human"
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
