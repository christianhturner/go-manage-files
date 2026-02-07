//go:build windows

package fileops_test

import (
	"syscall"
	"testing"

	"go-manage-files/internal/fileops"
)

func TestFileInfo_IsHidden_Windows(t *testing.T) {
	tests := []struct {
		name      string
		filename  string
		setHidden bool
		want      bool
	}{
		{
			name:      "file with hidden attribute",
			filename:  "hidden.txt",
			setHidden: true,
			want:      true,
		},
		{
			name:      "file without hidden attribute",
			filename:  "visible.txt",
			setHidden: false,
			want:      false,
		},
		{
			name:      "dotfile without hidden attribute",
			filename:  ".config",
			setHidden: false,
			want:      false, // On Windows, dotfiles aren't hidden unless attribute is set
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := createTestFile(t, tmpDir, tt.filename, []byte("test"))

			// Set hidden attribute if needed
			if tt.setHidden {
				if err := setHiddenAttribute(path); err != nil {
					t.Fatalf("failed to set hidden attribute: %v", err)
				}
			}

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

// Helper to set Windows hidden attribute
func setHiddenAttribute(path string) error {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	attrs, err := syscall.GetFileAttributes(pathPtr)
	if err != nil {
		return err
	}

	return syscall.SetFileAttributes(pathPtr, attrs|syscall.FILE_ATTRIBUTE_HIDDEN)
}
