package config_test

import (
	"fmt"
	"os"
	"path/filepath"

	"go-manage-files/internal/config"
)

// Example demonstrates basic config initialization with default dracula theme.
func Example() {
	tempDir := os.TempDir()
	configPath := filepath.Join(tempDir, "example-config", "config.json")
	stylesDir := filepath.Join(tempDir, "example-config", "styles")
	os.MkdirAll(stylesDir, 0o755)
	defer os.RemoveAll(filepath.Dir(configPath))

	// Initialize configuration
	if err := config.Init(configPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Theme: %s\n", config.Global.Theme)
	fmt.Printf("Version: %s\n", config.Global.Version)
	// Output:
	// Theme: dracula
	// Version: v0.0.1
}

// ExampleCompareAppVersions demonstrates version comparison for app config.
func ExampleCompareAppVersions() {
	tempDir := os.TempDir()
	configPath := filepath.Join(tempDir, "example-compare", "config.json")
	stylesDir := filepath.Join(tempDir, "example-compare", "styles")
	os.MkdirAll(stylesDir, 0o755)
	defer os.RemoveAll(filepath.Dir(configPath))

	config.Init(configPath)

	// Compare current version with a newer default
	newerDefaults := config.NewAppDefault()
	newerDefaults.Version = "v0.0.2"

	result, _ := config.CompareAppVersions(newerDefaults)
	switch result {
	case -1:
		fmt.Println("Current version is older than defaults")
	case 0:
		fmt.Println("Versions are equal")
	case 1:
		fmt.Println("Current version is newer than defaults")
	}
	// Output:
	// Current version is older than defaults
}

// ExampleCompareStyleVersions demonstrates version comparison for style config.
func ExampleCompareStyleVersions() {
	tempDir := os.TempDir()
	configPath := filepath.Join(tempDir, "example-style", "config.json")
	stylesDir := filepath.Join(tempDir, "example-style", "styles")
	os.MkdirAll(stylesDir, 0o755)
	defer os.RemoveAll(filepath.Dir(configPath))

	config.Init(configPath)

	// Compare current version with a newer default
	newerDefaults := config.NewStyleDefault()
	newerDefaults.Version = "v0.0.2"

	result, _ := config.CompareStyleVersions(newerDefaults)
	switch result {
	case -1:
		fmt.Println("Current style version is older than defaults")
	case 0:
		fmt.Println("Style versions are equal")
	case 1:
		fmt.Println("Current style version is newer than defaults")
	}
	// Output:
	// Current style version is older than defaults
}
