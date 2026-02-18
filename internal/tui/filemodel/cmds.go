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

func (m Model) exitDir() tea.Cmd {
	return func() tea.Msg {
		parentDir := filepath.Dir(m.cwd)
		if parentDir == m.cwd {
			return errMsg{err: fmt.Errorf("already at root directory")}
		}
		return changeDirMsg{newDir: parentDir}
	}
}

func (m Model) enterDir() tea.Cmd {
	return func() tea.Msg {
		fileInfo := m.files[m.list.GlobalIndex()]
		if !fileInfo.IsDir {
			return errMsg{err: fmt.Errorf("%s isn't a directory", fileInfo.Name)}
		}
		return changeDirMsg{newDir: filepath.Join(m.cwd, fileInfo.Name)}
	}
}
