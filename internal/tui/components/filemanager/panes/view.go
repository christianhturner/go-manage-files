package panes

import (
	"charm.land/lipgloss/v2"
)

// GetLayer returns a lipgloss layer for rendering the pane at the specified position
func (m *Model) GetLayer(x, y int) *lipgloss.Layer {
	content := m.style.Render(m.list.View())
	l := lipgloss.NewLayer(content).X(x).Y(y)
	return l
}
