package filemodel

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	s := fmt.Sprintf("Directory: %s\n\n", m.cwd)

	for i, file := range m.files {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		name := file.Name
		typeIndicator := " "
		if file.IsDir {
			typeIndicator = "d"
			name = strings.Join([]string{file.Name, "/"}, "")
		}

		s += fmt.Sprintf("%s %s  %s\n", cursor, typeIndicator /*fileops.FormatSize(file.Size),*/, name)
	}

	s += "\nPress q to quit\n"
	return s
}
