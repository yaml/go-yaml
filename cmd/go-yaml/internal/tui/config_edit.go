package tui

import (
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *tuiModel) editConfig() tea.Cmd {
	return tea.ExecProcess(exec.Command("vim", ".go-yaml/session.yaml"),
		func(err error) tea.Msg { return tuiEditorDone{err, 2} })
}

func (m *tuiModel) finishConfigEdit(err error) tea.Cmd {
	previous := m.config.Value()
	if err == nil {
		var data []byte
		data, err = os.ReadFile(".go-yaml/session.yaml")
		if err == nil {
			m.config.SetValue(string(data))
			_, err = m.session()
		}
	}
	if err != nil {
		m.config.SetValue(previous)
		m.configEditError = err.Error()
		m.configEditDiscard = false
		return nil
	}
	m.configEditError = ""
	m.syncControls()
	m.resize()
	if err = m.save(); err != nil {
		m.config.SetValue(previous)
		m.syncControls()
		m.resize()
		m.configEditError = err.Error()
		return nil
	}
	m.status = "Configuration updated"
	return nil
}

func (m *tuiModel) configEditKey(key string) tea.Cmd {
	switch key {
	case "tab", "shift+tab", "left", "right":
		m.configEditDiscard = !m.configEditDiscard
	case "r", tuiPaneEditKey:
		return m.editConfig()
	case "d":
		return m.discardConfigEdit()
	case "enter", " ":
		if m.configEditDiscard {
			return m.discardConfigEdit()
		}
		return m.editConfig()
	}
	return nil
}

func (m *tuiModel) discardConfigEdit() tea.Cmd {
	if err := m.save(); err != nil {
		m.configEditError = err.Error()
		return nil
	}
	m.configEditError = ""
	m.status = "Configuration edits discarded"
	return nil
}

func (m *tuiModel) configEditHeading() string {
	return lipgloss.NewStyle().Width(maxTUI(20, m.width-4)).Render(
		"Invalid configuration\n\n" + m.configEditError +
			"\n\nRe-edit the file or discard changes and keep the previous settings.")
}

func (m *tuiModel) configEditView() string {
	buttons := []string{"[Re-edit]", "[Discard]"}
	selected := 0
	if m.configEditDiscard {
		selected = 1
	}
	buttons[selected] = lipgloss.NewStyle().Bold(true).
		Foreground(lipgloss.Color("230")).Background(lipgloss.Color("24")).
		Render(buttons[selected])
	return m.configEditHeading() + "\n\n" + strings.Join(buttons, "  ") +
		"\n\nTab: select  Enter: confirm  R: re-edit  D: discard"
}

func (m *tuiModel) configEditMouse(v tea.MouseMsg) tea.Cmd {
	if v.Action != tea.MouseActionPress || v.Button != tea.MouseButtonLeft {
		return nil
	}
	y := lipgloss.Height(m.configEditHeading()) + 1
	if (tuiRect{0, y, len("[Re-edit]"), 1}).contains(v.X, v.Y) {
		return m.editConfig()
	}
	if (tuiRect{11, y, len("[Discard]"), 1}).contains(v.X, v.Y) {
		return m.discardConfigEdit()
	}
	return nil
}
