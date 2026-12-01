// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"context"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/textarea"
)

// BrowserHost supplies browser services without coupling the model to JavaScript.
type BrowserHost struct {
	ShareLoaded      func(string)
	ShareBase        func() string
	PhoneOrientation func() string
	Load             func() ([]byte, error)
	Save             func([]byte) error
	Run              func(context.Context, int, string, []string) (string, error)
	Edit             func(kind, text string, readonly bool, validate func(string) error) (string, bool, error)
	File             func(options bool, action string, data []byte) ([]byte, bool, error)
	Download         func(name, text string) error
	Copy             func(string) error
}

type (
	BrowserAction     struct{ Name, Text string }
	browserEditResult struct {
		kind, text string
		apply      bool
		err        error
	}
	browserFileResult struct {
		options bool
		slot    int
		action  string
		data    []byte
		apply   bool
		err     error
	}
)

// NewBrowserProgram runs the same workbench using browser-owned input/output.
func NewBrowserProgram(host *BrowserHost, input io.Reader, output io.Writer) *tea.Program {
	base := &tuiModel{input: textarea.New(), config: textarea.New(), output: viewport.New(30, 20), status: "Ready"}
	base.input.CharLimit = 0
	base.config.CharLimit = 0
	base.input.SetValue(exampleInput)
	base.input.Focus()
	work := newWorkbench(base, StartOptions{Browser: host})
	return tea.NewProgram(work, tea.WithInput(input), tea.WithOutput(output), tea.WithAltScreen(), tea.WithoutSignalHandler())
}

func (w *workbench) browserAction(a BrowserAction) tea.Cmd {
	switch a.Name {
	case "import":
		return w.browserFile(false, "session")
	case "export":
		w.settings.Input = w.base.input.Value()
		data, err := encodeWorkspace(w.settings)
		if err == nil {
			err = w.host.Download("go-yaml-session.yaml", string(data))
		}
		if err != nil {
			w.status = err.Error()
		}
	case "copy":
		text := w.base.input.Value()
		if w.focus.kind != "input" {
			text = w.panes[w.active].rawOutput
		}
		if err := w.host.Copy(text); err != nil {
			w.status = err.Error()
		}
	case "share":
		return w.share()
	case "paste":
		if ok, cmd := w.importShare(a.Text); ok {
			return cmd
		}
		w.setFocus(workFocus{kind: "input"})
		w.base.input.InsertString(a.Text)
		return w.inputChanged()
	case "settings":
		return w.editConfig()
	case "status":
		w.status = a.Text
	}
	return nil
}

func (w *workbench) browserEdit(kind, text string, readonly bool) tea.Cmd {
	w.editing = true
	validate := func(text string) error {
		if kind == "settings" {
			_, err := decodeWorkspace([]byte(text))
			return err
		}
		return nil
	}
	return func() tea.Msg {
		text, apply, err := w.host.Edit(kind, text, readonly, validate)
		return browserEditResult{kind, text, apply, err}
	}
}

func (w *workbench) finishBrowserEdit(v browserEditResult) tea.Cmd {
	w.editing = false
	if v.err != nil {
		w.status = v.err.Error()
		return nil
	}
	if !v.apply || v.kind == "preview" {
		return nil
	}
	if v.kind == "input" {
		w.base.input.SetValue(v.text)
		return w.inputChanged()
	}
	next, err := decodeWorkspace([]byte(v.text))
	if err != nil {
		w.status = err.Error()
		return nil
	}
	w.stop()
	w.settings = next
	w.invalid = ""
	w.base.input.SetValue(next.Input)
	w.sync()
	for i := range w.panes {
		w.panes[i].generation++
		w.panes[i].setContent("")
	}
	return w.runAll()
}

func (w *workbench) browserFile(options bool, action string) tea.Cmd {
	var data []byte
	var err error
	if action == "write to file" {
		if options {
			data, err = yaml.Dump(optionsSnapshot(w.settings.Outputs[w.active+1]))
		} else {
			data, err = yaml.Dump(w.settings.Outputs[w.active+1].Plugin)
		}
	}
	if err != nil {
		w.status = err.Error()
		return nil
	}
	slot := w.active
	return func() tea.Msg {
		out, apply, err := w.host.File(options, action, data)
		return browserFileResult{options, slot, action, out, apply, err}
	}
}

func (w *workbench) finishBrowserFile(v browserFileResult) tea.Cmd {
	if v.err != nil {
		w.status = v.err.Error()
		return nil
	}
	if !v.apply {
		return nil
	}
	if v.action == "session" {
		return w.finishBrowserEdit(browserEditResult{kind: "settings", text: string(v.data), apply: true})
	}
	if v.slot >= w.settings.Count {
		w.status = "Output pane was removed"
		return nil
	}
	if v.action == "write to file" {
		var fresh []byte
		var err error
		if v.options {
			fresh, err = yaml.Dump(optionsSnapshot(w.settings.Outputs[v.slot+1]))
		} else {
			fresh, err = yaml.Dump(w.settings.Outputs[v.slot+1].Plugin)
		}
		if err == nil {
			fresh, err = mergeSettingsData(v.data, fresh, v.options)
		}
		if err == nil {
			err = w.host.Download("go-yaml-settings.yaml", string(fresh))
		}
		if err != nil {
			w.status = err.Error()
		} else {
			w.status = "Settings exported"
		}
		return nil
	}
	if v.options {
		return w.applyOptionSettings(v.data, []int{v.slot})
	}
	mapping, err := parsePluginFile(v.data)
	if err == nil {
		var encoded []byte
		encoded, err = yaml.Dump(map[string]any{"plugin": mapping})
		if err == nil {
			_, err = yaml.OptsYAML(string(encoded))
		}
	}
	if err != nil {
		w.status = err.Error()
		return nil
	}
	o := w.settings.Outputs[v.slot+1]
	o.Plugin = mapping
	w.settings.Outputs[v.slot+1] = o
	w.sync()
	if err = w.save(); err != nil {
		w.status = err.Error()
	}
	return w.run(v.slot)
}

func (w *workbench) browserHelp(rows []string) []string {
	if w.host == nil {
		return rows
	}
	var out []string
	for _, row := range rows {
		if strings.Contains(row, "Ctrl-L") {
			row = strings.ReplaceAll(row, "clear and focus input pane", "next layout configuration")
		}
		if !strings.Contains(row, "suspend") && !strings.Contains(row, "Ctrl-C") && !strings.Contains(row, "Ctrl-Q") && !strings.Contains(row, "Ctrl-N") && !strings.Contains(row, "Ctrl-V") {
			out = append(out, strings.ReplaceAll(row, "(default vim)", "(Normal or Vim)"))
		}
	}
	return append(out, "", "Browser-reserved shortcuts: use toolbar icons.", "Use browser copy and paste commands.", "Session saved in this browser.")
}
