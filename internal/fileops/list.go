package fileops

import (
	"io/fs"
	"os"
	"path/filepath"
)

func List(path string) ([]FileInfo, error) {
	var err error
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	files := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())
		if err != nil {
			// add debug logging once implemented
			continue
		}

		fileInfo := FileInfo{
			Name:  entry.Name(),
			Path:  filepath.Join(path, entry.Name()),
			IsDir: entry.IsDir(),
		}

		if entry.Type()&fs.ModeSymlink != 0 {
			fileInfo.IsLink = true
			if target, err := os.Readlink(fullPath); err == nil {
				fileInfo.LinkTarget = target
			}
		}

		if info, err := entry.Info(); err == nil {
			fileInfo.Size = info.Size()
			fileInfo.ModTime = info.ModTime().Unix()
		}

		files = append(files, fileInfo)
	}
	return files, nil
}
