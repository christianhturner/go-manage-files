package config

import (
	"errors"
	"fmt"
	"path/filepath"

	"go-manage-files/pkg/config"

	"github.com/spf13/viper"
	"golang.org/x/mod/semver"
)

// VersionedConfig represents any config that has a version field.
type VersionedConfig interface {
	config.Config
	GetVersion() string
	GetConfigPath() string
}

// Init initializes both the main app config and the style config.
// It creates default files if they don't exist, or loads existing ones.
func Init(configPath string) error {
	Global, GlobalStyle = newConfigs()

	err := config.NewBuilder(Global).
		WithFile(configPath).
		WithAutomaticEnv().
		WithEnvPrefix("GO_MANAGE_FILES").
		WithWatch(func() {
			_ = config.Load(Global)
		}).
		Build()
	if err != nil {
		return fmt.Errorf("error initializing app config: %w", err)
	}

	configDir, _ := filepath.Split(configPath)
	styleConfigPath := filepath.Join(configDir, "styles", Global.Theme+".json")

	if Global.Theme == "dracula" {
		err := config.NewBuilder(GlobalStyle).
			WithFile(styleConfigPath).
			WithWatch(func() {
				_ = config.Load(GlobalStyle)
			}).
			Build()
		if err != nil {
			return fmt.Errorf("error initializing style config: %w", err)
		}
	} else {
		err = config.NewBuilder(GlobalStyle).
			WithFile(styleConfigPath).
			WithWatch(func() {
				_ = config.Load(GlobalStyle)
			}).
			WithErrIfNoExists().
			Build()
		if err != nil {
			return fmt.Errorf("error loading custom theme %q: %w", Global.Theme, err)
		}
	}

	return nil
}

// newConfigs creates new config instances with fresh viper instances.
func newConfigs() (*AppConfig, *StyleConfig) {
	appCfg := NewAppDefault()
	styleCfg := NewStyleDefault()
	appCfg.v = viper.New()
	styleCfg.v = viper.New()
	return appCfg, styleCfg
}

// IsInitialized checks if both Global and GlobalStyle have been initialized.
func IsInitialized() (bool, error) {
	if Global == nil {
		return false, errors.New("configuration hasn't been initialized in your program. Initialize before running version check")
	}
	if GlobalStyle == nil {
		return false, errors.New("style configuration hasn't been initialized in your program. Initialize before running version check")
	}
	return true, nil
}

// Merge is a convenience wrapper around pkg/config.Merge for AppConfig.
func Merge(cfg *AppConfig) error {
	return config.Merge(cfg)
}

// SafeMergeDefaults merges new default values into existing config file.
// Works with any VersionedConfig (AppConfig or StyleConfig).
func SafeMergeDefaults[T VersionedConfig](current T, defaults T) error {
	vdiff, err := CompareVersions(current, defaults)
	if err != nil {
		return fmt.Errorf("cannot merge new defaults with existing config file, %q, %w", current.GetConfigPath(), err)
	}

	switch vdiff {
	case -1:
		err := config.Merge(defaults)
		if err != nil {
			return fmt.Errorf("error calling SafeMergeDefaults(): %w", err)
		}
		return nil
	case 1:
		return fmt.Errorf("error calling SafeMergeDefaults(). config file, %q version (%s) > (%s), default config version. Please set config file version to a value less than the default", current.GetConfigPath(), current.GetVersion(), defaults.GetVersion())
	case 0:
		fallthrough
	default:
		return fmt.Errorf("no version difference between default (%s) and configFile (%s). No Need to merge, Instead use config.Write() to overwrite config", defaults.GetVersion(), current.GetVersion())
	}
}

// CompareVersions returns an integer comparing two versions.
// Works with any VersionedConfig (AppConfig or StyleConfig).
//
// The int result will be 0 if current.Version == defaults.Version, -1 if
// current.Version < defaults.Version, or +1 if current.Version > defaults.Version.
//
// An invalid semantic version string is considered less than a valid one.
// All invalid semantic version strings compare equal to each other.
func CompareVersions[T VersionedConfig](current T, defaults T) (int, error) {
	if !semver.IsValid(current.GetVersion()) {
		return 0, fmt.Errorf("config file %q version is invalid: %s, should follow semver rules (i.e. v1.0.0)", current.GetConfigPath(), current.GetVersion())
	}
	if !semver.IsValid(defaults.GetVersion()) {
		return 0, fmt.Errorf("default cfg version is invalid: %s, should follow semver rules (i.e. v1.0.0)", defaults.GetVersion())
	}
	return semver.Compare(current.GetVersion(), defaults.GetVersion()), nil
}
