package service

import (
	"go-manage-files/internal/fileops"
)

type FileService struct{}

func NewFileService() *FileService {
	return &FileService{}
}

func (s *FileService) ListFiles(path string) ([]fileops.FileInfo, error) {
	return fileops.List(path)
}
