package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/spf13/viper"
)

var ConfigSupportedFileTypes []string = []string{"json", "yaml", "yml"}

// // Desired useage
// // cfgStore := ConfigStore
// // config: Config  := cfgStore.getConfig("someConfig")
// // This should resolve the config struct that you can make changes to
// // before calling config.Write which will write the config in that moment
// //
//
// type Config interface {
// 	// Write() error
// 	Viper() *viper.Viper
// }
//
// type TestConfig struct{}
//
// func Initialize[T Config](cfg T, cfgName, filetype string, cfgPaths []string) (*T, error) {
// 	v := cfg.Viper()
// 	v.SetConfigName(cfgName)
//
// 	for _, path := range cfgPaths {
// 		v.AddConfigPath(path)
// 	}
//
// 	rawCfg, err := configDecoder(filetype, cfg)
// 	if err != nil {
// 		return nil, fmt.Errorf("error decoding struct into config %w", err)
// 	}
//
// 	err = v.MergeConfig(bytes.NewBuffer(rawCfg))
// 	if err != nil {
// 		return nil, fmt.Errorf("error merging config into viper %w", err)
// 	}
//
// 	err = v.WriteConfig()
// 	if err != nil {
// 		return nil, fmt.Errorf("error writing config %w", err)
// 	}
// 	return &cfg, nil
// }
//
// func LoadV2[T Config](cfg T) (*T, error) {
// 	v := cfg.Viper()
// 	if err := v.Unmarshal(cfg); err != nil {
// 		return nil, fmt.Errorf("error unmarshalling config %w", err)
// 	}
// 	return &cfg, nil
// }

// ConfigLegacy interface defines the contract for configuration implementations.
// Types implementing this interface can use the generic config functions
// for initialization, loading, and persistence.
type ConfigLegacy interface {
	GetViper() *viper.Viper
	GetConfigDirName() string
	GetConfigBaseName() string
	SetConfigDirName(string)
	SetConfigBaseName(string)
	SetConfigFileType(string)
}

// IsInitialized checks if the config directory exists and contains a supported config file.
//
// This function verifies that the configuration is properly set up by checking
// for the existence of the directory and any supported config file (json, yaml, yml).
// Use this to determine if Load() can be called or if InitializeConfig() is needed.
//
// Parameters:
//   - configDir: absolute path to the config directory to check
//   - fileName: base name of the config file (without extension)
//
// Returns:
//   - bool: true if directory and a supported config file exist, false otherwise
//   - error: any error encountered during filesystem checks
//
// Example:
//
//	userConfigDir, _ := os.UserConfigDir()
//	appConfigDir := filepath.Join(userConfigDir, ".go-manage-files")
//	initialized, err := config.IsInitialized(appConfigDir, "config")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if !initialized {
//	    cfg := NewConfig(...)
//	    config.InitializeConfig(cfg, userConfigDir, "json")
//	}
func IsInitialized(configDir, fileName string) (bool, error) {
	dirExists, err := configDirExists(configDir)
	if err != nil {
		return false, fmt.Errorf("checking config dir: %w", err)
	}
	if !dirExists {
		return false, nil
	}

	// Check if any supported config file exists with "config" base name
	for _, fileType := range ConfigSupportedFileTypes {
		configPath := filepath.Join(configDir, fileName+"."+fileType)
		exists, err := configFileExists(configPath)
		if err != nil {
			return false, fmt.Errorf("checking for %s config: %w", fileType, err)
		}
		if exists {
			return true, nil
		}
	}

	return false, nil // No config file found
}

// InitializeConfig creates the config directory and file if they don't exist,
// then loads the configuration into memory using Viper.
//
// This function performs the following steps:
//  1. Creates the config directory if it doesn't exist
//  2. Creates an empty config file with the specified type if it doesn't exist
//  3. Loads the config file into the provided config instance's Viper
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - userConfigDir: OS-specific user config directory (e.g., from os.UserConfigDir())
//   - fileType: config file extension ("json", "yaml", or "yml")
//
// Returns:
//   - error: any error encountered during initialization or loading
//
// Example:
//
//	userConfigDir, _ := os.UserConfigDir()
//	cfg := NewConfig(".go-manage-files", "config", "json")
//	if err := config.InitializeConfig(cfg, userConfigDir, "json"); err != nil {
//	    log.Fatalf("Failed to initialize config: %v", err)
//	}
func InitializeConfig[T ConfigLegacy](cfg *T, userConfigDir, fileType string) error {
	appConfigDir := configDirAbsPath(cfg, userConfigDir)

	dirExists, err := configDirExists(appConfigDir)
	if err != nil {
		return fmt.Errorf("checking config dir: %w", err)
	}
	if !dirExists {
		if err := createConfigDir(appConfigDir); err != nil {
			return fmt.Errorf("creating config dir: %w", err)
		}
	}

	configPath := configFileAbsPath(cfg, appConfigDir, fileType)
	fileExists, err := configFileExists(configPath)
	if err != nil {
		return fmt.Errorf("checking config file: %w", err)
	}
	if !fileExists {
		if err := createConfigFile(cfg, appConfigDir, fileType); err != nil {
			return fmt.Errorf("creating config file: %w", err)
		}
	}
	return loadConfig(cfg, configPath)
}

// Load reads the config file and unmarshals it into the provided Config instance.
//
// This function automatically detects the config file type and loads it into
// the config instance's Viper, then unmarshals the data into the config struct.
// The config must already be initialized (use IsInitialized to check first).
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - userConfigDir: OS-specific user config directory (e.g., from os.UserConfigDir())
//
// Returns:
//   - *T: pointer to the loaded and populated configuration
//   - error: any error encountered during loading or unmarshaling
//
// Example:
//
//	userConfigDir, _ := os.UserConfigDir()
//	cfg := NewConfig(".go-manage-files", "config", "json")
//	loadedCfg, err := config.Load(cfg, userConfigDir)
//	if err != nil {
//	    log.Fatalf("Failed to load config: %v", err)
//	}
//	// Use loadedCfg.Workspaces, etc.
func Load[T ConfigLegacy](cfg *T, userConfigDir string) error {
	appConfigDir := configDirAbsPath(cfg, userConfigDir)

	fileType, err := detectConfigFileType(cfg, appConfigDir)
	if err != nil {
		return nil
	}

	configPath := configFileAbsPath(cfg, appConfigDir, fileType)

	if err := loadConfig(cfg, configPath); err != nil {
		return err
	}
	if err := (*cfg).GetViper().Unmarshal(&cfg); err != nil {
		return fmt.Errorf("unmarshaling config: %w", err)
	}

	(*cfg).SetConfigFileType(fileType)
	return nil
}

// CheckIsSupportedFileType takes the filetype value used for creating and loading
// configs, and ensures that the config service is setup to handle the fileType.
// Checks against the ConfigSupportedFileTypes var in the config package,
// which is used for all other filetype checks.
//
// Parameters:
//   - fileType: string value representing the file extension for a config file
//     (e.g., "json", "yaml", "yml")
//
// Returns:
//   - bool: true if supported and false if not
//
// Example:
//
//	func newConfig(configDir, configBaseName, configFileType string) (*Config, error) {
//		if !config.CheckIsSupportedFiletype(configFileType) {
//			return nil, fmt.Errorf("filetype %s is not supported", configFileType)
//		}
//
//		return &Config{
//			viper: viper.New(),
//			configDir: configDir,
//			configBaseName: configBaseName,
//			configFileType string
//			// config types if appropriate
//		}, nil
//	}
func CheckIsSupportedFileType(fileType string) bool {
	return slices.Contains(ConfigSupportedFileTypes, fileType)
}

// configDirAbsPath returns the absolute path to the app config directory.
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - userConfigDir: OS-specific user config directory
//
// Returns the full path by joining userConfigDir with the config's directory name.
func configDirAbsPath[T ConfigLegacy](cfg *T, userConfigDir string) string {
	return filepath.Join(userConfigDir, (*cfg).GetConfigDirName())
}

// configFileAbsPath returns the absolute path to the config file.
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - appConfigDir: absolute path to app config directory
//   - fileType: config file extension without the dot
//
// Returns the full path to the config file.
func configFileAbsPath[T ConfigLegacy](cfg *T, appConfigDir, fileType string) string {
	return filepath.Join(appConfigDir, (*cfg).GetConfigBaseName()+"."+fileType)
}

// detectConfigFileType scans the config directory for existing config files
// and returns the file type of the first one found.
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - appConfigDir: absolute path to the app config directory
//
// Returns the detected file type ("json", "yaml", or "yml") or error if none found.
func detectConfigFileType[T ConfigLegacy](cfg *T, appConfigDir string) (string, error) {
	supportedTypes := []string{"json", "yaml", "yml"}

	for _, fileType := range supportedTypes {
		configPath := configFileAbsPath(cfg, appConfigDir, fileType)
		exists, err := configFileExists(configPath)
		if err != nil {
			return "", fmt.Errorf("checking for %s config: %w", fileType, err)
		}
		if exists {
			return fileType, nil
		}
	}

	return "", fmt.Errorf("no config file found in %s", appConfigDir)
}

// configDirExists checks if the specified directory exists and is a directory.
//
// Parameters:
//   - appConfigDir: absolute path to check
//
// Returns (false, nil) if path doesn't exist, (true, nil) if it's a directory,
// or (false, error) on filesystem errors.
func configDirExists(appConfigDir string) (bool, error) {
	info, err := os.Stat(appConfigDir)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

// loadConfig reads the config file into the provided config instance's Viper.
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - configFilePath: absolute path to the config file
//
// Returns error if config file cannot be read.
func loadConfig[T ConfigLegacy](cfg *T, configFilePath string) error {
	v := (*cfg).GetViper()
	v.SetConfigFile(configFilePath)

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("reading config: %w", err)
	}
	return nil
}

// createConfigDir creates the config directory with 0755 permissions.
//
// Parameters:
//   - appConfigDir: absolute path to create
//
// Returns error if directory creation fails.
func createConfigDir(appConfigDir string) error {
	return os.MkdirAll(appConfigDir, 0o755)
}

// configFileExists checks if the specified file exists.
//
// Parameters:
//   - configFilePath: absolute path to check
//
// Returns (false, nil) if file doesn't exist, (true, nil) if it exists,
// or (false, error) on filesystem errors.
func configFileExists(configFilePath string) (bool, error) {
	_, err := os.Stat(configFilePath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// createConfigFile creates an empty config file using the provided config's Viper instance.
//
// Parameters:
//   - cfg: pointer to a Config implementation instance
//   - appConfigDir: absolute path to the config directory
//   - fileType: config file extension ("json", "yaml", or "yml")
//
// Returns error if file creation fails.
func createConfigFile[T ConfigLegacy](cfg *T, appConfigDir, fileType string) error {
	v := (*cfg).GetViper()
	v.SetConfigName((*cfg).GetConfigBaseName())
	v.SetConfigType(fileType)
	v.AddConfigPath(appConfigDir)

	return v.SafeWriteConfig()
}
