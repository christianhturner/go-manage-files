package fileops

import (
	"fmt"
)

type FileInfo struct {
	Name       string
	Path       string
	Size       int64
	IsDir      bool
	IsLink     bool
	LinkTarget string
	ModTime    int64
}

// IsHidden returns true if the file is hidden according to OS conventions
func (f FileInfo) IsHidden() bool {
	return isHidden(f.Name, f.Path)
}

func Find(name string, files []FileInfo) (*FileInfo, error) {
	var file *FileInfo

	for _, fileInfo := range files {
		if fileInfo.Name == name {
			file = &fileInfo
			break
		}
		continue
	}
	if file == nil {
		return nil, fmt.Errorf("file %s, not found", name)
	}
	return file, nil
}
