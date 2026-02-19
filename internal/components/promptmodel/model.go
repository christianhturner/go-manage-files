package promptmodel

//
// import (
// 	tea "charm.land/bubbletea/v2"
// )
//
// type Model struct {
// 	prompt  string
// 	choices []string
// 	cursor  int
// 	result  string
// }
//
// func New(prompt string, choices []string) Model {
// 	return Model{
// 		prompt:  prompt,
// 		choices: choices,
// 		cursor:  0,
// 	}
// }
//
// func (m Model) Init() tea.Cmd {
// 	return nil
// }
//
// func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
// 	switch msg := msg.(type) {
// 	case tea.KeyMsg:
// 		switch msg.String() {
// 		case "ctrl+c", "q":
// 			return m, tea.Quit
// 		case "up", "k":
// 			if m.cursor > 0 {
// 				m.cursor--
// 			}
// 		case "down", "j":
// 			if m.cursor < len(m.choices)-1 {
// 				m.cursor++
// 			}
// 		case "enter":
// 			m.result = m.choices[m.cursor]
// 			return m, tea.Quit
// 		}
// 	}
// 	return m, nil
// }
//
// func (m Model) View() string {
// 	s := m.prompt + "\n\n"
// 	for i, choice := range m.choices {
// 		cursor := " "
// 		if m.cursor == i {
// 			cursor = ">"
// 		}
// 		s += cursor + " " + choice + "\n"
// 	}
// 	s += "\nPress q to quit.\n"
// 	return s
// }
//
// func (m Model) Result() string {
// 	return m.result
// }
