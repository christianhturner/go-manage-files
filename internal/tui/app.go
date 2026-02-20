package tui

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"reflect"

	"go-manage-files/internal/tui/components/filemanager"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	docStyle           = lipgloss.NewStyle().Margin(1, 2)
	viewCycleCount int = 0
)

type focusType int

const (
	focusTypeFile = iota
)

type model struct {
	fileModel  filemanager.Model
	panelFocus focusType
}

func (m *model) View() tea.View {
	viewCycleCount = viewCycleCount + 1
	layers := make([]*lipgloss.Layer, 0, len(m.fileModel.FilePanes))
	w, _ := m.fileModel.GetSize()
	paneWidth := w / len(m.fileModel.FilePanes)

	for i, pane := range m.fileModel.FilePanes {
		layer := pane.GetLayer(i*paneWidth, 0)
		layers = append(layers, layer)
	}

	canvas := lipgloss.NewCanvas(layers...)
	v := tea.NewView(canvas)
	v.AltScreen = true
	return v
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	slog.Debug("model.Update() called", "msgType", reflect.TypeOf(msg))
	switch msg := msg.(type) {
	case filemanager.ChangeDirMsg:
		log.Println("changeDirMsg received")
		m.fileModel.UpdateFocusedListModel(msg.Cwd())
		return m, nil
	case tea.WindowSizeMsg:
		log.Println("WindowSizeMsg received")
		m.fileModel.SetSize(msg.Width, msg.Height)
		return m, nil
	case tea.KeyMsg:
		log.Println("KeyMsg received:", msg.String())
		switch msg.String() {
		case "ctrl+v", "ctrl+h":
			log.Println("split pane pressed:", msg.String())
			filePane := m.fileModel.GetFocusedPane()
			selectedObj := filePane.Objects[filePane.GlobalIndex()]

			targetDir := filePane.Path
			if selectedObj.IsDir {
				targetDir = selectedObj.Path
			}

			cmd, err := m.fileModel.CreateNewFilePane(targetDir)
			if err != nil {
				log.Println("failed to create pane:", err)
				return m, nil
			}

			log.Printf("Created new pane, total panes: %d", len(m.fileModel.FilePanes))

			// Recalculate sizes for all panes
			w, h := m.fileModel.GetSize()
			if w > 0 && h > 0 {
				m.fileModel.SetSize(w, h)
			}

			if err := m.fileModel.FocusNewPane(); err != nil {
				log.Println("failed to focus new pane:", err)
			}
			log.Printf("Focused pane now: %d", m.fileModel.GetFocusedPaneIndex())

			return m, cmd
		case "tab":
			m.fileModel.NextPaneFocus()
			log.Printf("Switched focus to pane: %d", m.fileModel.GetFocusedPaneIndex())
			return m, nil
		case "shift+tab":
			m.fileModel.PrevPaneFocus()
			log.Printf("Switched focus to pane: %d", m.fileModel.GetFocusedPaneIndex())
			return m, nil
		case "enter":
			log.Println("enter pressed")
			return m, m.fileModel.EnterDir()
		case "backspace":
			log.Println("backspace pressed")
			return m, m.fileModel.ExitDir()
		case "ctrl+c", "q":
			log.Println("q/ctrl+c pressed")
			return m, tea.Quit
		default:
			log.Println("unhandled key, passing to list:", msg.String())
		}
	}
	m.fileModel.UpdateFocusedList(msg)
	return m, nil
}

func InitialModel(panelPaths []string, showHidden bool) *model {
	m := &model{
		fileModel:  *filemanager.New(panelPaths, showHidden),
		panelFocus: focusTypeFile,
	}
	return m
}

// Upgrading to Bubbletea V2, here is discussion on doing so https://github.com/charmbracelet/bubbletea/discussions/1374

func Run(dir string) error {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()
	p := tea.NewProgram(InitialModel([]string{dir}, false))
	_, err = p.Run()
	return err
}
