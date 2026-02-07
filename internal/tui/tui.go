package tui

import (
	"go-manage-files/internal/tui/filemodel"

	tea "github.com/charmbracelet/bubbletea"
)

func Run(dir string) error {
	p := tea.NewProgram(filemodel.New(dir))
	_, err := p.Run()
	return err
}
