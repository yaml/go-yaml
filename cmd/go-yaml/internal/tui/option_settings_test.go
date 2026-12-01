// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
)

func TestOptionSettingsMenu(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("output")
	w.panes[w.active].editor.controls.selected = len(tuiBooleans) + 2
	w.Update(tea.KeyMsg{Type: tea.KeyDown})
	if w.panes[w.active].editor.controls.selected != -1 {
		t.Fatal("menu unreachable")
	}
	row := w.outputControlRow(-1)
	if !strings.Contains(w.sideRows()[row], "› [Option settings ▾]") {
		t.Fatal(w.sideRows())
	}
	w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if w.menu != "plugin" || !reflect.DeepEqual(w.choices(), w.settingsChoices()) {
		t.Fatal(w.menu, w.choices())
	}
	w.choice = 1
	w.selectMenu()
	if !w.pluginUI.prompt || w.pluginUI.control.field != "options:write to file" {
		t.Fatal(w.pluginUI)
	}
	w.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if w.pluginUI.prompt {
		t.Fatal("prompt not canceled")
	}
	w.mouse(tea.MouseMsg{X: w.sideRect.x + 4, Y: w.sideRect.y + 2 + row, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if w.menu != "plugin" {
		t.Fatal("mouse did not open menu")
	}
}

func TestOptionSettingsCopyAndFiles(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 3
	w.settings.Outputs[3] = defaultOutput()
	indent, width, enabled := 4, 80, true
	source := w.settings.Outputs[1]
	source.Defaults, source.Indent, source.Width = "v3", &indent, &width
	source.Options = map[string]*bool{"unicode": &enabled}
	w.settings.Outputs[1] = source
	target := w.settings.Outputs[2]
	target.Plugin = map[string]any{"merge-key": false}
	w.settings.Outputs[2] = target
	if w.optionSettingsAction("menu", "copy to OUTPUT-2") == nil {
		t.Fatal(w.status)
	}
	got := w.settings.Outputs[2]
	if !reflect.DeepEqual(optionsSnapshot(got), optionsSnapshot(source)) {
		t.Fatal(got)
	}
	got.Defaults, got.Indent, got.Width, got.Options = target.Defaults, target.Indent, target.Width, target.Options
	if !reflect.DeepEqual(got, target) {
		t.Fatal("copy changed unrelated settings")
	}
	*w.settings.Outputs[2].Indent = 6
	*w.settings.Outputs[2].Options["unicode"] = false
	if *source.Indent != 4 || !*source.Options["unicode"] {
		t.Fatal("shared option pointers")
	}
	w.optionSettingsAction("menu", "copy to all OUTPUTs")
	if !reflect.DeepEqual(optionsSnapshot(w.settings.Outputs[3]), optionsSnapshot(source)) {
		t.Fatal("broadcast failed")
	}
	path := filepath.Join(t.TempDir(), "options.yaml")
	w.optionSettingsAction("write to file", path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := yaml.Load(data, &saved); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"plugin", "format", "output", "args"} {
		if _, exists := saved[key]; exists {
			t.Fatal("export included unrelated field", key)
		}
	}
	w.active = 1
	if w.optionSettingsAction("read from file", path) == nil {
		t.Fatal(w.status)
	}
	if !reflect.DeepEqual(optionsSnapshot(w.settings.Outputs[2]), optionsSnapshot(source)) {
		t.Fatal("read failed")
	}
	before, _ := yaml.Dump(w.settings.Outputs[2])
	for _, invalid := range []string{"indent: 1", "version-defaults: nope", "unknown: true", "unicode: true\nunicode: false", "unicode: [true]"} {
		if w.applyOptionSettings([]byte(invalid), []int{1}) != nil {
			t.Fatal("accepted", invalid)
		}
		after, _ := yaml.Dump(w.settings.Outputs[2])
		if string(before) != string(after) {
			t.Fatal("invalid settings changed output")
		}
	}
	w.optionSettingsAction("write to file", path)
	if !w.pluginUI.prompt || w.pluginUI.control.field != "options:overwrite" {
		t.Fatal("missing overwrite confirmation")
	}
	w.optionSettingsAction("overwrite", "no")
	unchanged, _ := os.ReadFile(path)
	if string(data) != string(unchanged) {
		t.Fatal("canceled overwrite changed file")
	}
	w.optionSettingsAction("overwrite", "yes")
	if !strings.HasPrefix(w.status, "Option settings written") {
		t.Fatal(w.status)
	}
}

func TestSharedOptionPluginFile(t *testing.T) {
	w := testWorkbench(t)
	path := filepath.Join(t.TempDir(), "settings.yaml")
	original := "indent: 4\nunicode: false\nplugins:\n  merge-key: false\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if w.optionSettingsAction("read from file", path) == nil {
		t.Fatal(w.status)
	}
	if *w.settings.Outputs[1].Indent != 4 {
		t.Fatal("options not read")
	}
	if w.pluginFileAction("read from file", path) == nil {
		t.Fatal(w.status)
	}
	if !reflect.DeepEqual(w.settings.Outputs[1].Plugin, map[string]any{"merge-key": false}) {
		t.Fatal("plugins not read")
	}
	o := w.settings.Outputs[1]
	indent := 6
	o.Indent = &indent
	w.settings.Outputs[1] = o
	w.optionSettingsAction("write to file", path)
	w.optionSettingsAction("overwrite", "yes")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	plugins, err := parsePluginFile(data)
	if err != nil || !reflect.DeepEqual(plugins, o.Plugin) {
		t.Fatal("options write lost plugins", string(data), err)
	}
	o.Plugin = map[string]any{"merge-key": true}
	w.settings.Outputs[1] = o
	w.pluginFileAction("write to file", path)
	w.pluginFileAction("overwrite", "yes")
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var combined optionSettings
	if err := yaml.Load(data, &combined); err != nil {
		t.Fatal(err)
	}
	if combined.Indent == nil || *combined.Indent != 6 || *combined.Options["unicode"] {
		t.Fatal("plugin write lost options", string(data))
	}
	if combined.Plugins["merge-key"] != true {
		t.Fatal("plugins not updated", string(data))
	}
}

func TestSettingsSelectorsEndSections(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("output")
	indices := w.outputControlIndices()
	previousRow := -1
	for _, index := range indices {
		row := w.outputControlRow(index)
		if row <= previousRow {
			t.Fatal("navigation differs from display order", index)
		}
		previousRow = row
	}
	controls := w.pluginControls()
	if controls[len(controls)-1].field != "copy-pane" {
		t.Fatal("plugin settings not last")
	}
	w.panes[w.active].editor.controls.selected = 0
	for i := 0; i < len(indices); i++ {
		w.Update(tea.KeyMsg{Type: tea.KeyDown})
		if w.panes[w.active].editor.controls.selected != indices[(i+1)%len(indices)] {
			t.Fatal("wrong next control", i)
		}
	}
	w.Update(tea.KeyMsg{Type: tea.KeyUp})
	if w.panes[w.active].editor.controls.selected != indices[len(indices)-1] {
		t.Fatal("reverse navigation failed")
	}
}
