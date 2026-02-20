package filemodel

import (
	"fmt"
	"os"

	"go-manage-files/internal/tui/filepanes"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	docStyle           = lipgloss.NewStyle().Margin(1, 2)
	viewCycleCount int = 0
)

func (m *Model) CreateNewFilePane(dir string) (tea.Cmd, error) {
	if m.PanelCount() >= m.MaxFilePanel {
		return nil, fmt.Errorf("cannot create new file pane, current count equals max, %d", m.PanelCount())
	}

	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("cannot access dir : %s", dir)
	}

	m.FilePanes = append(m.FilePanes, filepanes.New(dir, false))
	return m.ProcessNewPane(), nil
}
