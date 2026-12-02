// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/textarea"
)

type (
	paneResult struct {
		slot, generation int
		text             string
	}
	workTick   int
	workEditor struct {
		config      bool
		err         error
		discardPath string
	}
	workCopy struct {
		generation int
		err        error
	}
	outputRuntime struct {
		editor     *tuiModel
		view       viewport.Model
		rawOutput  string
		rect       tuiRect
		generation int
		cancel     context.CancelFunc
		status     string
	}
)

type (
	workFocus struct {
		kind string
		slot int
	}
	workbench struct {
		host                *BrowserHost
		base                *tuiModel
		pluginUI            pluginInteraction
		settings            workspaceSettings
		panes               [6]outputRuntime
		active              int
		focus               workFocus
		sidebar             string
		workspaceFocus      string
		sessionPath         string
		loadError           error
		width, height       int
		inputRect, sideRect tuiRect
		single              bool
		maximized           bool
		globalRow           int
		scroll              int
		sideScrollManual    bool
		menu                string
		choice              int
		modal, title        string
		copyGeneration      int
		invalid             string
		discard             bool
		quitPending         bool
		panePending         bool
		revision            int
		resumeRuns          [6]bool
		editing             bool
		editorPath          string
		status              string
	}
)

func newWorkbench(base *tuiModel, options ...StartOptions) *workbench {
	base.input.FocusedStyle.CursorLine = base.input.FocusedStyle.CursorLine.UnsetBackground()
	base.input.BlurredStyle.CursorLine = base.input.BlurredStyle.CursorLine.UnsetBackground()
	opt := StartOptions{}
	if len(options) > 0 {
		opt = options[0]
	}
	base.input.Prompt = ""
	w := &workbench{base: base, settings: defaultWorkspace(), focus: workFocus{kind: "input"}, status: "Ready"}
	w.host = opt.Browser
	w.sessionPath = ".go-yaml.yaml"
	explicit := opt.Session != ""
	if explicit {
		w.sessionPath = opt.Session
	}
	source := w.sessionPath
	if !explicit && opt.UseHomeTemplate {
		if _, err := os.Stat(source); os.IsNotExist(err) {
			if home, err := os.UserHomeDir(); err == nil {
				candidate := filepath.Join(home, ".go-yaml", "session.yaml")
				if _, err := os.Stat(candidate); err == nil || !os.IsNotExist(err) {
					source = candidate
				}
			}
		}
	}
	read := os.ReadFile
	if w.host != nil {
		read = func(string) ([]byte, error) { return w.host.Load() }
	}
	if data, err := read(source); err == nil {
		if s, e := decodeWorkspace(data); e == nil {
			w.settings = s
			base.input.SetValue(s.Input)
		} else {
			w.invalid = e.Error()
			if source != w.sessionPath {
				w.loadError = fmt.Errorf("%s: %w", source, e)
			}
		}
	} else if explicit || source != w.sessionPath || !os.IsNotExist(err) {
		w.invalid = err.Error()
		w.loadError = err
	}

	if len(opt.OutputFormats) > 0 {
		w.settings.Count = len(opt.OutputFormats)
		for i := 1; i <= 6; i++ {
			if i > len(opt.OutputFormats) {
				delete(w.settings.Outputs, i)
				continue
			}
			o, ok := w.settings.Outputs[i]
			if !ok {
				o = defaultOutput()
			}
			o.Format, o.Text = opt.OutputFormats[i-1], nil
			w.settings.Outputs[i] = o
		}
	}

	if opt.DefaultInput {
		base.input.SetValue(exampleInput)
		for slot, output := range w.settings.Outputs {
			output.Text = nil
			w.settings.Outputs[slot] = output
		}
	}
	for i := range w.panes {
		e := &tuiModel{input: textarea.New(), config: textarea.New(), output: viewport.New(1, 1), focus: 2}
		e.config.CharLimit = 0
		e.saveOverride = func() error { return nil }
		w.panes[i] = outputRuntime{editor: e, view: viewport.New(1, 1)}
	}
	w.settings.Input = base.input.Value()
	w.sync()
	for i := 0; i < w.settings.Count; i++ {
		if text := w.settings.Outputs[i+1].Text; text != nil {
			w.panes[i].setContent(*text)
		}
	}
	return w
}

func (w *workbench) sync() {
	if w.host != nil {
		w.settings.Live = true
		w.settings.Mouse = true
	}
	layout, _ := tuiChoice(w.settings.Layout, tuiLayoutNames())
	for i := 0; i < w.settings.Count; i++ {
		s, err := w.settings.Outputs[i+1].session(w.settings.Live, layout)
		if err != nil {
			continue
		}
		data, _ := encodeTUISession(s)
		e := w.panes[i].editor
		e.config.SetValue(string(data))
		e.syncControls()
	}
	if w.active >= w.settings.Count {
		w.active = w.settings.Count - 1
		if w.sidebar == "output" {
			w.sidebar = ""
			w.setFocus(workFocus{kind: "output", slot: w.active})
		} else if w.focus.kind == "output" || w.focus.kind == "format" || w.focus.kind == "pane-config" {
			w.setFocus(workFocus{kind: "output", slot: w.active})
		}
	}
	w.geometry()
}

func (w *workbench) save() error {
	if w.editing || w.invalid != "" {
		return nil
	}
	w.settings.Input = w.base.input.Value()
	data, err := encodeWorkspace(w.settings)
	if err != nil {
		return err
	}
	if w.host != nil {
		if err := w.host.Save(data); err != nil {
			w.status = err.Error()
		}
		return nil
	}
	return atomicTUIFile(w.sessionPath, data)
}

func (w *workbench) run(slot int) tea.Cmd {
	p := &w.panes[slot]
	if p.cancel != nil {
		p.cancel()
	}
	p.generation++
	generation := p.generation
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.status = "Running"
	s, _ := p.editor.session()
	input := w.base.input.Value()
	args, pluginErr := w.pluginArgs(slot, tuiRunArgs(s.Args))
	return func() tea.Msg {
		if pluginErr != nil {
			return paneResult{slot, generation, "Errors:\n" + pluginErr.Error()}
		}
		defer cancel()
		if w.host != nil {
			text, err := w.host.Run(ctx, slot, input, args)
			if err != nil {
				text += "\nErrors:\n" + err.Error()
			}
			return paneResult{slot, generation, text}
		}
		binary, err := os.Executable()
		if err != nil {
			return paneResult{slot, generation, err.Error()}
		}
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Stdin = strings.NewReader(input)
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err = cmd.Run()
		result := out.String()
		if err != nil || stderr.Len() > 0 {
			result += "\nErrors:\n" + stderr.String()
			if stderr.Len() == 0 {
				result += fmt.Sprint(err)
			}
		}
		return paneResult{slot, generation, result}
	}
}

func (w *workbench) runAll() tea.Cmd {
	w.revision++
	if err := w.save(); err != nil {
		w.status = err.Error()
		return nil
	}
	var cmds []tea.Cmd
	for i := 0; i < w.settings.Count; i++ {
		cmds = append(cmds, w.run(i))
	}
	return tea.Batch(cmds...)
}

func (w *workbench) Init() tea.Cmd {
	w.base.input.GotoTop()
	if w.invalid != "" {
		return tea.Batch(w.mouseCommand(), textarea.Blink)
	}
	if !w.settings.Live {
		return tea.Batch(w.mouseCommand(), textarea.Blink)
	}
	return tea.Batch(w.mouseCommand(), textarea.Blink, w.runAll())
}

func (w *workbench) stop() {
	for i := range w.panes {
		if w.panes[i].cancel != nil {
			w.panes[i].cancel()
		}
		w.panes[i].generation++
	}
}

func (w *workbench) setFocus(f workFocus) {
	if f.kind == "input" {
		w.workspaceFocus = "input"
	}
	if f.kind == "output" || f.kind == "format" || f.kind == "pane-config" {
		w.workspaceFocus = "output"
	}
	w.focus = f
	w.base.input.Blur()
	if f.kind == "input" {
		w.base.input.Focus()
	}
	if f.kind == "output" || f.kind == "format" || f.kind == "pane-config" {
		w.active = f.slot
	}
}

func (w *workbench) targets() []workFocus {
	return w.withWebTarget(w.paneTargets())
}

func (w *workbench) withWebTarget(targets []workFocus) []workFocus {
	if w.host == nil {
		return append(targets, workFocus{kind: "web"})
	}
	return targets
}

func (w *workbench) paneTargets() []workFocus {
	if w.sideOverlay() && w.sidebar != "" {
		return []workFocus{{kind: "side"}, {kind: "config"}, {kind: "help"}, {kind: "share"}}
	}
	var targets []workFocus
	if w.sidebar != "" {
		targets = append(targets, workFocus{kind: "side"})
	}
	targets = append(targets, workFocus{kind: "input"})
	count := w.settings.Count
	if w.phoneLayout() {
		count = 1
	}
	for i := 0; i < count; i++ {
		for _, k := range []string{"output", "format", "pane-config"} {
			slot := i
			if w.phoneLayout() {
				slot = w.active
			}
			targets = append(targets, workFocus{k, slot})
		}
	}
	return append(targets, workFocus{kind: "config"}, workFocus{kind: "help"}, workFocus{kind: "share"})
}

func (w *workbench) navigate(back bool) {
	targets := w.targets()
	idx := 0
	for i, f := range targets {
		if f == w.focus {
			idx = i
		}
	}
	delta := 1
	if back {
		delta = -1
	}
	w.setFocus(targets[(idx+delta+len(targets))%len(targets)])
}

func (w *workbench) openSide(kind string) {
	if w.sidebar == kind && kind != "output" {
		w.sidebar = ""
		w.setFocus(workFocus{"output", w.active})
	} else {
		w.sidebar = kind
		w.setFocus(workFocus{kind: "side"})
	}
	w.scroll = 0
	w.sideScrollManual = false
	w.geometry()
}

func (w *workbench) applyOutput() tea.Cmd {
	s, err := w.panes[w.active].editor.session()
	if err != nil {
		w.status = err.Error()
		return nil
	}
	o, err := settingsFromSession(s)
	if err != nil {
		w.status = err.Error()
		return nil
	}
	changed := !sameOutputConfig(o, w.settings.Outputs[w.active+1])
	o.Text = w.settings.Outputs[w.active+1].Text
	o.Plugin = w.settings.Outputs[w.active+1].Plugin
	w.settings.Outputs[w.active+1] = o
	if err = w.save(); err != nil {
		w.status = err.Error()
		return nil
	}
	if changed {
		return w.run(w.active)
	}
	return nil
}

func (w *workbench) resetOutput() tea.Cmd {
	w.panes[w.active].setContent("")
	w.settings.Outputs[w.active+1] = defaultOutput()
	w.sync()
	if err := w.save(); err != nil {
		w.status = err.Error()
		return nil
	}
	return w.run(w.active)
}

func (w *workbench) choices() []string {
	switch w.menu {
	case "output-select":
		choices := make([]string, w.settings.Count)
		for i := range choices {
			choices[i] = fmt.Sprintf("OUTPUT-%d", i+1)
		}
		return choices
	case "plugin":
		return w.pluginUI.control.choices
	case "count":
		return []string{"1", "2", "3", "4", "5", "6"}
	case "layout":
		return tuiLayouts
	case "format":
		return tuiModeNames
	default:
		return w.panes[w.active].editor.configMenuChoices()
	}
}

func (w *workbench) selectMenu() tea.Cmd {
	defer func() {
		w.menu = ""
		w.panes[w.active].editor.controls.dropdown = false
	}()
	switch w.menu {
	case "output-select":
		w.setFocus(workFocus{"output", w.choice})
		w.geometry()
		return nil
	case "plugin":
		return w.setPluginValue(w.pluginUI.control.choices[w.choice])
	case "count":
		old := w.settings.Count
		w.settings.Count = w.choice + 1
		for i := old + 1; i <= w.settings.Count; i++ {
			w.panes[i-1].setContent("")
			w.panes[i-1].status = ""
			o := w.settings.Outputs[old]
			o.Text = nil
			if o.Indent != nil {
				v := *o.Indent
				o.Indent = &v
			}
			if o.Width != nil {
				v := *o.Width
				o.Width = &v
			}
			o.Args = append([]string(nil), o.Args...)
			if o.Plugin != nil {
				data, _ := yaml.Dump(o.Plugin)
				yaml.Load(data, &o.Plugin)
			}
			o.Options = map[string]*bool{}
			for k, v := range w.settings.Outputs[old].Options {
				if v != nil {
					copy := *v
					o.Options[k] = &copy
				} else {
					o.Options[k] = nil
				}
			}
			w.settings.Outputs[i] = o
		}
		for i := w.settings.Count + 1; i <= 6; i++ {
			delete(w.settings.Outputs, i)
		}
		for i := w.settings.Count; i < 6; i++ {
			p := &w.panes[i]
			if p.cancel != nil {
				p.cancel()
			}
			p.generation++
		}
		w.sync()
		if err := w.save(); err != nil {
			w.status = err.Error()
			return nil
		}
		var cmds []tea.Cmd
		for i := old; i < w.settings.Count; i++ {
			cmds = append(cmds, w.run(i))
		}
		return tea.Batch(cmds...)
	case "layout":
		w.maximized = false
		w.settings.Layout = tuiLayoutNames()[w.choice]
		w.sync()
		if err := w.save(); err != nil {
			w.status = err.Error()
		}
	case "format":
		e := w.panes[w.active].editor
		old := e.controls.selected
		e.controls.selected = -1
		e.changeControl(w.choice - e.controls.mode)
		e.controls.selected = old
		return w.applyOutput()
	default:
		e := w.panes[w.active].editor
		e.controls.menuChoice = w.choice
		e.chooseConfigMenu()
		return w.applyOutput()
	}
	return nil
}

func (w *workbench) activateSide() tea.Cmd {
	switch w.sidebar {
	case "global":
		row := w.globalRow
		if w.host != nil {
			row += 2
		}
		switch row {
		case 0:
			w.settings.Live = !w.settings.Live
			w.sync()
			if w.settings.Live {
				return w.runAll()
			}
			if err := w.save(); err != nil {
				w.status = err.Error()
			}
		case 1:
			w.settings.Mouse = !w.settings.Mouse
			if err := w.save(); err != nil {
				w.status = err.Error()
			}
			return w.mouseCommand()
		case 2:
			w.menu = "count"
			w.choice = w.settings.Count - 1
		case 3:
			w.menu = "layout"
			w.choice, _ = tuiChoice(w.settings.Layout, tuiLayoutNames())
		case 4:
			w.settings.Layover = !w.settings.Layover
			w.geometry()
			if err := w.save(); err != nil {
				w.status = err.Error()
			}
		case 5:
			w.stop()
			version := w.settings.GoYAML
			w.settings = defaultWorkspace()
			w.settings.GoYAML = version
			w.base.input.SetValue(exampleInput)
			w.sync()
			return tea.Batch(w.mouseCommand(), w.runAll())
		}
	case "output":
		e := w.panes[w.active].editor
		if e.controls.selected == -1 {
			return w.activatePlugin(pluginControl{
				label: "[Option settings ▾]", field: "options:menu",
				choices: w.settingsChoices(),
			})
		}
		if index := e.controls.selected - (len(tuiBooleans) + 3); index >= 0 {
			controls := w.pluginControls()
			if index < len(controls) {
				return w.activatePlugin(controls[index])
			}
			return w.resetOutput()
		}
		e.controlsKey("enter")
		if e.controls.dropdown {
			w.menu = "option"
			w.choice = e.controls.menuChoice
			return nil
		}
		return w.applyOutput()
	}
	return nil
}

func (w *workbench) editConfig() tea.Cmd {
	if w.host != nil {
		w.settings.Input = w.base.input.Value()
		data, _ := encodeWorkspace(w.settings)
		return w.browserEdit("settings", string(data), false)
	}
	w.editing = true
	for i := 0; i < w.settings.Count; i++ {
		if w.panes[i].status == "Running" {
			w.resumeRuns[i] = true
		}
	}
	w.stop()
	line := 1
	if data, err := os.ReadFile(w.sessionPath); err == nil && w.sidebar == "output" {
		for i, text := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(text, fmt.Sprintf("  %d:", w.active+1)) {
				line = i + 1
				break
			}
		}
	}
	return tea.ExecProcess(exec.Command("vim", fmt.Sprintf("+%d", line), w.sessionPath), func(err error) tea.Msg { return workEditor{config: true, err: err} })
}

func (w *workbench) Update(msg tea.Msg) (model tea.Model, command tea.Cmd) {
	switch v := msg.(type) {
	case BrowserAction:
		return w, w.browserAction(v)
	case browserEditResult:
		return w, w.finishBrowserEdit(v)
	case browserFileResult:
		return w, w.finishBrowserFile(v)
	case pluginEditorResult:
		return w, w.finishPluginEdit(v.err)
	case tea.ResumeMsg:
		return w, w.mouseCommand()
	case tea.WindowSizeMsg:
		w.width, w.height = v.Width, v.Height
		w.geometry()
		return w, nil
	case paneResult:
		if v.slot < w.settings.Count && w.panes[v.slot].generation == v.generation {
			w.panes[v.slot].setContent(v.text)
			o := w.settings.Outputs[v.slot+1]
			o.Text = &v.text
			w.settings.Outputs[v.slot+1] = o
			if w.invalid == "" && !w.editing {
				if err := w.save(); err != nil {
					w.status = err.Error()
				}
			}
			w.panes[v.slot].status = "Ready"
			ready := true
			for i := 0; i < w.settings.Count; i++ {
				if w.panes[i].status != "Ready" {
					ready = false
				}
			}
			if ready {
				w.status = "Ready"
			}
		}
		return w, nil
	case shareStatusExpired:
		if v.generation == w.copyGeneration && w.status == v.status {
			w.status = "Ready"
		}
		return w, nil
	case webOpenResult:
		if v.err != nil {
			w.status = "Could not open browser: " + v.err.Error() + ". Use Share to copy the URL."
		} else {
			w.status = "Browser open request sent"
		}
		return w, nil
	case shareCopyResult:
		if v.generation != w.copyGeneration {
			return w, nil
		}
		if v.err == nil {
			w.status = "Session URL copied..."
			if len(v.link) > 8192 {
				w.status += " Long link; some sharing apps may truncate it."
			}
			status := w.status
			return w, tea.Tick(5*time.Second, func(time.Time) tea.Msg { return shareStatusExpired{v.generation, status} })
		} else {
			w.status = "Session URL copy failed: " + v.err.Error()
			w.title = "Share session - select and copy the URL"
			w.modal = v.link
			w.scroll = 0
		}
		return w, nil
	case workCopy:
		if v.generation == w.copyGeneration && w.modal != "" {
			w.title = strings.ReplaceAll(w.title, "Copying command...", "Cmd copied to clipboard.")
			if v.err == nil && strings.HasPrefix(w.title, "Share session") {
				w.title += " - Copied"
			}
			if v.err != nil {
				w.title += " - Clipboard copy failed"
				w.status = v.err.Error()
			}
		}
		return w, nil
	case workEditor:
		// Bubble Tea v1.3.4 disables mouse reporting for ExecProcess but
		// does not restore it. Cover every editor completion path.
		defer func() { command = tea.Batch(w.mouseCommand(), command) }()
		if v.discardPath != "" {
			os.Remove(v.discardPath)
			if v.err != nil {
				w.status = v.err.Error()
			}
			return w, nil
		}
		if v.config {
			w.editing = false
			if v.err != nil {
				w.invalid = v.err.Error()
				return w, nil
			}
			data, err := os.ReadFile(w.sessionPath)
			var next workspaceSettings
			if err == nil {
				next, err = decodeWorkspace(data)
			}
			if err != nil {
				w.invalid = err.Error()
				return w, nil
			}
			before := w.settings
			w.settings = next
			w.base.input.SetValue(next.Input)
			w.invalid = ""
			w.sync()
			if err = w.save(); err != nil {
				w.settings = before
				w.base.input.SetValue(before.Input)
				w.sync()
				w.invalid = err.Error()
				return w, nil
			}
			var cmds []tea.Cmd
			for i := 0; i < w.settings.Count; i++ {
				if text := next.Outputs[i+1].Text; text != nil {
					w.panes[i].setContent(*text)
				} else {
					w.panes[i].setContent("")
				}
				if w.resumeRuns[i] || before.Input != next.Input && next.Live || i >= before.Count || !sameOutputConfig(before.Outputs[i+1], next.Outputs[i+1]) || !before.Live && next.Live {
					cmds = append(cmds, w.run(i))
					w.resumeRuns[i] = false
				}
			}
			for i := w.settings.Count; i < 6; i++ {
				if w.panes[i].cancel != nil {
					w.panes[i].cancel()
				}
				w.panes[i].generation++
			}
			return w, tea.Batch(cmds...)
		}
		defer os.Remove(w.editorPath)
		if v.err != nil {
			w.status = v.err.Error()
			return w, nil
		}
		data, err := os.ReadFile(w.editorPath)
		os.Remove(w.editorPath)
		if err != nil {
			w.status = err.Error()
			return w, nil
		}
		if string(data) == w.base.input.Value() {
			return w, nil
		}
		w.base.input.SetValue(string(data))
		return w, w.inputChanged()
	case workTick:
		if int(v) == w.revision && w.invalid == "" && !w.editing {
			if w.settings.Live {
				return w, w.runAll()
			}
			if err := w.save(); err != nil {
				w.status = err.Error()
			}
		}
		return w, nil
	case tea.MouseMsg:
		w.panePending = false
		if !w.settings.Mouse {
			return w, nil
		}
		w.quitPending = false
		return w, w.mouse(v)
	case tea.KeyMsg:
		if v.Paste && w.focus.kind == "input" {
			if ok, cmd := w.importShare(string(v.Runes)); ok {
				return w, cmd
			}
		}
		key := v.String()
		if strings.HasPrefix(w.modal, "http") && strings.Contains(w.modal, "#session=v1.") {
			switch key {
			case "up":
				w.scroll--
				return w, nil
			case "down":
				w.scroll++
				return w, nil
			case "pgup":
				w.scroll -= maxTUI(1, w.height-4)
				return w, nil
			case "pgdown":
				w.scroll += maxTUI(1, w.height-4)
				return w, nil
			}
		}
		if w.panePending {
			w.panePending = false
			if !v.Paste && len(key) == 1 && key[0] >= '0' && key[0] <= '6' {
				pane := int(key[0] - '0')
				if pane == 0 {
					w.setFocus(workFocus{kind: "input"})
				} else if pane <= w.settings.Count {
					w.setFocus(workFocus{kind: "output", slot: pane - 1})
				}
				w.geometry()
				return w, nil
			}
			if key == "esc" {
				return w, nil
			}
		}
		if w.pluginUI.failure != "" {
			switch key {
			case "r", tuiPaneEditKey:
				return w, w.editPlugin()
			case "d":
				u := &w.pluginUI
				if !u.temporary {
					if err := os.WriteFile(u.path, u.backup, 0o600); err != nil {
						w.status = err.Error()
						return w, nil
					}
				} else {
					os.Remove(u.path)
				}
				*u = pluginInteraction{}
				w.editing = false
				w.modal = ""
				return w, w.mouseCommand()
			}
			return w, nil
		}
		if w.pluginUI.prompt {
			switch key {
			case "esc":
				w.pluginUI.prompt = false
				w.modal = ""
				return w, nil
			case "enter":
				value := w.pluginUI.input.Value()
				w.pluginUI.prompt = false
				w.modal = ""
				return w, w.setPluginValue(value)
			}
			var cmd tea.Cmd
			w.pluginUI.input, cmd = w.pluginUI.input.Update(v)
			return w, cmd
		}
		if key == tuiSuspendKey && w.host != nil {
			return w, nil
		}
		if key == tuiSuspendKey {
			if w.modal != "" {
				w.modal = ""
				w.copyGeneration++
			}
			w.quitPending = false
			return w, tea.Suspend
		}
		if w.invalid != "" {
			switch key {
			case "tab", "shift+tab", "left", "right":
				w.discard = !w.discard
			case "r", tuiPaneEditKey:
				return w, w.editConfig()
			case "d":
				return w, w.discardEdit()
			case "enter", " ":
				if !w.discard {
					return w, w.editConfig()
				}
				return w, w.discardEdit()
			}
			return w, nil
		}
		if w.modal != "" {
			w.modal = ""
			w.copyGeneration++
			w.quitPending = false
			return w, nil
		}
		if key == "ctrl+c" && !w.quitPending {
			w.quitPending = true
			return w, nil
		}
		w.quitPending = false
		if key == tuiQuitKey || key == "ctrl+c" {
			if err := w.save(); err != nil {
				w.status = err.Error()
				return w, nil
			}
			w.stop()
			return w, tea.Quit
		}
		if w.menu != "" {
			switch key {
			case "esc":
				w.menu = ""
				w.panes[w.active].editor.controls.dropdown = false
			case "up", "left":
				w.choice = (w.choice + len(w.choices()) - 1) % len(w.choices())
			case "down", "right":
				w.choice = (w.choice + 1) % len(w.choices())
			case "enter", " ":
				return w, w.selectMenu()
			}
			return w, nil
		}
		switch key {
		case "pgup", "pgdown":
			direction := 1
			if key == "pgup" {
				direction = -1
			}
			switch w.focus.kind {
			case "input":
				w.base.input.Scroll(direction * maxTUI(1, w.inputRect.h-4))
			case "side":
				w.scroll += direction * maxTUI(1, w.sideRect.h-4)
				w.sideScrollManual = true
			case "output", "format", "pane-config":
				p := &w.panes[w.active]
				p.view.SetYOffset(p.view.YOffset + direction*maxTUI(1, p.view.Height-1))
			}
			return w, nil
		case tuiPaneKey:
			w.panePending = true
			return w, nil
		case tuiTabKey:
			if w.focus.kind == "input" {
				w.base.input.InsertString("\t")
				return w, w.inputChanged()
			}
			return w, nil
		case tuiInsertKey:
			if w.focus.kind == "output" {
				w.base.input.SetValue(w.panes[w.focus.slot].rawOutput)
				w.setFocus(workFocus{kind: "input"})
				return w, w.inputChanged()
			}
			return w, nil
		case "tab", "shift+tab":
			w.navigate(key == "shift+tab")
			return w, nil
		case tuiConfigKey:
			switch w.focus.kind {
			case "output", "format", "pane-config":
				w.active = w.focus.slot
				w.openSide("output")
			case "side":
				if w.sidebar == "output" {
					w.sidebar = ""
					w.setFocus(workFocus{"output", w.active})
					w.geometry()
				} else {
					w.openSide("global")
				}
			default:
				w.openSide("global")
			}
			return w, nil
		case tuiHelpKey:
			w.openSide("help")
			return w, nil
		case "esc":
			if w.maximized {
				w.maximized = false
				w.geometry()
				return w, nil
			}
			if w.sidebar != "" {
				w.sidebar = ""
				w.setFocus(workFocus{"output", w.active})
				w.geometry()
			}
			return w, nil
		case tuiMaximizeKey:
			w.toggleMaximize()
			return w, nil
		case tuiLayoutKey:
			w.maximized = false
			i, _ := tuiChoice(w.settings.Layout, tuiLayoutNames())
			w.settings.Layout = tuiLayoutNames()[(i+1)%len(tuiLayouts)]
			w.sync()
			if err := w.save(); err != nil {
				w.status = err.Error()
			}
			return w, nil
		case tuiRunKey:
			return w, w.runAll()
		case tuiClearKey:
			w.base.input.SetValue("")
			w.setFocus(workFocus{kind: "input"})
			return w, w.inputChanged()
		case tuiCommandKey:
			if err := w.save(); err != nil {
				w.status = err.Error()
				return w, nil
			}
			binary, err := os.Executable()
			if w.host != nil {
				binary = "go-yaml"
				err = nil
			}
			if err != nil {
				w.status = err.Error()
				return w, nil
			}
			cwd, err := os.Getwd()
			if w.host != nil {
				cwd = "."
				err = nil
			}
			if err != nil {
				w.status = err.Error()
				return w, nil
			}
			s, _ := w.panes[w.active].editor.session()
			args, err := w.pluginArgs(w.active, tuiRunArgs(s.Args))
			if err != nil {
				w.status = err.Error()
				return w, nil
			}
			command, err := tuiCLICommand(binary, cwd, args, w.base.input.Value())
			if err != nil {
				w.status = err.Error()
				return w, nil
			}
			w.modal = command
			w.title = fmt.Sprintf("Run OUTPUT-%d as CLI. Copying command...", w.active+1)
			w.copyGeneration++
			generation := w.copyGeneration
			write := writeClipboard
			if w.host != nil {
				write = w.host.Copy
			}
			return w, func() tea.Msg { return workCopy{generation, write(command)} }
		case tuiPaneEditKey:
			if err := w.save(); err != nil {
				w.status = err.Error()
				return w, nil
			}
			if w.focus.kind == "side" && w.sidebar == "help" {
				return w, w.editSnapshot("go-yaml-help-*.txt", strings.Join(w.sideRows(), "\n")+"\n")
			}
			if w.focus.kind == "side" && w.sidebar != "help" {
				return w, w.editConfig()
			}
			if w.focus.kind == "output" || w.focus.kind == "format" || w.focus.kind == "pane-config" {
				return w, w.editOutput()
			}
			if w.focus.kind == "input" {
				return w, w.editInput()
			}
			return w, nil
		}
		if w.focus.kind == "side" {
			if key == "up" || key == "down" {
				w.sideScrollManual = false
				delta := 1
				if key == "up" {
					delta = -1
				}
				switch w.sidebar {
				case "global":
					w.globalRow = (w.globalRow + delta + w.globalRowCount()) % w.globalRowCount()
				case "help":
					w.scroll += delta
				case "output":
					e := w.panes[w.active].editor
					indices := w.outputControlIndices()
					for i, index := range indices {
						if e.controls.selected == index {
							e.controls.selected = indices[(i+delta+len(indices))%len(indices)]
							break
						}
					}
				}
				return w, nil
			}
			if key == "enter" || key == " " {
				return w, w.activateSide()
			}
			return w, nil
		}
		if key == "enter" || key == " " {
			switch w.focus.kind {
			case "config":
				w.openSide("global")
				return w, nil
			case "web":
				return w, w.openWeb()
			case "share":
				return w, w.share()
			case "help":
				w.openSide("help")
				return w, nil
			case "pane-config":
				w.openSide("output")
				return w, nil
			case "output":
				if w.phoneLayout() {
					w.menu = "output-select"
					w.choice = w.active
					return w, nil
				}
			case "format":
				w.menu = "format"
				w.choice = w.panes[w.active].editor.controls.mode
				return w, nil
			}
		}
	}
	if w.focus.kind == "input" {
		before := w.base.input.Value()
		var cmd tea.Cmd
		w.base.input, cmd = w.base.input.Update(msg)
		if before != w.base.input.Value() {
			return w, tea.Batch(cmd, w.inputChanged())
		}
		return w, cmd
	}
	if w.focus.kind == "output" {
		p := &w.panes[w.active]
		p.view, _ = p.view.Update(msg)
	}
	return w, nil
}

func (w *workbench) inputChanged() tea.Cmd {
	w.stop()
	w.revision++
	w.status = "Edited; output stale"
	for i := 0; i < w.settings.Count; i++ {
		w.panes[i].status = "Stale"
	}
	revision := w.revision
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg { return workTick(revision) })
}

func (w *workbench) discardEdit() tea.Cmd {
	w.invalid = ""
	if err := w.save(); err != nil {
		w.invalid = err.Error()
		return nil
	}
	w.invalid = ""
	w.discard = false
	return w.runAll()
}

func sameOutputConfig(a, b outputSettings) bool {
	a.Text = nil
	b.Text = nil
	return reflect.DeepEqual(a, b)
}

func (w *workbench) mouseCommand() tea.Cmd {
	if w.settings.Mouse {
		return tea.EnableMouseCellMotion
	}
	return tea.DisableMouse
}

func externalPaneEditor(path string, done func(error) tea.Msg) tea.Cmd {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vim"
	}
	return tea.ExecProcess(exec.Command("sh", "-c", editor+" \"$1\"", "editor", path), done)
}

func (w *workbench) editOutput() tea.Cmd {
	var text string
	if output := w.settings.Outputs[w.active+1].Text; output != nil {
		text = *output
	}
	return w.editSnapshot("go-yaml-output-*.yaml", text)
}

func (w *workbench) editSnapshot(pattern, text string) tea.Cmd {
	if w.host != nil {
		return w.browserEdit("preview", text, true)
	}
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		w.status = err.Error()
		return nil
	}
	path := f.Name()
	_, err = f.WriteString(text)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		w.status = err.Error()
		return nil
	}
	w.editorPath = path
	return externalPaneEditor(path, func(err error) tea.Msg { return workEditor{err: err, discardPath: path} })
}

func (w *workbench) toggleMaximize() {
	w.maximized = !w.maximized
	w.geometry()
}

// outputControlIndices follows the displayed order while retaining the
// underlying editor's option indices.
func (w *workbench) outputControlIndices() []int {
	var indices []int
	for i := 0; i < len(tuiBooleans)+3; i++ {
		indices = append(indices, i)
	}
	indices = append(indices, -1)
	for i := len(tuiBooleans) + 3; i < len(tuiBooleans)+4+len(w.pluginControls()); i++ {
		indices = append(indices, i)
	}
	return indices
}

func (w *workbench) editInput() tea.Cmd {
	if w.host != nil {
		return w.browserEdit("input", w.base.input.Value(), false)
	}
	f, err := os.CreateTemp("", "go-yaml-input-*.yaml")
	if err != nil {
		w.status = err.Error()
		return nil
	}
	path := f.Name()
	_, err = f.WriteString(w.base.input.Value())
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		w.status = err.Error()
		return nil
	}
	w.editorPath = path
	done := func(err error) tea.Msg { return workEditor{err: err} }
	return externalPaneEditor(path, done)
}

func (w *workbench) globalRowCount() int {
	if w.host != nil {
		return 4
	}
	return 6
}
