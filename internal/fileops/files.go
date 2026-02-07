package fileops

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
