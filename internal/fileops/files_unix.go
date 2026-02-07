//go:build !windows

package fileops

import "strings"

// isHidden checks if a file is hidden on Unix-like system (files and dir starting with .)
func isHidden(name, path string) bool {
	return strings.HasPrefix(name, ".")
}
