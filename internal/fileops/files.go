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
