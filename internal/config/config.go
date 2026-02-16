package config

import (
	cfg "go-manage-files/pkg/config"

	"github.com/spf13/viper"
)

type AppConfig struct {
	v      *viper.Viper
	Spaces []Space `mapstructure:"spaces" json:"spaces"`
}

type Space struct {
	Name string `mapstructure:"name" json:"name"`
}

func (c *AppConfig) Viper() *viper.Viper {
	return c.v
}

var Global *AppConfig

func Init(configPath string) error {
	Global = &AppConfig{
		v:      viper.New(),
		Spaces: []Space{},
	}
	return cfg.NewBuilder(Global).
		WithFile(configPath).
		WithAutomaticEnv().
		WithEnvPrefix("GO_MANAGE_FILES").
		WithWatch(func() {
			cfg.Load(Global)
		}).
		Build()
}
