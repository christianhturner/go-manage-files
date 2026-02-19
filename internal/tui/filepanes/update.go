package filepanes

import (
	"log/slog"
	"reflect"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) UpdateList(msg tea.Msg) tea.Cmd {
	slog.Debug("UpdateList() called,", "msgType", reflect.TypeOf(msg))
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *Model) UpdateListModel(newPath string) tea.Cmd {
	m.Path = newPath
	m.Objects = getObjectsFromFileOpsList(newPath)
	cmd := m.list.SetItems(convertFileEntriesToList(m.Objects))
	m.RenderList()
	return cmd
}

func (m *Model) RenderList() {
	h, v := m.style.GetFrameSize()
	m.list.SetSize(m.list.Width()+h, m.list.Height()+v)
	m.list.Title = m.Path
}
