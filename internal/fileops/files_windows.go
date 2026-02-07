//go:build windows

package fileops

import (
	"os"
	"syscall"
)

// isHidden checks if a file has the hidden attribute on Windows
func isHidden(name, path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	if sys := info.Sys(); sys != nil {
		if stat, ok := sys.(*syscall.Win32FileAttributeData); ok {
			return stat.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
		}
	}
	return false
}
