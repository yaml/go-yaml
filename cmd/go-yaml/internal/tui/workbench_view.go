// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// gridColumns chooses readable cells with a terminal-cell aspect ratio of 2.5.
func gridColumns(width, height, count int) int {
	return chooseGridColumns(width, height, count, 0)
}

// reserved is the number of full-height columns beside the output grid.
func chooseGridColumns(width, height, count, reserved int) int {
	best, unused, score := 0, 7, math.Inf(1)
	for cols := 1; cols <= count; cols++ {
		rows := (count + cols - 1) / cols
		cw, ch := width/(cols+reserved), height/rows
		if cw < 28 || ch < 6 {
			continue
		}
		distance := math.Abs(float64(cw)/float64(ch) - 2.5)
		holes := cols*rows - count
		if distance < score || distance == score && holes < unused {
			best, unused, score = cols, holes, distance
		}
	}
	return best
}

func (w *workbench) phoneLayout() bool {
	if w.host != nil && w.host.PhoneOrientation != nil {
		return w.host.PhoneOrientation() != ""
	}
	return w.host != nil && w.width <= 60 && w.height*2 > w.width
}

func (w *workbench) sideOverlay() bool {
	return w.settings.Layover || w.phoneLayout()
}

func (w *workbench) geometry() {
	r := tuiRect{0, 1, maxTUI(1, w.width), maxTUI(1, w.height-3)}
	w.sideRect = tuiRect{}
	if w.settings.Layover && !w.phoneLayout() && w.sidebar != "" {
		defer func() {
			width := minTUI(76, w.width)
			height := minTUI(34, w.height-3)
			if w.maximized && w.focus.kind == "side" {
				width, height = w.width, w.height-3
			}
			w.sideRect = tuiRect{
				(w.width - width) / 2,
				1 + (w.height-3-height)/2, width, height,
			}
		}()
	}
	w.inputRect = tuiRect{}
	for i := range w.panes {
		w.panes[i].rect = tuiRect{}
	}
	if w.phoneLayout() && (!w.maximized || w.sidebar != "") {
		w.single = false
		if w.sidebar != "" {
			w.sideRect = r
		} else {
			w.inputRect = tuiRect{r.x, r.y, r.w, r.h / 2}
			w.panes[w.active].rect = tuiRect{r.x, r.y + r.h/2, r.w, r.h - r.h/2}
			if w.host.PhoneOrientation != nil && w.host.PhoneOrientation() == "landscape" {
				w.inputRect = tuiRect{r.x, r.y, r.w / 2, r.h}
				w.panes[w.active].rect = tuiRect{r.x + r.w/2, r.y, r.w - r.w/2, r.h}
			}
		}
		w.resizePaneViews()
		return
	}
	if w.maximized {
		w.single = true
		if w.focus.kind == "output" || w.focus.kind == "format" || w.focus.kind == "pane-config" || w.workspaceFocus == "output" {
			w.panes[w.active].rect = r
		} else {
			w.inputRect = r
		}
		w.resizePaneViews()
		return
	}
	layout := w.settings.Layout
	w.single = false
	if !w.settings.Layover && w.sidebar != "" {
		split := w.settings.Split
		if split == 0 {
			split = 0.7
		}
		width := minTUI(44, int(float64(r.w)*(1-split)))
		if w.sidebar == "help" {
			desired := 0
			for _, line := range w.sideRows() {
				desired = maxTUI(desired, ansi.StringWidth(line)+3)
			}
			available := r.w - 28
			if r.w < 56 {
				available = r.w / 2
			}
			width = minTUI(desired, maxTUI(1, available))
		}
		w.sideRect = tuiRect{r.x, r.y, width, r.h}
		r.x += width
		r.w -= width
	}

	if !w.single {
		switch layout {
		case "columns":
			count := w.settings.Count + 1
			// Preserve explicit columns while each pane can fit its borders
			// and at least one content cell.
			if r.w/count < 3 || r.h < 4 {
				w.single = true
				break
			}
			w.inputRect = tuiRect{r.x, r.y, r.w / count, r.h}
			for i := 0; i < w.settings.Count; i++ {
				left, right := (i+1)*r.w/count, (i+2)*r.w/count
				w.panes[i].rect = tuiRect{r.x + left, r.y, right - left, r.h}
			}
		case "rows":
			h := r.h / (w.settings.Count + 1)
			if h < 6 || r.w < 28 {
				w.single = true
				break
			}
			w.inputRect = tuiRect{r.x, r.y, r.w, h}
			for i := 0; i < w.settings.Count; i++ {
				w.panes[i].rect = tuiRect{r.x, r.y + (i+1)*h, r.w, h}
			}
		default:
			area := r
			cols := 0
			if layout == "grid" {
				cols = chooseGridColumns(r.w, r.h, w.settings.Count, 1)
				if cols == 0 {
					w.single = true
					break
				}
				inputWidth := r.w / (cols + 1)
				w.inputRect = tuiRect{r.x, r.y, inputWidth, r.h}
				area.x += inputWidth
				area.w -= inputWidth
			} else {
				w.inputRect = tuiRect{r.x, r.y, r.w, r.h / 2}
				area.y += r.h / 2
				area.h -= r.h / 2
			}
			if layout != "grid" {
				cols = gridColumns(area.w, area.h, w.settings.Count)
			}
			if cols == 0 || w.inputRect.w < 28 || w.inputRect.h < 6 {
				w.single = true
				break
			}
			rows := (w.settings.Count + cols - 1) / cols
			for i := 0; i < w.settings.Count; i++ {
				x, y := i%cols, i/cols
				left, right := x*area.w/cols, (x+1)*area.w/cols
				top, bottom := y*area.h/rows, (y+1)*area.h/rows
				w.panes[i].rect = tuiRect{area.x + left, area.y + top, right - left, bottom - top}
			}
		}
	}
	if w.single {
		w.inputRect = tuiRect{}
		for i := range w.panes {
			w.panes[i].rect = tuiRect{}
		}
		if w.focus.kind == "input" || w.workspaceFocus != "output" && w.focus.kind != "output" && w.focus.kind != "format" && w.focus.kind != "pane-config" {
			w.inputRect = r
		} else {
			w.panes[w.active].rect = r
		}
	}
	w.resizePaneViews()
}

func (w *workbench) resizePaneViews() {
	w.base.input.SetWidth(maxTUI(1, w.inputRect.w-3))
	w.base.input.SetHeight(maxTUI(1, w.inputRect.h-3))
	for i := range w.panes {
		p := &w.panes[i]
		widthChanged := p.view.Width != maxTUI(1, p.rect.w-3)
		p.view.Width = maxTUI(1, p.rect.w-3)
		p.view.Height = maxTUI(1, p.rect.h-3)
		if widthChanged && p.rawOutput != "" {
			p.setContent(p.rawOutput)
		}
	}
}

func workButton(label string, focused bool) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	if focused {
		style = style.Background(lipgloss.Color("24")).Foreground(lipgloss.Color("230"))
	}
	return style.Render(label)
}

func (w *workbench) sideRows() []string {
	if w.sidebar == "help" {
		return w.browserHelp(strings.Split("Shortcut keys:\n  Ctrl-C — twice to quit\n  Ctrl-G — give focused output to input\n  Ctrl-H — help pane\n  Ctrl-L — clear and focus input pane\n  Ctrl-N — next layout configuration\n  Ctrl-O — option settings pane\n  Ctrl-P + 0   — focus INPUT pane\n  Ctrl-P + 1…6 — focus OUTPUT-# pane\n  Ctrl-Q — save and quit\n  Ctrl-R — run all visible outputs\n  Ctrl-S — show CLI command for active output\n  Ctrl-T — insert a hard tab in input\n  Ctrl-V — open pane in editor (default vim)\n  Ctrl-X — toggle max view for current pane\n  Ctrl-Z — suspend (fg to resume)\n\nTab / Shift-Tab — next / previous control\nEnter / Space — activate control\nPgUp / PgDown — scroll current pane\nEsc — close menu or pane\n\nEach output has its own format and options.\nRemoved panes lose their settings.\nHold Shift to select text in most terminals.", "\n"))
	}
	if w.sidebar == "global" {
		live := "[-]"
		if w.settings.Live {
			live = "[+]"
		}
		layout, _ := tuiChoice(w.settings.Layout, tuiLayoutNames())
		mouse := "[-]"
		if w.settings.Mouse {
			mouse = "[+]"
		}
		layover := "[-]"
		if w.settings.Layover {
			layover = "[+]"
		}
		rows := []string{live + " Live run", mouse + " Mouse support", fmt.Sprintf("[Output panes: %d ▾]", w.settings.Count), "[Layout: " + tuiLayouts[layout] + " ▾]", layover + " Modal layover", "[Full Reset]"}
		if w.host != nil {
			rows = rows[2:]
		}
		for i := range rows {
			prefix := "  "
			if i == w.globalRow {
				prefix = "› "
			}
			rows[i] = prefix + workButton(rows[i], w.focus.kind == "side" && i == w.globalRow)
		}
		var spaced []string
		for i, row := range rows {
			if i > 0 {
				spaced = append(spaced, "")
			}
			spaced = append(spaced, row)
		}
		return append(spaced, "", w.optionsEditorHint(), "Esc: Close options pane")
	}
	e := w.panes[w.active].editor
	rows := strings.Split(e.controlView(), "\n")[:len(tuiBooleans)+4]
	prefix := "  "
	if e.controls.selected == -1 {
		prefix = "› "
	}
	rows = append(rows, prefix+workButton("[Option settings ▾]", false))
	rows = append(rows, "", "  Plugins:")
	for i, c := range w.pluginControls() {
		prefix := "  "
		if e.controls.selected == len(tuiBooleans)+3+i {
			prefix = "› "
		}
		rows = append(rows, prefix+workButton(c.label, false))
	}
	prefix = "  "
	if e.controls.selected == len(tuiBooleans)+3+len(w.pluginControls()) {
		prefix = "› "
	}
	rows = append(rows, "", prefix+workButton("[Reset Output Options]", false))
	return append(rows, "", "[+] true  [-] false [ ] default", w.optionsEditorHint(), "Esc: Close options pane")
}

func (w *workbench) menuRect() tuiRect {
	width := minTUI(40, w.width)
	height := minTUI(len(w.choices())+2, maxTUI(1, w.height-3))
	x := w.sideRect.x + 3
	row := w.globalRow * 2
	if w.sidebar == "output" {
		row = w.outputControlRow(w.panes[w.active].editor.controls.selected)
	}
	anchorY := w.sideRect.y + 2 + row - w.scroll
	if w.menu == "format" || w.menu == "output-select" {
		r := w.panes[w.active].rect
		x, anchorY = r.x+10, r.y+1
		if w.phoneLayout() {
			x += 4
		}
		if w.menu == "output-select" {
			x = r.x + 1
		}
	}
	y := anchorY + 1
	// Prefer below the button, then above it if the menu will not fit.
	if y+height > w.height-2 && anchorY-height >= 0 {
		y = anchorY - height
	}
	return tuiRect{
		maxTUI(0, minTUI(x, w.width-width)),
		maxTUI(0, minTUI(y, w.height-height-2)), width, height,
	}
}

func (w *workbench) View() string {
	w.geometry()
	if w.host != nil && w.host.InputArea != nil {
		r := w.inputRect
		if w.sidebar != "" || w.menu != "" || w.modal != "" {
			r = tuiRect{}
		}
		if w.pluginUI.prompt {
			r = tuiRect{0, 0, w.width, w.height}
		}
		w.host.InputArea(r.x+1, r.y+2, maxTUI(0, r.w-2),
			maxTUI(0, r.h-3), w.focus.kind == "input" &&
				w.sidebar == "" && w.modal == "" && w.menu == "")
	}
	if w.invalid != "" {
		w.base.width = w.width
		w.base.configEditError = w.invalid
		w.base.configEditDiscard = w.discard
		return w.base.configEditView()
	}
	if w.modal != "" {
		if strings.HasPrefix(w.modal, "http") && strings.Contains(w.modal, "#session=v1.") {
			lines := strings.Split(ansi.Wrap(w.modal, maxTUI(10, w.width-4), ""), "\n")
			height := maxTUI(1, w.height-4)
			w.scroll = minTUI(maxTUI(0, w.scroll), maxTUI(0, len(lines)-height))
			return w.title + "\n\n" + strings.Join(lines[w.scroll:minTUI(len(lines), w.scroll+height)], "\n") + "\nUp/Down: scroll  Esc: close"
		}
		w.base.width, w.base.height = w.width, w.height
		w.base.modalTitle = w.title
		w.base.modal = ansi.Wrap(w.modal, maxTUI(10, w.width-8), "")
		if w.pluginUI.prompt {
			w.base.modal = w.pluginUI.input.View() + "\n\n" + w.modal
		}
		if w.pluginUI.failure != "" {
			w.base.modal = w.modal
		}
		return w.base.commandView()
	}
	canvas := make([]string, maxTUI(1, w.height))
	for i := range canvas {
		canvas[i] = strings.Repeat(" ", maxTUI(1, w.width))
	}
	put := func(x, y int, text string) {
		if y < 0 || y >= len(canvas) || x >= w.width {
			return
		}
		text = ansi.Truncate(text, w.width-x, "")
		end := x + ansi.StringWidth(text)
		canvas[y] = ansi.Truncate(canvas[y], x, "") + text + ansi.TruncateLeft(canvas[y], end, "")
	}
	gray := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	frame := func(r tuiRect, title, body string, focused bool) {
		if r.w < 2 || r.h < 3 {
			return
		}
		color := "240"
		if focused {
			color = "45"
		}
		border := lipgloss.RoundedBorder()
		if w.maximized {
			color = "214"
			border = lipgloss.ThickBorder()
		}
		style := lipgloss.NewStyle().Border(border).BorderForeground(lipgloss.Color(color)).Width(r.w - 2).Height(r.h - 2)
		lines := strings.Split(gray.Render(title)+"\n"+body, "\n")
		for i := range lines {
			lines[i] = ansi.Truncate(lines[i], r.w-2, "")
		}
		if len(lines) > r.h-2 {
			lines = lines[:r.h-2]
		}
		box := style.Render(strings.Join(lines, "\n"))
		for i, line := range strings.Split(box, "\n") {
			if i < r.h {
				put(r.x, r.y+i, line)
			}
		}
	}
	put(0, 0, lipgloss.NewStyle().Foreground(lipgloss.Color("45")).Bold(true).Render("go-yaml  ")+workButton("[Options]", w.focus.kind == "config")+"  "+workButton("[Help]", w.focus.kind == "help")+"  "+workButton("[Share]", w.focus.kind == "share"))
	if w.host == nil {
		put(37, 0, workButton("[Web]", w.focus.kind == "web"))
	}
	inputView := w.base.input.View()
	inputOffset, inputLines := w.base.input.ScrollPosition()
	frame(w.inputRect, "INPUT  "+workButton("[Clear]", false), paneScrollbar(inputView, w.inputRect.w-2, w.inputRect.h-3, inputOffset, inputLines), w.focus.kind == "input")
	for i := 0; i < w.settings.Count; i++ {
		p := &w.panes[i]
		label := "[" + tuiModeNames[p.editor.controls.mode] + " ▾]"
		body := paneScrollbar(p.view.View(), p.rect.w-2, p.rect.h-3, p.view.YOffset, p.view.TotalLineCount())
		name := fmt.Sprintf("OUTPUT-%d ", i+1)
		if w.phoneLayout() {
			name = workButton(fmt.Sprintf("[OUTPUT-%d ▾]", i+1), w.focus == (workFocus{"output", i})) + " "
		}
		title := name + workButton(label, w.focus == (workFocus{"format", i})) + " " + workButton("[Options]", w.focus == (workFocus{"pane-config", i}))
		frame(p.rect, title, body, w.active == i && w.focus.kind != "input" && w.focus.kind != "side")
	}
	if w.sideRect.w > 0 {
		rows := w.sideRows()
		if w.sidebar == "help" {
			rows = strings.Split(ansi.Wrap(strings.Join(rows, "\n"), maxTUI(1, w.sideRect.w-3), ""), "\n")
		}
		height := maxTUI(1, w.sideRect.h-3)
		selected := w.globalRow * 2
		if w.sidebar == "output" {
			selected = w.outputControlRow(w.panes[w.active].editor.controls.selected)
		}
		if w.sidebar != "help" && !w.sideScrollManual {
			if selected < w.scroll {
				w.scroll = selected
			}
			if selected >= w.scroll+height {
				w.scroll = selected - height + 1
			}
		}
		w.scroll = maxTUI(0, minTUI(w.scroll, maxTUI(0, len(rows)-height)))
		title := "OPTIONS"
		if w.sidebar == "output" {
			title = fmt.Sprintf("OPTIONS OUTPUT-%d", w.active+1)
		}
		if w.sidebar == "help" {
			title = "HELP"
		}
		if w.sidebar != "" {
			title = ansi.Truncate(title, maxTUI(0, w.sideRect.w-10), "")
			title += strings.Repeat(" ", maxTUI(0, w.sideRect.w-9-ansi.StringWidth(title))) + workButton("[Close]", false)
		}
		frame(w.sideRect, title, paneScrollbar(strings.Join(rows[w.scroll:minTUI(len(rows), w.scroll+height)], "\n"), w.sideRect.w-2, height, w.scroll, len(rows)), w.focus.kind == "side")
	}
	status := w.status
	if w.panePending {
		status = "Focus pane: 0 INPUT, 1-6 OUTPUT; Esc cancels"
	}
	if w.quitPending {
		status = "Press Ctrl-C again to save and quit"
	}
	put(0, w.height-2, lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Render(status))
	navigation := "Tab key to navigate. Ctrl-H for Help."
	if w.settings.Mouse {
		navigation = "Use Mouse or Tab key to navigate. Ctrl-H for Help."
	}
	if !w.phoneLayout() {
		put(0, w.height-1, gray.Render(navigation))
	}
	if w.menu != "" {
		r := w.menuRect()
		choices := w.choices()
		start := maxTUI(0, w.choice-r.h+3)
		rows := []string{"Select:"}
		for i := start; i < len(choices) && len(rows) < r.h-1; i++ {
			prefix := "  "
			if i == w.choice {
				prefix = "› "
			}
			rows = append(rows, prefix+choices[i])
		}
		rows = append(rows, "Enter: select  Esc: cancel")
		for i, row := range rows {
			put(r.x, r.y+i, lipgloss.NewStyle().Width(r.w).Background(lipgloss.Color("235")).Render(ansi.Truncate(row, r.w, "")))
		}
	}
	return strings.Join(canvas, "\n")
}

func (w *workbench) mouse(v tea.MouseMsg) tea.Cmd {
	if w.invalid != "" {
		w.base.width = w.width
		w.base.configEditError = w.invalid
		y := lipgloss.Height(w.base.configEditHeading()) + 1
		if v.Action == tea.MouseActionPress && v.Button == tea.MouseButtonLeft && v.Y == y {
			if v.X < 9 {
				return w.editConfig()
			}
			if v.X >= 11 && v.X < 20 {
				return w.discardEdit()
			}
		}
		return nil
	}
	if w.modal != "" {
		if v.Action == tea.MouseActionPress && v.Button == tea.MouseButtonLeft {
			lines := strings.Split(w.View(), "\n")
			left, right, top, bottom := w.width, 0, len(lines), -1
			for y, rendered := range lines {
				line := ansi.Strip(rendered)
				if strings.TrimSpace(line) == "" {
					continue
				}
				x := ansi.StringWidth(line) - ansi.StringWidth(strings.TrimLeft(line, " "))
				left = minTUI(left, x)
				right = maxTUI(right, ansi.StringWidth(strings.TrimRight(line, " ")))
				top = minTUI(top, y)
				bottom = maxTUI(bottom, y)
			}
			if v.X < left || v.X >= right || v.Y < top || v.Y > bottom {
				_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyEsc})
				return cmd
			}
			if v.Y >= 0 && v.Y < len(lines) {
				line := ansi.Strip(lines[v.Y])
				if index := strings.LastIndex(line, "[Close]"); index >= 0 {
					x := ansi.StringWidth(line[:index])
					if v.X >= x && v.X < x+7 {
						_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyEsc})
						return cmd
					}
				}
			}
		}
		return nil
	}
	w.geometry()
	wheel := v.Button == tea.MouseButtonWheelUp || v.Button == tea.MouseButtonWheelDown
	if v.Action != tea.MouseActionPress && !wheel {
		return nil
	}
	if w.menu != "" {
		if v.Button != tea.MouseButtonLeft {
			return nil
		}
		r := w.menuRect()
		if r.contains(v.X, v.Y) {
			index := maxTUI(0, w.choice-r.h+3) + v.Y - r.y - 1
			if v.Y > r.y && v.Y < r.y+r.h-1 && index < len(w.choices()) {
				w.choice = index
				return w.selectMenu()
			}
		} else {
			w.menu = ""
			w.panes[w.active].editor.controls.dropdown = false
		}
		return nil
	}
	if w.sideOverlay() && w.sidebar != "" {
		if !w.sideRect.contains(v.X, v.Y) {
			if !wheel && v.Button == tea.MouseButtonLeft {
				w.sidebar = ""
				w.setFocus(workFocus{"output", w.active})
				w.geometry()
			}
			return nil
		}
		if wheel {
			delta := 3
			if v.Button == tea.MouseButtonWheelUp {
				delta = -3
			}
			w.scroll += delta
			w.sideScrollManual = true
			return nil
		}
	}
	if wheel {
		delta := 3
		if v.Button == tea.MouseButtonWheelUp {
			delta = -3
		}
		if w.inputRect.contains(v.X, v.Y) {
			w.base.input.Scroll(delta)
			return nil
		}
		if w.sideRect.contains(v.X, v.Y) {
			w.scroll += delta
			w.sideScrollManual = true
			return nil
		}

		for i := 0; i < w.settings.Count; i++ {
			if w.panes[i].rect.contains(v.X, v.Y) {
				w.panes[i].view, _ = w.panes[i].view.Update(v)
				return nil
			}
		}
		return nil
	}
	if v.Button != tea.MouseButtonLeft {
		return nil
	}
	if v.Y == 0 {
		if w.host == nil && v.X >= 0 && v.X < 7 {
			return w.openRepository()
		}
		if w.host == nil && v.X >= 37 && v.X < 42 {
			return w.openWeb()
		}
		if v.X >= 28 && v.X < 35 {
			return w.share()
		}
		if v.X >= 9 && v.X < 18 {
			w.openSide("global")
		}
		if v.X >= 20 && v.X < 26 {
			w.openSide("help")
		}
		return nil
	}
	if w.sidebar != "" && v.Y == w.sideRect.y+1 && v.X >= w.sideRect.x+w.sideRect.w-8 && v.X < w.sideRect.x+w.sideRect.w-1 {
		w.sidebar = ""
		w.setFocus(workFocus{"output", w.active})
		w.geometry()
		return nil
	}
	if w.sideRect.contains(v.X, v.Y) {
		w.setFocus(workFocus{kind: "side"})
		w.sideScrollManual = false
		row := v.Y - w.sideRect.y - 2 + w.scroll
		if w.sidebar == "global" && row >= 0 && row%2 == 0 && row/2 < w.globalRowCount() {
			w.globalRow = row / 2
			return w.activateSide()
		}
		if w.sidebar == "output" {
			count := len(tuiBooleans) + 4 + len(w.pluginControls())
			for i := -1; i < count; i++ {
				if row == w.outputControlRow(i) {
					w.panes[w.active].editor.controls.selected = i
					return w.activateSide()
				}
			}
		}
		return nil
	}
	if w.inputRect.contains(v.X, v.Y) {
		w.setFocus(workFocus{kind: "input"})
		if v.Y == w.inputRect.y+1 && v.X >= w.inputRect.x+8 && v.X < w.inputRect.x+15 {
			w.base.input.SetValue("")
			return w.inputChanged()
		}
		w.base.input.Click(v.X-w.inputRect.x-1, v.Y-w.inputRect.y-2)
		return nil
	}
	for i := 0; i < w.settings.Count; i++ {
		p := &w.panes[i]
		if !p.rect.contains(v.X, v.Y) {
			continue
		}
		w.setFocus(workFocus{"output", i})
		if v.Y == p.rect.y+1 {
			width := ansi.StringWidth("[" + tuiModeNames[p.editor.controls.mode] + " ▾]")
			x := v.X - p.rect.x - 10
			if w.phoneLayout() {
				if v.X >= p.rect.x+1 && v.X < p.rect.x+13 {
					w.menu = "output-select"
					w.choice = w.active
					return nil
				}
				x -= 4
			}
			if x >= 0 && x < width {
				w.menu = "format"
				w.choice = p.editor.controls.mode
			}
			if x >= width+1 && x < width+10 {
				w.openSide("output")
			}
		}
		return nil
	}
	return nil
}

// paneScrollbar decorates overflowing content without changing its scroll state.
func paneScrollbar(body string, width, height, offset, total int) string {
	if width < 2 || height < 1 || total <= height {
		return body
	}
	thumb := maxTUI(1, height*height/total)
	offset = maxTUI(0, minTUI(offset, total-height))
	start := offset * (height - thumb) / (total - height)
	lines := strings.Split(body, "\n")
	rows := make([]string, height)
	for i := range rows {
		line := ""
		if i < len(lines) {
			line = ansi.Truncate(lines[i], width-1, "")
		}
		line += strings.Repeat(" ", maxTUI(0, width-1-ansi.StringWidth(line)))
		marker, color := "│", "240"
		if i >= start && i < start+thumb {
			marker, color = "┃", "45"
		}
		rows[i] = line + lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(marker)
	}
	return strings.Join(rows, "\n")
}

// setContent wraps before pagination so scroll limits count displayed rows.
// Keep the original bytes separate for resizing, saving, and external editing.
func (p *outputRuntime) setContent(text string) {
	p.rawOutput = text
	display := strings.ReplaceAll(text, "\t", "⟶ ")
	p.view.SetContent(ansi.Hardwrap(display, maxTUI(1, p.view.Width), true))
}

// outputControlRow maps selectable controls past section headings and spacing.
func (w *workbench) outputControlRow(index int) int {
	if index == -1 {
		return len(tuiBooleans) + 4
	}
	row := index + 1
	if index >= len(tuiBooleans)+3 {
		row += 3
	}
	if index == len(tuiBooleans)+3+len(w.pluginControls()) {
		row++
	}
	return row
}

func (w *workbench) optionsEditorHint() string {
	if w.host != nil {
		return "Pencil button: Edit options"
	}
	return "Ctrl-V: Edit options in Vim"
}
