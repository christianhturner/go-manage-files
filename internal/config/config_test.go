package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"go-manage-files/internal/config"

	"github.com/spf13/viper"
)

// Config represents the application configuration structure.
type Config struct {
	viper          *viper.Viper
	configDir      string
	configFileName string
	fileType       string
	Workspaces     []Workspace `mapstructure:"workspaces" json:"workspaces" yaml:"workspaces"`
}

func NewConfig(configDir, configFileName, fileType string) *Config {
	return &Config{
		viper:          viper.New(),
		configDir:      configDir,
		configFileName: configFileName,
		fileType:       "json",
		Workspaces:     []Workspace{},
	}
}

func (cfg *Config) GetViper() *viper.Viper {
	return cfg.viper
}

func (cfg *Config) GetConfigDirName() string {
	return cfg.configDir
}

func (cfg *Config) GetConfigBaseName() string {
	return cfg.configFileName
}

func (cfg *Config) SetConfigDirName(configDir string) {
	cfg.configDir = configDir
}

func (cfg *Config) SetConfigFileType(configFileType string) {
	cfg.fileType = configFileType
}

func (cfg *Config) SetConfigBaseName(configBaseName string) {
	cfg.configFileName = configBaseName
}

// Workspace represents a configured workspace with local and remote paths.
type Workspace struct {
	Name           string   `mapstructure:"name" json:"name" yaml:"name"`
	LocalPath      string   `mapstructure:"localpath" json:"localpath" yaml:"localpath"`
	RemotePath     string   `mapstructure:"remotepath" json:"remotepath" yaml:"remotepath"`
	RemoteHost     string   `mapstructure:"remotehost" json:"remotehost" yaml:"remotehost"`
	IgnorePatterns []string `mapstructure:"ignorepatterns" json:"ignorepatterns" yaml:"ignorepatterns"`
}

func TestIsInitialized(t *testing.T) {
	tests := []struct {
		name          string
		userConfigDir string
		want          bool
		wantErr       bool
	}{
		{
			name:          "config not initialized",
			userConfigDir: t.TempDir(),
			want:          false,
			wantErr:       false,
		},
		{
			name: "config is initialized",
			userConfigDir: func() string {
				tmpDir := t.TempDir()
				cfg := NewConfig(".go-manage-files", "config", "json")
				_ = config.InitializeConfig(&cfg, tmpDir, "json")
				return tmpDir
			}(),
			want:    true,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := config.IsInitialized(filepath.Join(tt.userConfigDir, ".go-manage-files"), "config")
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("IsInitialized() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("IsInitialized() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("IsInitialized() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInitializeConfig(t *testing.T) {
	tests := []struct {
		name          string
		userConfigDir string
		fileType      string
		wantErr       bool
	}{
		{
			name:          "initialize json config",
			userConfigDir: t.TempDir(),
			fileType:      "json",
			wantErr:       false,
		},
		{
			name:          "initialize yaml config",
			userConfigDir: t.TempDir(),
			fileType:      "yaml",
			wantErr:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewConfig(".go-manage-files", "config", tt.fileType)
			gotErr := config.InitializeConfig(&cfg, tt.userConfigDir, tt.fileType)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("InitializeConfig() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("InitializeConfig() succeeded unexpectedly")
			}

			// Verify config file was created
			configPath := filepath.Join(tt.userConfigDir, cfg.configDir, cfg.configFileName+"."+tt.fileType)
			if _, err := os.Stat(configPath); os.IsNotExist(err) {
				t.Errorf("config file not created at %s", configPath)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name          string
		userConfigDir func() (string, *Config)
		wantErr       bool
	}{
		{
			name: "load existing config",
			userConfigDir: func() (string, *Config) {
				tmpDir := t.TempDir()
				cfg := NewConfig(".go-manage-files", "config", "json")
				_ = config.InitializeConfig(&cfg, tmpDir, "json")
				return tmpDir, cfg
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userConfigDir, cfg := tt.userConfigDir()
			gotErr := config.Load(&cfg, userConfigDir)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Load() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Load() succeeded unexpectedly")
			}
			// Verify config was loaded by checking it has expected structure
			if cfg.Workspaces == nil {
				t.Error("Load() did not populate Workspaces field")
			}
		})
	}
}
