package fileops_test

import (
	"os"
	"path/filepath"
	"testing"

	"go-manage-files/internal/fileops"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestList(t *testing.T) {
	tests := []struct {
		name  string
		setup func(tmpDir string)
		// starts at t.TempDir and will be joined with filepath.Join(t.TempDir, path)
		path string
		// Our test ignores ModTime and size, and files should sort on fileName to
		// mimic os.ReadDir
		want    func(tmpDir string) []fileops.FileInfo
		wantErr bool
	}{
		{
			name: "Basic directory listing",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, "file1.txt"), []byte("test"), 0o644)
				_ = os.WriteFile(filepath.Join(tmpDir, "file2.txt"), []byte("test"), 0o644)
				_ = os.Mkdir(filepath.Join(tmpDir, "testDir"), 0o755)
			},
			path: "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: "file1.txt", Path: filepath.Join(tmpDir, "file1.txt"), IsDir: false},
					{Name: "file2.txt", Path: filepath.Join(tmpDir, "file2.txt"), IsDir: false},
					{Name: "testDir", Path: filepath.Join(tmpDir, "testDir"), IsDir: true},
				}
			},
			wantErr: false,
		},
		{
			name:  "Empty directory",
			setup: func(tmpDir string) {},
			path:  "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{}
			},
			wantErr: false,
		},
		{
			name:  "Non-existent directory",
			setup: func(tmpDir string) {},
			path:  "does-not-exist",
			want: func(tmpDir string) []fileops.FileInfo {
				return nil
			},
			wantErr: true,
		},
		{
			name: "Path is a file",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte("test"), 0o644)
			},
			path: "file.txt",
			want: func(tmpDir string) []fileops.FileInfo {
				return nil
			},
			wantErr: true,
		},
		{
			name: "Hidden files",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, ".hidden"), []byte("test"), 0o644)
				_ = os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("test"), 0o644)
			},
			path: "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: ".hidden", Path: filepath.Join(tmpDir, ".hidden"), IsDir: false},
					{Name: "visible.txt", Path: filepath.Join(tmpDir, "visible.txt"), IsDir: false},
				}
			},
			wantErr: false,
		},
		{
			name: "Nested directories",
			setup: func(tmpDir string) {
				_ = os.MkdirAll(filepath.Join(tmpDir, "dir1/subdir"), 0o755)
				_ = os.WriteFile(filepath.Join(tmpDir, "dir1/file.txt"), []byte("test"), 0o644)
			},
			path: "dir1",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: "file.txt", Path: filepath.Join(tmpDir, "dir1", "file.txt"), IsDir: false},
					{Name: "subdir", Path: filepath.Join(tmpDir, "dir1", "subdir"), IsDir: true},
				}
			},
			wantErr: false,
		},
		{
			name: "Special characters in filenames",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, "file with spaces.txt"), []byte("test"), 0o644)
				_ = os.WriteFile(filepath.Join(tmpDir, "file-with-dashes.txt"), []byte("test"), 0o644)
				_ = os.WriteFile(filepath.Join(tmpDir, "file_underscore.txt"), []byte("test"), 0o644)
			},
			path: "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: "file with spaces.txt", Path: filepath.Join(tmpDir, "file with spaces.txt"), IsDir: false},
					{Name: "file-with-dashes.txt", Path: filepath.Join(tmpDir, "file-with-dashes.txt"), IsDir: false},
					{Name: "file_underscore.txt", Path: filepath.Join(tmpDir, "file_underscore.txt"), IsDir: false},
				}
			},
			wantErr: false,
		},
		{
			name: "Zero-byte files",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, "empty.txt"), []byte(""), 0o644)
				_ = os.WriteFile(filepath.Join(tmpDir, "nonempty.txt"), []byte("data"), 0o644)
			},
			path: "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: "empty.txt", Path: filepath.Join(tmpDir, "empty.txt"), IsDir: false},
					{Name: "nonempty.txt", Path: filepath.Join(tmpDir, "nonempty.txt"), IsDir: false},
				}
			},
			wantErr: false,
		},
		{
			name: "Symlinks",
			setup: func(tmpDir string) {
				_ = os.WriteFile(filepath.Join(tmpDir, "target.txt"), []byte("test"), 0o644)
				_ = os.Symlink(filepath.Join(tmpDir, "target.txt"), filepath.Join(tmpDir, "link.txt"))
			},
			path: "",
			want: func(tmpDir string) []fileops.FileInfo {
				return []fileops.FileInfo{
					{Name: "link.txt", Path: filepath.Join(tmpDir, "link.txt"), IsDir: false, IsLink: true},
					{Name: "target.txt", Path: filepath.Join(tmpDir, "target.txt"), IsDir: false, IsLink: false},
				}
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := filepath.Join(tmpDir, tt.path)

			tt.setup(tmpDir)

			got, gotErr := fileops.List(path)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("List() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("List() succeeded unexpectedly")
			}
			want := tt.want(tmpDir)
			if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(fileops.FileInfo{}, "ModTime", "Size", "LinkTarget")); diff != "" {
				t.Errorf("[]FileInfo{} mismatch (-want +got):\n%s", diff)
			}
			for i, file := range got {
				if file.IsLink {
					if file.LinkTarget == "" {
						t.Errorf("[]FileInfo[%d].IsLink is true, and LinkTarget should not equal empty string", i)
					}
				}
			}
		})
	}
}
