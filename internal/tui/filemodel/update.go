package filemodel

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	docStyle           = lipgloss.NewStyle().Margin(1, 2)
	viewCycleCount int = 0
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	log.Println("Update occurred within viewCycleCount: ", viewCycleCount)

	switch msg := msg.(type) {
	case changeDirMsg:
		log.Println("changeDirMsg received")
		newModel := New(msg.Cwd())
		h, v := docStyle.GetFrameSize()
		newModel.list.SetSize(m.list.Width()+h, m.list.Height()+v)
		return newModel, nil
	case tea.WindowSizeMsg:
		log.Println("WindowSizeMsg received")
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	case tea.KeyMsg:
		log.Println("KeyMsg received")
		switch msg.String() {
		case "enter":
			log.Println("enter pressed")
			return m, m.enterDir()
		case "backspace":
			log.Println("backspace pressed")
			return m, m.exitDir()
		case "ctrl+c", "q":
			log.Println("q/ctrl+c pressed")
			return m, tea.Quit
		}
	}

	// Delegate to list's Update
	m.list, cmd = m.list.Update(msg)
	log.Println("exit m.list.Update directive")
	return m, cmd
}

func (m Model) View() tea.View {
	content := docStyle.Render(m.list.View())
	viewCycleCount = viewCycleCount + 1
	log.Println("View cycle: ", viewCycleCount)

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
