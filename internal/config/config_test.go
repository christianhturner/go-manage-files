package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"go-manage-files/internal/config"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "test initializing global config",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			configPath := filepath.Join(tempDir, "config.json")
			stylesDir := filepath.Join(tempDir, "styles")
			if err := os.MkdirAll(stylesDir, 0o755); err != nil {
				t.Fatalf("failed to create styles dir: %v", err)
			}

			gotErr := config.Init(configPath)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Init() failed:%v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Init() succeeded unexpectedly")
			}

			// Verify config.json was created
			data, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("failed to read config: %v", err)
			}
			t.Logf("config.json: %s", string(data))

			// Verify dracula.json was created
			draculaPath := filepath.Join(stylesDir, "dracula.json")
			styleData, err := os.ReadFile(draculaPath)
			if err != nil {
				t.Fatalf("failed to read dracula style: %v", err)
			}
			t.Logf("dracula.json: %s", string(styleData))
		})
	}
}

func TestInit_filealreadyexists(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "test initializing global config_file already exists",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			configPath := filepath.Join(tempDir, "config.json")
			stylesDir := filepath.Join(tempDir, "styles")
			if err := os.MkdirAll(stylesDir, 0o755); err != nil {
				t.Fatalf("failed to create styles dir: %v", err)
			}

			// Create existing config file
			err := os.WriteFile(configPath,
				[]byte(`{"spaces": [ {"name": "initial test space"}]}`), 0o644)
			if err != nil {
				t.Errorf("WriteFile() failed %v", err)
			}
			initialData, _ := os.ReadFile(configPath)

			gotErr := config.Init(configPath)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Init() failed:%v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Init() succeeded unexpectedly")
			}

			data, _ := os.ReadFile(configPath)
			if string(initialData) != string(data) {
				t.Errorf("initialData: %s\n should match data: %s", initialData, data)
			}
		})
	}
}

func TestInit_customThemeExists(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	stylesDir := filepath.Join(tempDir, "styles")
	if err := os.MkdirAll(stylesDir, 0o755); err != nil {
		t.Fatalf("failed to create styles dir: %v", err)
	}

	// Create config with custom theme
	customTheme := "myStyle"
	configData := `{"version": "v0.0.1", "spaces": [], "theme": "myStyle"}`
	if err := os.WriteFile(configPath, []byte(configData), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	// Create custom theme file
	customStylePath := filepath.Join(stylesDir, customTheme+".json")
	styleData := `{"version": "v0.0.1", "colorPallete": {"backgroundColor": {"red": 255, "green": 0, "blue": 0, "alpha": 255}}}`
	if err := os.WriteFile(customStylePath, []byte(styleData), 0o644); err != nil {
		t.Fatalf("failed to write custom style: %v", err)
	}

	// Init should succeed
	if err := config.Init(configPath); err != nil {
		t.Errorf("Init() failed with custom theme: %v", err)
	}

	// Verify custom theme was loaded
	if config.Global.Theme != customTheme {
		t.Errorf("expected theme %q, got %q", customTheme, config.Global.Theme)
	}
}

func TestInit_customThemeMissing(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	stylesDir := filepath.Join(tempDir, "styles")
	if err := os.MkdirAll(stylesDir, 0o755); err != nil {
		t.Fatalf("failed to create styles dir: %v", err)
	}

	// Create config with custom theme that doesn't exist
	configData := `{"version": "v0.0.1", "spaces": [], "theme": "nonexistent"}`
	if err := os.WriteFile(configPath, []byte(configData), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	// Init should fail because custom theme file doesn't exist
	err := config.Init(configPath)
	if err == nil {
		t.Error("Init() should have failed with missing custom theme")
	}
	t.Logf("Expected error: %v", err)
}

func TestInit_draculaThemeCreated(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	stylesDir := filepath.Join(tempDir, "styles")
	if err := os.MkdirAll(stylesDir, 0o755); err != nil {
		t.Fatalf("failed to create styles dir: %v", err)
	}

	// Init with default (dracula) theme
	if err := config.Init(configPath); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Verify dracula.json was created
	draculaPath := filepath.Join(stylesDir, "dracula.json")
	if _, err := os.Stat(draculaPath); os.IsNotExist(err) {
		t.Error("dracula.json was not created")
	}

	// Verify config has dracula theme
	if config.Global.Theme != "dracula" {
		t.Errorf("expected theme 'dracula', got %q", config.Global.Theme)
	}
}

func TestCompareVersions_AppConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	stylesDir := filepath.Join(tempDir, "styles")
	if err := os.MkdirAll(stylesDir, 0o755); err != nil {
		t.Fatalf("failed to create styles dir: %v", err)
	}

	if err := config.Init(configPath); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	tests := []struct {
		name           string
		defaultVersion string
		want           int
		wantErr        bool
	}{
		{
			name:           "same version",
			defaultVersion: "v0.0.1",
			want:           0,
			wantErr:        false,
		},
		{
			name:           "default newer",
			defaultVersion: "v0.0.2",
			want:           -1,
			wantErr:        false,
		},
		{
			name:           "default older",
			defaultVersion: "v0.0.0",
			want:           1,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := config.NewAppDefault()
			defaults.Version = tt.defaultVersion
			got, err := config.CompareAppVersions(defaults)
			if (err != nil) != tt.wantErr {
				t.Errorf("CompareAppVersions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("CompareAppVersions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompareVersions_StyleConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	stylesDir := filepath.Join(tempDir, "styles")
	if err := os.MkdirAll(stylesDir, 0o755); err != nil {
		t.Fatalf("failed to create styles dir: %v", err)
	}

	if err := config.Init(configPath); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	tests := []struct {
		name           string
		defaultVersion string
		want           int
		wantErr        bool
	}{
		{
			name:           "same version",
			defaultVersion: "v0.0.1",
			want:           0,
			wantErr:        false,
		},
		{
			name:           "default newer",
			defaultVersion: "v0.0.2",
			want:           -1,
			wantErr:        false,
		},
		{
			name:           "default older",
			defaultVersion: "v0.0.0",
			want:           1,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := config.NewStyleDefault()
			defaults.Version = tt.defaultVersion
			got, err := config.CompareStyleVersions(defaults)
			if (err != nil) != tt.wantErr {
				t.Errorf("CompareStyleVersions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("CompareStyleVersions() = %v, want %v", got, tt.want)
			}
		})
	}
}
