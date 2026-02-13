package configv2_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go-manage-files/internal/configv2"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/spf13/viper"
)

type TestConfig struct {
	viper   *viper.Viper
	Name    string         `mapstructure:"name" json:"name" yaml:"name" toml:"name"`
	SomeMap map[string]any `mapstructure:"someMap" json:"someMap" yaml:"someMap" toml:"someMap"`
}

func (cfg *TestConfig) Viper() *viper.Viper {
	return cfg.viper
}

type NestedConfig struct {
	viper    *viper.Viper
	Name     string   `mapstructure:"name" json:"name" yaml:"name"`
	Items    []string `mapstructure:"items" json:"items" yaml:"items"`
	Metadata struct {
		Version string `mapstructure:"version" json:"version" yaml:"version"`
		Author  string `mapstructure:"author" json:"author" yaml:"author"`
	} `mapstructure:"metadata" json:"metadata" yaml:"metadata"`
}

func (cfg *NestedConfig) Viper() *viper.Viper {
	return cfg.viper
}

func Test_ConfigBuilder(t *testing.T) {
	tests := []struct {
		name        string
		fileExt     string
		cfg         configv2.Config
		want        configv2.Config
		setupFile   func(string) error
		noFilepath  bool
		wantErr     bool
		wantErrText string
	}{
		{
			name:    "create new json file",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "test-name",
				SomeMap: map[string]any{
					"foo": "bar",
					"bar": false,
				},
			},
			want: &TestConfig{
				Name: "test-name",
				SomeMap: map[string]any{
					"foo": "bar",
					"bar": false,
				},
			},
		},
		{
			name:    "create new yaml file",
			fileExt: "yaml",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "yaml-config",
				SomeMap: map[string]any{
					"key": "value",
				},
			},
			want: &TestConfig{
				Name: "yaml-config",
				SomeMap: map[string]any{
					"key": "value",
				},
			},
		},
		{
			name:    "create new yml file",
			fileExt: "yml",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "yml-config",
			},
			want: &TestConfig{
				Name: "yml-config",
			},
		},
		{
			name:    "create new toml file",
			fileExt: "toml",
			cfg: &TestConfig{
				viper:   viper.New(),
				Name:    "toml-config",
				SomeMap: map[string]any{"enabled": true},
			},
			want: &TestConfig{
				Name:    "toml-config",
				SomeMap: map[string]any{"enabled": true},
			},
		},
		{
			name:    "load existing json file",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
			},
			want: &TestConfig{
				Name: "existing",
				SomeMap: map[string]any{
					"loaded": true,
				},
			},
			setupFile: func(path string) error {
				return os.WriteFile(path, []byte(`{"name":"existing","someMap":{"loaded":true}}`), 0644)
			},
		},
		{
			name:    "load existing yaml file",
			fileExt: "yaml",
			cfg: &TestConfig{
				viper: viper.New(),
			},
			want: &TestConfig{
				Name: "from-yaml",
				SomeMap: map[string]any{
					"yaml": true,
				},
			},
			setupFile: func(path string) error {
				return os.WriteFile(path, []byte("name: from-yaml\nsomeMap:\n  yaml: true\n"), 0644)
			},
		},
		{
			name:    "load existing toml file",
			fileExt: "toml",
			cfg: &TestConfig{
				viper: viper.New(),
			},
			want: &TestConfig{
				Name: "from-toml",
				SomeMap: map[string]any{
					"toml": true,
				},
			},
			setupFile: func(path string) error {
				return os.WriteFile(path, []byte("name = \"from-toml\"\n[someMap]\ntoml = true\n"), 0644)
			},
		},
		{
			name:    "empty config struct",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
			},
			want: &TestConfig{},
		},
		{
			name:    "config with nil map",
			fileExt: "json",
			cfg: &TestConfig{
				viper:   viper.New(),
				Name:    "nil-map",
				SomeMap: nil,
			},
			want: &TestConfig{
				Name:    "nil-map",
				SomeMap: nil,
			},
		},
		{
			name:    "config with empty slice",
			fileExt: "json",
			cfg: &NestedConfig{
				viper: viper.New(),
				Name:  "empty-slice",
				Items: []string{},
			},
			want: &NestedConfig{
				Name:  "empty-slice",
				Items: []string{},
			},
		},
		{
			name:    "nested struct",
			fileExt: "json",
			cfg: func() *NestedConfig {
				cfg := &NestedConfig{
					viper: viper.New(),
					Name:  "nested",
					Items: []string{"a", "b"},
				}
				cfg.Metadata.Version = "1.0"
				cfg.Metadata.Author = "test"
				return cfg
			}(),
			want: func() *NestedConfig {
				cfg := &NestedConfig{
					Name:  "nested",
					Items: []string{"a", "b"},
				}
				cfg.Metadata.Version = "1.0"
				cfg.Metadata.Author = "test"
				return cfg
			}(),
		},
		{
			name:    "unicode values",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "测试-тест-🎉",
				SomeMap: map[string]any{
					"emoji": "🚀",
				},
			},
			want: &TestConfig{
				Name: "测试-тест-🎉",
				SomeMap: map[string]any{
					"emoji": "🚀",
				},
			},
		},
		{
			name:       "missing filepath",
			fileExt:    "json",
			cfg:        &TestConfig{viper: viper.New()},
			noFilepath: true,
			wantErr:    true,
		},
		{
			name:    "corrupted json file",
			fileExt: "json",
			cfg:     &TestConfig{viper: viper.New()},
			setupFile: func(path string) error {
				return os.WriteFile(path, []byte(`{"name": invalid json`), 0644)
			},
			wantErr: true,
		},
		{
			name:    "corrupted yaml file",
			fileExt: "yaml",
			cfg:     &TestConfig{viper: viper.New()},
			setupFile: func(path string) error {
				return os.WriteFile(path, []byte("name: [\n  invalid\nyaml"), 0644)
			},
			wantErr: true,
		},
		{
			name:    "env var override with prefix",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "default",
			},
			want: &TestConfig{
				Name: "from-env",
			},
			setupFile: func(path string) error {
				t.Setenv("TEST_NAME", "from-env")
				return os.WriteFile(path, []byte(`{"name":"default"}`), 0644)
			},
		},
		{
			name:    "automatic env without prefix",
			fileExt: "json",
			cfg: &TestConfig{
				viper: viper.New(),
				Name:  "default",
			},
			want: &TestConfig{
				Name: "env-value",
			},
			setupFile: func(path string) error {
				t.Setenv("NAME", "env-value")
				return os.WriteFile(path, []byte(`{"name":"default"}`), 0644)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfgPath string
			if !tt.noFilepath {
				cfgPath = filepath.Join(t.TempDir(), "config."+tt.fileExt)
				if tt.setupFile != nil {
					if err := tt.setupFile(cfgPath); err != nil {
						t.Fatalf("setupFile failed: %v", err)
					}
				}
			}

			builder := configv2.NewBuilder(tt.cfg)
			if !tt.noFilepath {
				builder = builder.WithFile(cfgPath)
			}

			if tt.name == "env var override with prefix" {
				builder = builder.WithEnvPrefix("TEST").WithAutomaticEnv()
			} else if tt.name == "automatic env without prefix" {
				builder = builder.WithAutomaticEnv()
			}

			gotErr := builder.Build()

			if tt.wantErr {
				if gotErr == nil {
					t.Fatal("Build() succeeded unexpectedly")
				}
				return
			}

			if gotErr != nil {
				t.Errorf("Build() error = %v", gotErr)
				return
			}

			switch want := tt.want.(type) {
			case *TestConfig:
				got := tt.cfg.(*TestConfig)
				if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(TestConfig{}, "viper")); diff != "" {
					t.Errorf("TestConfig mismatch (-want +got):\n%s", diff)
				}
			case *NestedConfig:
				got := tt.cfg.(*NestedConfig)
				if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(NestedConfig{}, "viper")); diff != "" {
					t.Errorf("NestedConfig mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func Test_ConfigBuilder_Watch(t *testing.T) {
	t.Run("detects file change", func(t *testing.T) {
		cfg := &TestConfig{
			viper: viper.New(),
			Name:  "initial",
		}

		cfgPath := filepath.Join(t.TempDir(), "config.json")

		changeCalled := make(chan bool, 1)
		onChange := func() {
			changeCalled <- true
		}

		err := configv2.NewBuilder(cfg).
			WithFile(cfgPath).
			WithWatch(onChange).
			Build()

		if err != nil {
			t.Fatalf("Build() error = %v", err)
		}

		os.WriteFile(cfgPath, []byte(`{"name":"changed"}`), 0644)

		select {
		case <-changeCalled:
		case <-time.After(2 * time.Second):
			t.Error("onChange callback was not called after config file change")
		}
	})

	t.Run("reloads config on file change", func(t *testing.T) {
		cfg := &TestConfig{
			viper: viper.New(),
			Name:  "initial",
			SomeMap: map[string]any{
				"key": "value",
			},
		}

		cfgPath := filepath.Join(t.TempDir(), "config.json")

		reloadComplete := make(chan bool, 1)
		onChange := func() {
			if err := configv2.Load(cfg); err != nil {
				t.Errorf("failed to load on change: %v", err)
			}
			reloadComplete <- true
		}

		err := configv2.NewBuilder(cfg).
			WithFile(cfgPath).
			WithWatch(onChange).
			Build()

		if err != nil {
			t.Fatalf("Build() error = %v", err)
		}

		if cfg.Name != "initial" {
			t.Errorf("initial Name = %q, want %q", cfg.Name, "initial")
		}

		os.WriteFile(cfgPath, []byte(`{"name":"updated","someMap":{"key":"new-value","added":"field"}}`), 0644)

		select {
		case <-reloadComplete:
			if cfg.Name != "updated" {
				t.Errorf("after reload Name = %q, want %q", cfg.Name, "updated")
			}
			if cfg.SomeMap["key"] != "new-value" {
				t.Errorf("after reload SomeMap[key] = %q, want %q", cfg.SomeMap["key"], "new-value")
			}
			if cfg.SomeMap["added"] != "field" {
				t.Errorf("after reload SomeMap[added] = %q, want %q", cfg.SomeMap["added"], "field")
			}
		case <-time.After(2 * time.Second):
			t.Error("config reload did not complete after file change")
		}
	})
}
