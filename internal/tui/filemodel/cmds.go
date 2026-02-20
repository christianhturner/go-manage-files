package filemodel

import (
	"fmt"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
)

type ChangeDirMsg struct{ newDir string }

func (d ChangeDirMsg) Cwd() string { return d.newDir }

type ErrMsg struct{ err error }

func (e ErrMsg) Error() string { return e.err.Error() }

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) ProcessNewPane() tea.Cmd {
	// perform actions to the model if needed
	return nil
}

func (m *Model) ExitDir() tea.Cmd {
	return func() tea.Msg {
		// Bounds check in case panes changed
		if m.focusedPane >= len(m.FilePanes) {
			return ErrMsg{err: fmt.Errorf("invalid pane index")}
		}
		filePane := &m.FilePanes[m.focusedPane]
		parentDir := filepath.Dir(filePane.Path)
		if parentDir == filePane.Path {
			return ErrMsg{err: fmt.Errorf("already at root directory")}
		}
		return ChangeDirMsg{newDir: parentDir}
	}
}

func (m *Model) EnterDir() tea.Cmd {
	return func() tea.Msg {
		// Bounds check in case panes changed
		if m.focusedPane >= len(m.FilePanes) {
			return ErrMsg{err: fmt.Errorf("invalid pane index")}
		}
		filePane := &m.FilePanes[m.focusedPane]
		fileInfo := filePane.Objects[filePane.GlobalIndex()]
		if !fileInfo.IsDir {
			return ErrMsg{err: fmt.Errorf("%s isn't a directory", fileInfo.Name)}
		}
		return ChangeDirMsg{newDir: filepath.Join(filePane.Path, fileInfo.Name)}
	}
}
