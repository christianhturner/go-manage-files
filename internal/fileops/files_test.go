package fileops_test

import (
	"os"
	"path/filepath"
	"testing"
)

// Shared test helper functions that work on all platforms
func createTestFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	return path
}
