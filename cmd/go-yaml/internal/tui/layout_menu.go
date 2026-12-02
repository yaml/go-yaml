package tui

import "strconv"

import tea "github.com/charmbracelet/bubbletea"

func (m *tuiModel) openConfigMenu() {
	m.controls.dropdown = true
	m.controls.menuChoice = m.configMenuCurrent()
}

func (m *tuiModel) configMenuRect() tuiRect {
	r := m.controls.rects[2]
	w, h := 32, len(m.configMenuChoices())+2
	if w > m.width {
		w = m.width
	}
	x, y := r.x+3, r.y+len(tuiBooleans)+10
	if m.controls.selected <= len(tuiBooleans)+2 {
		y = r.y + m.controls.selected + 4
	}
	y -= m.controls.scroll
	if x+w > m.width {
		x = m.width - w
	}
	if y+h > m.height-4 {
		y = maxTUI(1, m.height-4-h)
	}
	return tuiRect{x, y, w, h}
}

func (m *tuiModel) configMenuView() string {
	title := "Select layout:"
	if m.controls.selected == len(tuiBooleans)+1 {
		title = "Select indent:"
	}
	if m.controls.selected == 0 {
		title = "Select version defaults:"
	}
	if m.controls.selected == len(tuiBooleans)+2 {
		title = "Select line width:"
	}
	rows := []string{title}
	for i, name := range m.configMenuChoices() {
		prefix := "  "
		if i == m.controls.menuChoice {
			prefix = "› "
		}
		rows = append(rows, prefix+name)
	}
	rows = append(rows, "Enter: select  Esc: cancel")
	return m.menuOverlay(rows, m.configMenuRect())
}

func (m *tuiModel) chooseConfigMenu() {
	m.changeControl(m.controls.menuChoice - m.configMenuCurrent())
	m.controls.dropdown = false
}

func (m *tuiModel) configMenuKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.controls.dropdown = false
	case "up", "left":
		m.controls.menuChoice = (m.controls.menuChoice + len(m.configMenuChoices()) - 1) % len(m.configMenuChoices())
	case "down", "right":
		m.controls.menuChoice = (m.controls.menuChoice + 1) % len(m.configMenuChoices())
	case "enter", " ":
		m.chooseConfigMenu()
	}
	return nil
}

func (m *tuiModel) configMenuMouse(v tea.MouseMsg) tea.Cmd {
	if v.Action == tea.MouseActionPress && v.Button == tea.MouseButtonLeft {
		r := m.configMenuRect()
		index := v.Y - r.y - 1
		if r.contains(v.X, v.Y) && index >= 0 && index < len(m.configMenuChoices()) {
			m.controls.menuChoice = index
			m.chooseConfigMenu()
		} else {
			m.controls.dropdown = false
		}
	}
	return nil
}

func (m *tuiModel) configMenuChoices() []string {
	if m.controls.selected == len(tuiBooleans)+1 {
		return []string{"default", "2", "3", "4", "5", "6", "7", "8", "9"}
	}
	if m.controls.selected == 0 {
		return []string{"none", "v2", "v3", "v4"}
	}
	if m.controls.selected == len(tuiBooleans)+2 {
		choices := []string{"Unlimited", "40", "60", "80", "100", "120", "160"}
		s, _ := m.session()
		current := tuiWidthLabel(tuiWidth(s.Args))
		for _, v := range choices {
			if v == current {
				return choices
			}
		}
		return append(choices, current)
	}
	return tuiLayouts
}

func (m *tuiModel) configMenuCurrent() int {
	s, _ := m.session()
	switch m.controls.selected {
	case len(tuiBooleans) + 1:
		index, _ := tuiChoice(tuiIndentLabel(s.Args), m.configMenuChoices())
		return index
	case 0:
		index, _ := tuiChoice(tuiDefaults(s.Args), m.configMenuChoices())
		return index
	case len(tuiBooleans) + 2:
		index, _ := tuiChoice(tuiWidthLabel(tuiWidth(s.Args)), m.configMenuChoices())
		return index
	default:
		return m.controls.layout
	}
}

func tuiWidthLabel(width int) string {
	if width == -1 {
		return "Unlimited"
	}
	return strconv.Itoa(width)
}
