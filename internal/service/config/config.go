package config

import (
	"bytes"
	"fmt"

	"github.com/spf13/viper"
)

type ApplicationConfig struct {
	viper          *viper.Viper
	configDir      string
	configBaseName string
	configFileType string
	// Config values go below here
	Workspaces []Workspace `mapstructure:"workspaces" json:"workspaces" yaml:"workspaces"`
}

func (cfg *ApplicationConfig) mergeInNewConfig(newCfg *ApplicationConfig) error {
	cfgReader, err := configDecoder(cfg.configFileType, newCfg)
	if err != nil {
		return fmt.Errorf("error decoding config when trying to merge: %w", err)
	}
	err = cfg.viper.MergeConfig(bytes.NewBuffer(cfgReader))
	if err != nil {
		return fmt.Errorf("error reading config with viper: %w", err)
	}
	return nil
}

func (cfg *ApplicationConfig) readConfig(newCfg *ApplicationConfig) error {
	cfgReader, err := configDecoder(cfg.configFileType, newCfg)
	if err != nil {
		return fmt.Errorf("error decoding config when trying to read: %w", err)
	}
	err = cfg.viper.ReadConfig(bytes.NewBuffer(cfgReader))
	if err != nil {
		return fmt.Errorf("error reading config with viper: %w", err)
	}
	return nil
}

func (cfg *ApplicationConfig) GetViper() *viper.Viper {
	return cfg.viper
}

func (cfg *ApplicationConfig) GetConfigDirName() string {
	return cfg.configDir
}

func (cfg *ApplicationConfig) GetConfigBaseName() string {
	return cfg.configBaseName
}

func (cfg *ApplicationConfig) SetConfigDirName(configDir string) {
	cfg.configDir = configDir
}

func (cfg *ApplicationConfig) SetConfigBaseName(configBaseName string) {
	cfg.configBaseName = configBaseName
}

func (cfg *ApplicationConfig) SetConfigFileType(configFileType string) {
	cfg.configFileType = configFileType
}

type Workspace struct {
	Name           string   `mapstructure:"name" json:"name" yaml:"name"`
	LocalPath      string   `mapstructure:"localpath" json:"localpath" yaml:"localpath"`
	RemotePath     string   `mapstructure:"remotepath" json:"remotepath" yaml:"remotepath"`
	RemoteHost     string   `mapstructure:"remotehost" json:"remotehost" yaml:"remotehost"`
	IgnorePatterns []string `mapstructure:"ignorepatterns" json:"ignorepatterns" yaml:"ignorepatterns"`
}
