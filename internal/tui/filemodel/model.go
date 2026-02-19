package filemodel

import (
	"fmt"

	"go-manage-files/internal/tui/filepanes"
)

const (
	MaxFilePanel = 2
)

type Model struct {
	FilePanes    []filepanes.Model
	MaxFilePanel int
	focusedPane  int
	width        int
	height       int
}

func (m *Model) GetFocusedPane() filepanes.Model {
	return m.FilePanes[m.focusedPane]
}

func (m *Model) GetFocusedPaneIndex() int {
	return m.focusedPane
}

func (m *Model) NextPaneFocus() int {
	shiftFocus := m.focusedPane + 1
	if shiftFocus >= len(m.FilePanes) {
		shiftFocus = 0
	}
	m.focusedPane = shiftFocus
	return m.focusedPane
}

func (m *Model) PrevPaneFocus() int {
	shiftFocus := m.focusedPane - 1
	if shiftFocus < 0 {
		shiftFocus = len(m.FilePanes) - 1
	}
	m.focusedPane = shiftFocus
	return m.focusedPane
}

func (m *Model) SetPaneFocus(i int) error {
	if i < 0 || i >= len(m.FilePanes) {
		return fmt.Errorf("pane focus selection must be between 0 and %d, received %d", len(m.FilePanes)-1, i)
	}
	m.focusedPane = i
	return nil
}

func New(panelPaths []string, showHidden bool) *Model {
	m := &Model{
		FilePanes:    make([]filepanes.Model, MaxFilePanel),
		MaxFilePanel: MaxFilePanel,
	}
	m.FilePanes = filepanes.FilePanelSlice(panelPaths)
	return m
}

func (m *Model) PanelCount() int {
	return len(m.FilePanes)
}
