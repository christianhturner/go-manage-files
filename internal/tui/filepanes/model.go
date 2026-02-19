package filepanes

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"go-manage-files/internal/fileops"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	MinHeight = 4
	MinWidth  = 18
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item struct {
	title       string
	description string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title }

func (m Model) Init() tea.Cmd {
	return nil
}

type Model struct {
	cursor  int
	index   int
	Focused bool
	Path    string
	Objects []Object
	list    list.Model
	style   lipgloss.Style

	width  int
	height int
}

type Object struct {
	Name  string
	Path  string
	IsDir bool
	Info  fileops.FileInfo
}

func (m *Model) GlobalIndex() int {
	return m.list.GlobalIndex()
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width, height)
}

func (m *Model) GetSize() (width, height int) {
	return m.width, m.height
}

func getObjectsFromFileOpsList(path string) []Object {
	files, err := fileops.List(path)
	if err != nil {
		// for now let's crash program if this error occurs
		log.Fatal(err)
		os.Exit(1)
	}
	objects := make([]Object, 0, len(files))
	for _, file := range files {
		object := Object{
			Name:  file.Name,
			Path:  file.Path,
			IsDir: file.IsDir,
			Info:  file,
		}
		objects = append(objects, object)
	}
	return objects
}

func convertFileEntriesToList(files []Object) []list.Item {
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
		if file.Info.IsLink {
			_, _ = fmt.Fprintf(&fileName, " → %s", file.Info.LinkTarget)
		}
		_, _ = fmt.Fprintf(&description, "%s | %d bytes", time.Unix(file.Info.ModTime, 0).Local().String(), file.Info.Size)
		fileItem := item{title: fileName.String(), description: description.String()}
		list = append(list, fileItem)
	}
	return list
}

func New(path string, focused bool) Model {
	m := Model{
		cursor:  0,
		index:   0,
		Path:    path,
		Focused: focused,
		Objects: getObjectsFromFileOpsList(path),
		style:   docStyle,
	}
	m.list = list.New(convertFileEntriesToList(m.Objects), list.NewDefaultDelegate(), 0, 0)
	m.RenderList()
	return m
}

func (m *Model) UpdateListModel(newPath string) tea.Cmd {
	m.Path = newPath
	m.Objects = getObjectsFromFileOpsList(newPath)
	cmd := m.list.SetItems(convertFileEntriesToList(m.Objects))
	m.RenderList()
	return cmd
}

func (m *Model) RenderList() {
	h, v := m.style.GetFrameSize()
	m.list.SetSize(m.list.Width()+h, m.list.Height()+v)
	m.list.Title = m.Path
}

func (m *Model) GetLayer(x, y int) *lipgloss.Layer {
	content := m.style.Render(m.list.View())
	l := lipgloss.NewLayer(content).X(x).Y(y)
	return l
}

func (m *Model) UpdateList(msg tea.Msg) tea.Cmd {
	slog.Debug("UpdateList() called,", "msgType", reflect.TypeOf(msg))
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func FilePanelSlice(paths []string) []Model {
	res := make([]Model, len(paths))
	for i := range paths {
		focued := i == 0
		res[i] = defaultFilePane(paths[i], focued)
	}
	return res
}

func defaultFilePane(path string, focused bool) Model {
	if stat, err := os.Stat(path); err == nil && !stat.IsDir() {
		path = filepath.Dir(path)
	}
	return New(path, focused)
}
