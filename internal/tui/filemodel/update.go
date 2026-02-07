package filemodel

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case changeDirMsg:
		newModel := New(msg.Cwd())
		return newModel, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return m, m.enterDir()
		case "backspace":
			return m, m.exitDir()
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.files)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}
