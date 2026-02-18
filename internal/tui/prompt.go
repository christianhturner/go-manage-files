package tui

// import (
// 	"go-manage-files/internal/tui/promptmodel"
//
// 	tea "charm.land/bubbletea/v2"
// )
//
// // PromptConfigFileType displays a TUI prompt for selecting config file type.
// // Returns the selected file type ("json", "yaml", or "yml").
// func PromptConfigFileType() string {
// 	choices := []string{"json", "yaml", "yml"}
// 	model := promptmodel.New("Select config file type:", choices)
//
// 	p := tea.NewProgram(model)
// 	finalModel, err := p.Run()
// 	if err != nil {
// 		return "json" // Default fallback
// 	}
//
// 	if m, ok := finalModel.(promptmodel.Model); ok {
// 		result := m.Result()
// 		if result == "" {
// 			return "json" // Default if user quit without selecting
// 		}
// 		return result
// 	}
//
// 	return "json" // Default fallback
// }
