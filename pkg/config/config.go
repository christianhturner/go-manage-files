// Package config provides a type-safe configuration management system using generics.
//
// This package simplifies configuration file handling by combining struct-based type safety
// with Viper's flexible file format support (JSON, YAML, TOML).
//
// # Consumer Requirements
//
// To use this package, implement a config struct that:
//
//  1. Embeds a *viper.Viper instance
//  2. Implements the Config interface by providing a Viper() method
//  3. Uses mapstructure tags on all fields (required for Viper unmarshaling)
//  4. Optionally includes json/yaml/toml tags for direct marshaling
//
// Example implementation:
//
//	type AppConfig struct {
//	    v        *viper.Viper
//	    Name     string   `mapstructure:"name" json:"name"`
//	    Timeout  int      `mapstructure:"timeout" json:"timeout"`
//	    Features []string `mapstructure:"features" json:"features"`
//	}
//
//	func (c *AppConfig) Viper() *viper.Viper {
//	    return c.v
//	}
//
// # Basic Usage
//
// Initialize a new config file or load an existing one:
//
//	cfg := &AppConfig{
//	    v:       viper.New(),
//	    Name:    "myapp",
//	    Timeout: 30,
//	}
//
//	err := config.NewBuilder(cfg).
//	    WithFile("/path/to/config.json").
//	    Build()
//
// Modify and persist changes:
//
//	cfg.Timeout = 60
//	err := config.Write(cfg)
//
// # File Format Detection
//
// File format is automatically detected from the file extension:
//   - .json → JSON
//   - .yaml or .yml → YAML
//   - .toml → TOML
//
// The filepath provided to WithFile() must include the extension.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Config is the interface that config structs must implement to use this package.
//
// Implementations must embed a *viper.Viper instance and expose it via the Viper() method.
// This allows the package to manage file I/O while consumers work with type-safe struct fields.
//
// Required struct tags:
//   - mapstructure: Required for Viper to unmarshal config files into your struct
//   - json/yaml/toml: Optional, used when marshaling struct to bytes for writing
//
// Example:
//
//	type MyConfig struct {
//	    v      *viper.Viper
//	    Server string `mapstructure:"server" json:"server"`
//	    Port   int    `mapstructure:"port" json:"port"`
//	}
//
//	func (c *MyConfig) Viper() *viper.Viper {
//	    return c.v
//	}
type Config interface {
	Viper() *viper.Viper
}

// Write marshals the config struct and writes it to the configured file, overwriting existing content.
//
// The file path must be set via the embedded Viper instance (typically done by Builder.Build()).
// File format is determined by the file extension.
//
// Use Write when you want to replace the entire file with the current struct state.
// For partial updates that preserve other values, use Merge instead.
func Write[T Config](cfg T) error {
	data, err := marshalConfig(cfg)
	if err != nil {
		return fmt.Errorf("error marshalling config values for writing: %w", err)
	}

	v := cfg.Viper()

	if err := v.ReadConfig(bytes.NewBuffer(data)); err != nil {
		return fmt.Errorf("error trying to read config with viper for writing: %w", err)
	}
	if err := v.WriteConfig(); err != nil {
		return fmt.Errorf("error trying to write config to %q: %w", v.ConfigFileUsed(), err)
	}

	return nil
}

// Merge marshals the config struct and merges it with the existing file content.
//
// Values in the struct take precedence over file values. Fields not present in the struct
// are preserved from the file. This is useful when multiple processes may modify the config
// or when you want to update specific fields without affecting others.
//
// The file path must be set via the embedded Viper instance (typically done by Builder.Build()).
func Merge[T Config](cfg T) error {
	data, err := marshalConfig(cfg)
	if err != nil {
		return fmt.Errorf("error marshalling config values for merging: %w", err)
	}

	v := cfg.Viper()
	if err := v.MergeConfig(bytes.NewBuffer(data)); err != nil {
		return fmt.Errorf("error trying to read config with viper for merging: %w", err)
	}
	if err := v.WriteConfig(); err != nil {
		return fmt.Errorf("error trying to write config to %q: %w", v.ConfigFileUsed(), err)
	}

	return nil
}

// Load reads the config file and unmarshals it into the provided struct.
//
// The file path must be set via the embedded Viper instance (typically done by Builder.Build()).
// All struct fields with mapstructure tags will be populated from the file.
func Load[T Config](cfg T) error {
	v := cfg.Viper()
	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("error trying to read config from %q: %w", v.ConfigFileUsed(), err)
	}
	return v.Unmarshal(cfg)
}

type builder[T Config] struct {
	cfg            T
	filepath       string
	envPrefix      string
	automaticEnv   bool
	watchConfig    bool
	errIfNotExists bool
	onChangeFunc   func()
}

// NewBuilder creates a new builder for initializing a config file.
//
// The builder provides a fluent API for config setup. The provided config struct
// should have its fields set to desired default values. These defaults will be
// written to the file if it doesn't exist.
//
// Example:
//
//	cfg := &AppConfig{
//	    v:       viper.New(),
//	    Timeout: 30,  // default value
//	}
//	err := NewBuilder(cfg).
//	    WithFile("/path/to/config.json").
//	    Build()
func NewBuilder[T Config](cfg T) *builder[T] {
	return &builder[T]{cfg: cfg, errIfNotExists: false}
}

// WithFile sets the config file path including extension.
//
// The file extension determines the format (json, yaml, yml, toml).
// This method is required before calling Build().
//
// Example:
//
//	builder.WithFile("/home/user/.myapp/config.yaml")
func (b *builder[T]) WithFile(path string) *builder[T] {
	b.filepath = path
	return b
}

// WithEnvPrefix sets a prefix for environment variable lookup.
//
// When set, Viper will look for environment variables prefixed with this value.
// For example, WithEnvPrefix("myapp") will look for MYAPP_FIELDNAME.
//
// Example:
//
//	builder.WithEnvPrefix("myapp").WithAutomaticEnv()
func (b *builder[T]) WithEnvPrefix(prefix string) *builder[T] {
	b.envPrefix = prefix
	return b
}

// WithAutomaticEnv enables automatic environment variable binding.
//
// When enabled, Viper will check for environment variables matching config keys.
// Environment variables override config file values.
//
// Example:
//
//	builder.WithAutomaticEnv()
func (b *builder[T]) WithAutomaticEnv() *builder[T] {
	b.automaticEnv = true
	return b
}

// WithWatch enables config file watching and calls onChange when the file changes.
//
// The onChange callback is invoked whenever the config file is modified.
// To reload config values into your struct, call Load() in the callback.
// Useful for long-running applications that need to react to config changes.
//
// Example:
//
//	cfg := &AppConfig{v: viper.New()}
//	builder.WithWatch(func() {
//	    if err := config.Load(cfg); err != nil {
//	        log.Printf("failed to reload config: %v", err)
//	    }
//	    log.Println("Config reloaded")
//	})
func (b *builder[T]) WithWatch(onChange func()) *builder[T] {
	b.watchConfig = true
	b.onChangeFunc = onChange
	return b
}

func (b *builder[T]) WithErrIfNoExists() *builder[T] {
	b.errIfNotExists = true
	return b
}

// Build initializes the config by either loading an existing file or creating a new one.
//
// Behavior:
//   - If file exists: Loads and unmarshals into the config struct
//   - If file doesn't exist: Creates file with struct's current field values as defaults
//   - If file access fails: Returns error with details
//   - Configures environment variable support if WithEnvPrefix or WithAutomaticEnv were called
//   - Starts file watching if WithWatch was called
//
// Returns an error if:
//   - WithFile() was not called
//   - File exists but cannot be read (permissions, corruption, invalid format)
//   - File doesn't exist but cannot be created (permissions, invalid path)
func (b *builder[T]) Build() error {
	if b.filepath == "" {
		return errors.New("filepath is required: use WithFile(path) to specify config file location")
	}

	v := b.cfg.Viper()
	v.SetConfigFile(b.filepath)

	if b.envPrefix != "" {
		v.SetEnvPrefix(b.envPrefix)
	}
	if b.automaticEnv {
		v.AutomaticEnv()
	}

	if err := v.ReadInConfig(); err == nil {
		if err := v.Unmarshal(b.cfg); err != nil {
			return fmt.Errorf("failed to unmarshal existing config: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to access config file: %w", err)
	} else {
		if b.errIfNotExists {
			return fmt.Errorf("config file %s doesn't exists; err if not exists enabled: %w", b.filepath, err)
		}
		data, err := marshalConfig(b.cfg)
		if err != nil {
			return fmt.Errorf("failed to marshal config: %w", err)
		}
		if err := v.ReadConfig(bytes.NewBuffer(data)); err != nil {
			return fmt.Errorf("failed to prepare config: %w", err)
		}
		if err := v.WriteConfig(); err != nil {
			return fmt.Errorf("failed to create config file: %w", err)
		}
	}

	if b.watchConfig {
		if b.onChangeFunc != nil {
			v.OnConfigChange(func(_ fsnotify.Event) {
				b.onChangeFunc()
			})
		}
		v.WatchConfig()
	}

	return nil
}
