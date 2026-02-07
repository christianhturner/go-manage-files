//go:build !windows

package fileops_test

import (
	"os"
	"path/filepath"
	"testing"

	"go-manage-files/internal/fileops"
)

func TestFileInfo_IsHidden_Unix(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     bool
	}{
		{
			name:     "dotfile is hidden",
			filename: ".hidden",
			want:     true,
		},
		{
			name:     "regular file is not hidden",
			filename: "visible.txt",
			want:     false,
		},
		{
			name:     "dotfile with extension",
			filename: ".gitignore",
			want:     true,
		},
		{
			name:     "file starting with dot in name",
			filename: "not.hidden",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			createTestFile(t, tmpDir, tt.filename, []byte("test"))

			files, err := fileops.List(tmpDir)
			if err != nil {
				t.Fatalf("List() failed: %v", err)
			}

			if len(files) != 1 {
				t.Fatalf("expected 1 file, got %d", len(files))
			}

			got := files[0].IsHidden()
			if got != tt.want {
				t.Errorf("IsHidden() = %v, want %v for file %q", got, tt.want, tt.filename)
			}
		})
	}
}

func TestFileInfo_IsHidden_UnixDirectories(t *testing.T) {
	tmpDir := t.TempDir()

	// Create hidden directory
	hiddenDir := filepath.Join(tmpDir, ".hidden_dir")
	if err := os.Mkdir(hiddenDir, 0o755); err != nil {
		t.Fatalf("failed to create hidden dir: %v", err)
	}

	// Create visible directory
	visibleDir := filepath.Join(tmpDir, "visible_dir")
	if err := os.Mkdir(visibleDir, 0o755); err != nil {
		t.Fatalf("failed to create visible dir: %v", err)
	}

	files, err := fileops.List(tmpDir)
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}

	for _, file := range files {
		if file.Name == ".hidden_dir" {
			if !file.IsHidden() {
				t.Error("expected .hidden_dir to be hidden")
			}
		}
		if file.Name == "visible_dir" {
			if file.IsHidden() {
				t.Error("expected visible_dir to not be hidden")
			}
		}
	}
}
