package filemodel

import (
	"fmt"
	"strings"
	"time"

	"go-manage-files/internal/fileops"

	"charm.land/bubbles/v2/list"
)

type item struct {
	title       string
	description string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title }

type Model struct {
	cwd   string
	list  list.Model
	files []fileops.FileInfo
	err   error
}

func convertFileEntriesToList(files []fileops.FileInfo) []list.Item {
	var list []list.Item
	for _, file := range files {
		var fileName strings.Builder
		var description strings.Builder
		// description := ""
		description.WriteString("")
		_, _ = fileName.WriteString(file.Name)
		// fileName := file.Name
		if file.IsDir {
			_, _ = fileName.WriteString("/")
		}
		if file.IsLink {
			_, _ = fmt.Fprintf(&fileName, " → %s", file.LinkTarget)
		}
		_, _ = fmt.Fprintf(&description, "%s | %d bytes", time.Unix(file.ModTime, 0).Local().String(), file.Size)
		fileItem := item{title: fileName.String(), description: description.String()}
		list = append(list, fileItem)
	}
	return list
}

func New(dir string) Model {
	files, err := fileops.List(dir)
	fileList := convertFileEntriesToList(files)
	fileModel := Model{
		cwd:   dir,
		list:  list.New(fileList, list.NewDefaultDelegate(), 0, 0),
		files: files,
		err:   err,
	}

	fileModel.list.Title = fileModel.cwd

	return fileModel
}
