package filemanager

import (
	"fmt"

	"go-manage-files/internal/tui/components/filemanager/panes"
)

const (
	MaxFilePanel = 2
)

type Model struct {
	FilePanes    []panes.Model
	MaxFilePanel int
	focusedPane  int
	width        int
	height       int
}

func (m *Model) GetSize() (width, height int) {
	return m.width, m.height
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.adjustPaneSize()
}

func (m *Model) adjustPaneSize() {
	paneWidth := m.width / len(m.FilePanes)
	for i := range m.FilePanes {
		m.FilePanes[i].SetSize(paneWidth, m.height)
	}
}

func (m *Model) GetFocusedPane() *panes.Model {
	return &m.FilePanes[m.focusedPane]
}

func (m *Model) GetFocusedPaneIndex() int {
	return m.focusedPane
}

func (m *Model) UpdateFocusedListModel(newDir string) {
	m.FilePanes[m.focusedPane].UpdateListModel(newDir)
}

func (m *Model) UpdateFocusedList(msg interface{}) {
	m.FilePanes[m.focusedPane].UpdateList(msg)
}

func (m *Model) FocusNewPane() error {
	return m.SetPaneFocus(len(m.FilePanes) - 1)
}

func (m *Model) NextPaneFocus() int {
	shiftFocus := m.focusedPane + 1
	if shiftFocus >= len(m.FilePanes) {
		shiftFocus = 0
	}
	// Update focused state on all panes
	for idx := range m.FilePanes {
		m.FilePanes[idx].Focused = (idx == shiftFocus)
	}
	m.focusedPane = shiftFocus
	return m.focusedPane
}

func (m *Model) PrevPaneFocus() int {
	shiftFocus := m.focusedPane - 1
	if shiftFocus < 0 {
		shiftFocus = len(m.FilePanes) - 1
	}
	// Update focused state on all panes
	for idx := range m.FilePanes {
		m.FilePanes[idx].Focused = (idx == shiftFocus)
	}
	m.focusedPane = shiftFocus
	return m.focusedPane
}

func (m *Model) SetPaneFocus(i int) error {
	if i < 0 || i >= len(m.FilePanes) {
		return fmt.Errorf("pane focus selection must be between 0 and %d, received %d", len(m.FilePanes)-1, i)
	}
	// Update focused state on all panes
	for idx := range m.FilePanes {
		m.FilePanes[idx].Focused = (idx == i)
	}
	m.focusedPane = i
	return nil
}

func New(panelPaths []string, showHidden bool) *Model {
	m := &Model{
		FilePanes:    make([]panes.Model, MaxFilePanel),
		MaxFilePanel: MaxFilePanel,
	}
	m.FilePanes = panes.FilePanelSlice(panelPaths)
	return m
}

func (m *Model) PanelCount() int {
	return len(m.FilePanes)
}
