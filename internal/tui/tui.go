package tui

import (
	"fmt"
	"os"

	"go-manage-files/internal/tui/filemodel"

	tea "charm.land/bubbletea/v2"
)

// Upgrading to Bubbletea V2, here is discussion on doing so https://github.com/charmbracelet/bubbletea/discussions/1374

func Run(dir string) error {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()
	p := tea.NewProgram(filemodel.New([]string{dir}, false))
	_, err = p.Run()
	return err
}
