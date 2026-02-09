package service

type ApplicationConfig struct {
	Workspaces []Workspace `mapstructure:"workspaces" json:"workspaces" yaml:"workspaces"`
}

func (*ApplicationConfig) ConfigPath() string {
	return ""
}

// func (*ApplicationConfig) Save(key, value string) error {
// 	config.Set(key, value)
// 	return config.WriteConfig()
// }

type Workspace struct {
	Name           string   `mapstructure:"name" json:"name" yaml:"name"`
	LocalPath      string   `mapstructure:"localpath" json:"localpath" yaml:"localpath"`
	RemotePath     string   `mapstructure:"remotepath" json:"remotepath" yaml:"remotepath"`
	RemoteHost     string   `mapstructure:"remotehost" json:"remotehost" yaml:"remotehost"`
	IgnorePatterns []string `mapstructure:"ignorepatterns" json:"ignorepatterns" yaml:"ignorepatterns"`
}

type ConfigService struct{}

func NewConfigService() *ConfigService {
	return &ConfigService{}
}
