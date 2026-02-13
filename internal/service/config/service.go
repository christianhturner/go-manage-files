package config

import (
	"errors"
	"fmt"

	"go-manage-files/internal/config"

	"github.com/spf13/viper"
)

type ApplicationConfigService struct {
	applicationConfig *ApplicationConfig
}

func (cfg ApplicationConfigService) MergeInNewConfig(newCfg *ApplicationConfig) error {
	return cfg.applicationConfig.mergeInNewConfig(newCfg)
}

func (cfg ApplicationConfigService) ReadConfig(newCfg *ApplicationConfig) error {
	return cfg.applicationConfig.readConfig(newCfg)
}

type ConfigServiceOption func(*ApplicationConfig)

func WithConfigFileTypeFlag(fileType string) (ConfigServiceOption, error) {
	if !config.CheckIsSupportedFileType(fileType) {
		return nil, fmt.Errorf("filetype %s is not supported", fileType)
	}
	return func(svc *ApplicationConfig) {
		svc.configFileType = fileType
	}, nil
}

func WithConfigFileTypePrompt(fn func() string) (ConfigServiceOption, error) {
	fileType := fn()
	if !config.CheckIsSupportedFileType(fileType) {
		return nil, fmt.Errorf("filetype %s is not supported", fileType)
	}
	return func(svc *ApplicationConfig) {
		svc.configFileType = fileType
	}, nil
}

func NewConfigService(userConfigDir, configDir, configBaseName string, opt ConfigServiceOption) (*ApplicationConfigService, error) {
	var err error
	initialized, err := config.IsInitialized(configDir, configBaseName)
	if err != nil {
		return nil, fmt.Errorf("error setting up confg service: %w", err)
	}

	cfg := &ApplicationConfig{
		viper:          viper.New(),
		configDir:      configDir,
		configBaseName: configBaseName,
		Workspaces:     []Workspace{},
	}

	if !initialized {
		if opt == nil {
			return nil, errors.New("error, config service must have a filetype receiver option provided")
		}
		opt(cfg)
		err = config.InitializeConfig(&cfg, userConfigDir, cfg.configFileType)
		if err != nil {
			return nil, fmt.Errorf("error setting up config service: %w", err)
		}
	}
	err = config.Load(&cfg, userConfigDir)
	if err != nil {
		return nil, fmt.Errorf("error settuping up config service: %w", err)
	}

	return &ApplicationConfigService{
		applicationConfig: cfg,
	}, nil
}
