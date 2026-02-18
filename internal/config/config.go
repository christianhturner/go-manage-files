package config

import (
	"errors"
	"fmt"

	"go-manage-files/pkg/config"

	"github.com/spf13/viper"
	"golang.org/x/mod/semver"
)

type AppConfig struct {
	v       *viper.Viper
	Version string  `mapstructure:"version" json:"version"`
	Spaces  []Space `mapstructure:"spaces" json:"spaces"`
}

type Space struct {
	Name string `mapstructure:"name" json:"name"`
}

func (c *AppConfig) Viper() *viper.Viper {
	return c.v
}

var Global *AppConfig

func Init(configPath string) error {
	Global = NewDefault()
	return config.NewBuilder(Global).
		WithFile(configPath).
		WithAutomaticEnv().
		WithEnvPrefix("GO_MANAGE_FILES").
		WithWatch(func() {
			_ = config.Load(Global) // TODO: once logger is implemented we can log errors
		}).
		Build()
}

// NewDefault creates a default instance of the AppConfig. Any changes here
// should be accomponied with a version increase
func NewDefault() *AppConfig {
	baseCfg := &AppConfig{
		Version: "v0.0.1",
		Spaces:  []Space{},
	}
	if ok, _ := IsInitialized(); !ok {
		baseCfg.v = viper.New()
		return baseCfg
	}
	baseCfg.v = Global.v
	return baseCfg
}

// TODO: To tests in the future, I should snapshot what version one looked like and test safe merging
// new defaults once I have some.

func SafeMergeDefaults(cfg *AppConfig) error {
	if ok, err := IsInitialized(); !ok {
		return err
	}
	vdiff, err := Compare(cfg)
	if err != nil {
		return fmt.Errorf("cannot merge new defaults with existing config file, %q, %w", Global.v.ConfigFileUsed(), err)
	}

	switch vdiff {
	case -1:
		err := config.Merge(cfg)
		if err != nil {
			return fmt.Errorf("error calling SafeMergeDefaults(): %w", err)
		}
		return nil
	case 1:
		return fmt.Errorf("error calling SafeMergeDefaults(). config file, %q version (%s) > (%s), default config version. Please set config file version to a value less than the default", Global.v.ConfigFileUsed(), Global.Version, cfg.Version)
	case 0:
		fallthrough
	default:
		return fmt.Errorf("no version difference between default (%s) and configFile (%s). No Need to merge, Instead use config.Write() to overwrite config", cfg.Version, Global.Version)
	}
}

// Compare returns an integer comparing two versions, a Default config with
// the Global Config instance. Compare also returns error if the global instance
// is not initialized or the semver in the default or the Global instance is
// not valid. Errors result in 0.
//
// The int result will be 0 if Global.Version == cfg.Version, -1 if
// Gloal.Version < cfg.Version, or +1 if Global.Version > cfg.Version.
//
// An invalid semantic version string is considered less than a valid one.
// All invalid semantic version strings compare equal to each other.
func Compare(cfg *AppConfig) (int, error) {
	if ok, err := IsInitialized(); !ok {
		return 0, err
	}
	if !semver.IsValid(Global.Version) {
		return 0, fmt.Errorf("config file %q version is invalid: %s, should follow semver rules (i.e. v1.0.0)", Global.v.ConfigFileUsed(), Global.Version)
	}
	if !semver.IsValid(cfg.Version) {
		return 0, fmt.Errorf("default cfg version is invalid: %s, should follow semver rules (i.e. v1.0.0)", cfg.Version)
	}
	return semver.Compare(Global.Version, cfg.Version), nil
}

func IsInitialized() (bool, error) {
	if Global == nil {
		return false, errors.New("configuration hasn't been initialized in you program. Initialize before running version check")
	}
	return true, nil
}
