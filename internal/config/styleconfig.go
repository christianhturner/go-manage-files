package config

import (
	"github.com/spf13/viper"
)

// StyleConfig represents the style/theme configuration.
type StyleConfig struct {
	v            *viper.Viper
	Version      string       `mapstructure:"version" json:"version"`
	ColorPallete colorPallete `mapstructure:"colorPallete" json:"colorPallete"`
}

type configColor struct {
	R int     `mapstructure:"red" json:"red"`
	G int     `mapstructure:"green" json:"green"`
	B int     `mapstructure:"blue" json:"blue"`
	A float64 `mapstructure:"alpha" json:"alpha"`
}

type colorPallete struct {
	BackgroundColor configColor `mapstructure:"backgroundColor" json:"backgroundColor"`
	ForegroundColor configColor `mapstructure:"foregroundColor" json:"foregroundColor"`
	TertiaryColor   configColor `mapstructure:"TertiaryColor" json:"TertiaryColor"`
	AccentColor     configColor `mapstructure:"accentColor" json:"accentColor"`
	TextPrimary     configColor `mapstructure:"textPrimary" json:"textPrimary"`
	TextSecondary   configColor `mapstructure:"textSecondary" json:"textSecondary"`
	TextAccent      configColor `mapstructure:"textAccent" json:"textAccent"`
}

// Viper returns the underlying viper instance.
func (c *StyleConfig) Viper() *viper.Viper {
	return c.v
}

// GetVersion returns the style config version.
func (c *StyleConfig) GetVersion() string {
	return c.Version
}

// GetConfigPath returns the style config file path.
func (c *StyleConfig) GetConfigPath() string {
	return c.v.ConfigFileUsed()
}

// GlobalStyle is the singleton instance of StyleConfig.
var GlobalStyle *StyleConfig

// NewStyleDefault creates a default instance of the StyleConfig.
func NewStyleDefault() *StyleConfig {
	return &StyleConfig{
		Version: "v0.0.1",
		ColorPallete: colorPallete{
			BackgroundColor: configColor{R: 0, G: 0, B: 0, A: 255},
			ForegroundColor: configColor{R: 0, G: 0, B: 0, A: 255},
			TertiaryColor:   configColor{R: 0, G: 0, B: 0, A: 255},
			AccentColor:     configColor{R: 0, G: 0, B: 0, A: 255},
			TextPrimary:     configColor{R: 0, G: 0, B: 0, A: 255},
			TextSecondary:   configColor{R: 0, G: 0, B: 0, A: 255},
			TextAccent:      configColor{R: 0, G: 0, B: 0, A: 255},
		},
	}
}

// SafeMergeStyleDefaults merges new default values into existing style config file.
func SafeMergeStyleDefaults(cfg *StyleConfig) error {
	if ok, err := IsInitialized(); !ok {
		return err
	}
	return SafeMergeDefaults(GlobalStyle, cfg)
}

// CompareStyleVersions compares style config versions.
func CompareStyleVersions(cfg *StyleConfig) (int, error) {
	if ok, err := IsInitialized(); !ok {
		return 0, err
	}
	return CompareVersions(GlobalStyle, cfg)
}
