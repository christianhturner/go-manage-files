package filemodel

import "go-manage-files/internal/fileops"

type Model struct {
	cwd    string
	files  []fileops.FileInfo
	cursor int
	err    error
}

func New(dir string) Model {
	files, err := fileops.List(dir)
	return Model{
		cwd:    dir,
		files:  files,
		cursor: 0,
		err:    err,
	}
}
