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
			configPath := filepath.Join(t.TempDir(), "config.json")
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
			t.Log(string(data))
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
			configPath := filepath.Join(t.TempDir(), "config.json")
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
