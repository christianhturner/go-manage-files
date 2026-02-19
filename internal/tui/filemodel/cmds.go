package filemodel

import (
	"fmt"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
)

type changeDirMsg struct{ newDir string }

func (d changeDirMsg) Cwd() string { return d.newDir }

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) processNewPane() tea.Cmd {
	// perform actions to the model if needed
	return nil
}

func (m *Model) exitDir() tea.Cmd {
	return func() tea.Msg {
		// Bounds check in case panes changed
		if m.focusedPane >= len(m.FilePanes) {
			return errMsg{err: fmt.Errorf("invalid pane index")}
		}
		filePane := &m.FilePanes[m.focusedPane]
		parentDir := filepath.Dir(filePane.Path)
		if parentDir == filePane.Path {
			return errMsg{err: fmt.Errorf("already at root directory")}
		}
		return changeDirMsg{newDir: parentDir}
	}
}

func (m *Model) enterDir() tea.Cmd {
	return func() tea.Msg {
		// Bounds check in case panes changed
		if m.focusedPane >= len(m.FilePanes) {
			return errMsg{err: fmt.Errorf("invalid pane index")}
		}
		filePane := &m.FilePanes[m.focusedPane]
		fileInfo := filePane.Objects[filePane.GlobalIndex()]
		if !fileInfo.IsDir {
			return errMsg{err: fmt.Errorf("%s isn't a directory", fileInfo.Name)}
		}
		return changeDirMsg{newDir: filepath.Join(filePane.Path, fileInfo.Name)}
	}
}
