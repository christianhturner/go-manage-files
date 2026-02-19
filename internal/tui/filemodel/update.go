package filemodel

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"reflect"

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
	return m.processNewPane(), nil
}

// refactor to a top level application most likely

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	slog.Debug("model.Update() called", "msgType", reflect.TypeOf(msg))
	switch msg := msg.(type) {
	case changeDirMsg:
		log.Println("changeDirMsg received")
		m.FilePanes[m.focusedPane].UpdateListModel(msg.Cwd())
		return m, nil
	case tea.WindowSizeMsg:
		log.Println("WindowSizeMsg received")
		m.width = msg.Width
		m.height = msg.Height

		// Divide width among panes
		paneWidth := msg.Width / len(m.FilePanes)
		for i := range m.FilePanes {
			m.FilePanes[i].SetSize(paneWidth, msg.Height)
		}
		return m, nil
	case tea.KeyMsg:
		log.Println("KeyMsg received:", msg.String())
		switch msg.String() {
		case "ctrl+v", "ctrl+h":
			log.Println("split pane pressed:", msg.String())
			filePane := &m.FilePanes[m.focusedPane]
			selectedObj := filePane.Objects[filePane.GlobalIndex()]
			
			// Use selected directory, or current directory if file is selected
			targetDir := filePane.Path
			if selectedObj.IsDir {
				targetDir = selectedObj.Path
			}
			
			cmd, err := m.CreateNewFilePane(targetDir)
			if err != nil {
				log.Println("failed to create pane:", err)
				return m, nil
			}
			
			log.Printf("Created new pane, total panes: %d", len(m.FilePanes))
			
			// Switch focus to new pane
			m.focusedPane = len(m.FilePanes) - 1
			log.Printf("Focused pane now: %d", m.focusedPane)
			
			// Recalculate pane sizes
			if m.width > 0 && m.height > 0 {
				paneWidth := m.width / len(m.FilePanes)
				for i := range m.FilePanes {
					m.FilePanes[i].SetSize(paneWidth, m.height)
				}
				log.Printf("Resized panes to width: %d", paneWidth)
			}
			return m, cmd
		case "tab":
			m.NextPaneFocus()
			log.Printf("Switched focus to pane: %d", m.focusedPane)
			return m, nil
		case "shift+tab":
			m.PrevPaneFocus()
			log.Printf("Switched focus to pane: %d", m.focusedPane)
			return m, nil
		case "enter":
			log.Println("enter pressed")
			return m, m.enterDir()
		case "backspace":
			log.Println("backspace pressed")
			return m, m.exitDir()
		case "ctrl+c", "q":
			log.Println("q/ctrl+c pressed")
			return m, tea.Quit
		default:
			log.Println("unhandled key, passing to list:", msg.String())
		}
	}
	// Update the pane directly in the slice so changes persist
	cmd := m.FilePanes[m.focusedPane].UpdateList(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	viewCycleCount = viewCycleCount + 1
	log.Println("View cycle: ", viewCycleCount)
	
	layers := make([]*lipgloss.Layer, 0, len(m.FilePanes))
	paneWidth := m.width / len(m.FilePanes)
	
	for i, pane := range m.FilePanes {
		// Position layers side by side
		layer := pane.GetLayer(i*paneWidth, 0)
		layers = append(layers, layer)
	}

	canvas := lipgloss.NewCanvas(layers...)
	v := tea.NewView(canvas)
	v.AltScreen = true
	return v
}
