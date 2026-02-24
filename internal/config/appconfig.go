package config

import (
	"github.com/spf13/viper"
)

// AppConfig represents the main application configuration.
type AppConfig struct {
	v       *viper.Viper
	Version string  `mapstructure:"version" json:"version"`
	Spaces  []Space `mapstructure:"spaces" json:"spaces"`
	Theme   string  `mapstructure:"theme" json:"theme"`
}

// Space represents a workspace configuration.
type Space struct {
	Name string `mapstructure:"name" json:"name"`
}

// Viper returns the underlying viper instance.
func (c *AppConfig) Viper() *viper.Viper {
	return c.v
}

// GetVersion returns the config version.
func (c *AppConfig) GetVersion() string {
	return c.Version
}

// GetConfigPath returns the config file path.
func (c *AppConfig) GetConfigPath() string {
	return c.v.ConfigFileUsed()
}

// Global is the singleton instance of AppConfig.
var Global *AppConfig

// NewAppDefault creates a default instance of the AppConfig.
func NewAppDefault() *AppConfig {
	return &AppConfig{
		Version: "v0.0.1",
		Spaces:  []Space{},
		Theme:   "dracula",
	}
}

// SafeMergeAppDefaults merges new default values into existing app config file.
func SafeMergeAppDefaults(cfg *AppConfig) error {
	if ok, err := IsInitialized(); !ok {
		return err
	}
	return SafeMergeDefaults(Global, cfg)
}

// CompareAppVersions compares app config versions.
func CompareAppVersions(cfg *AppConfig) (int, error) {
	if ok, err := IsInitialized(); !ok {
		return 0, err
	}
	return CompareVersions(Global, cfg)
}
