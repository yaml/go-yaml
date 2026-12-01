// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/tabindent"
)

func TestPluginFormsIsolationAndMigration(t *testing.T) {
	w := testWorkbench(t)
	before := w.settings.Outputs[2]
	w.pluginUI.control = pluginControl{api: "merge-key", field: "state"}
	w.setPluginValue("Enabled")
	w.pluginUI.control = pluginControl{api: "merge-key", field: "conflicts"}
	if cmd := w.setPluginValue("last"); cmd == nil {
		t.Fatal(w.status)
	}
	m := w.settings.Outputs[1].Plugin.(map[string]any)
	if m["merge-key"].(map[string]any)["conflicts"] != "last" || !reflect.DeepEqual(before, w.settings.Outputs[2]) {
		t.Fatal("pane isolation")
	}
	w.pluginUI.control = pluginControl{api: "merge-key", field: "state"}
	w.setPluginValue("Default")
	if _, exists := w.settings.Outputs[1].Plugin.(map[string]any)["merge-key"]; exists {
		t.Fatal("default did not remove override")
	}
	s, err := decodeWorkspace([]byte("layout: grid\noutputs:\n  1:\n    args: [--plugin, merge-key, --plugin, alias-data]\n    plugin: {merge-key: false}\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := s.Outputs[1]
	if len(p.Args) != 0 || p.Plugin.(map[string]any)["merge-key"] != false || p.Plugin.(map[string]any)["alias-data"] != true {
		t.Fatal(p)
	}
}

func TestPluginFileEditingRecoveryAndCopy(t *testing.T) {
	w := testWorkbench(t)
	if err := os.Mkdir("sessions", 0o700); err != nil {
		t.Fatal(err)
	}
	w.sessionPath = filepath.Join("sessions", "test.yaml")
	path := filepath.Join("sessions", "plugins.yaml")
	original := []byte("merge-key: {conflicts: first}\n")
	os.WriteFile(path, original, 0o600)
	for i := 1; i <= 2; i++ {
		o := w.settings.Outputs[i]
		o.Plugin = "plugins.yaml"
		w.settings.Outputs[i] = o
	}
	w.settings.Count = 2
	w.activatePlugin(pluginControl{api: "merge-key", field: "state"})
	if w.menu != "" {
		t.Fatal("file controls editable")
	}
	if cmd := w.editPlugin(); cmd == nil {
		t.Fatal(w.status)
	}
	os.WriteFile(path, []byte("merge-key: {conflicts: last}\n"), 0o600)
	w.finishPluginEdit(nil)
	if w.panes[0].generation == 0 || w.panes[1].generation == 0 {
		t.Fatal("shared file panes not rerun")
	}
	w.editPlugin()
	backup, _ := os.ReadFile(path)
	os.WriteFile(path, []byte("[invalid"), 0o600)
	w.finishPluginEdit(nil)
	if w.pluginUI.failure == "" {
		t.Fatal("invalid editor result accepted")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	restored, _ := os.ReadFile(path)
	if string(restored) != string(backup) || w.editing {
		t.Fatal("discard failed")
	}
	w.activatePlugin(pluginControl{field: "copy"})
	if _, ok := w.settings.Outputs[1].Plugin.(map[string]any); !ok {
		t.Fatal("not copied inline")
	}
	if w.settings.Outputs[2].Plugin != "plugins.yaml" {
		t.Fatal("changed shared pane")
	}
	args, err := w.pluginArgs(0, []string{"-y"})
	os.Remove(path)
	if err != nil || !strings.Contains(args[len(args)-1], "last") {
		t.Fatal(args, err)
	}
	if _, err = w.pluginArgs(1, []string{"-y"}); err == nil {
		t.Fatal("missing file ignored")
	}
}

func TestPluginCloneAndRows(t *testing.T) {
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"merge-key": map[string]any{"conflicts": "last"}}
	w.settings.Outputs[1] = o
	w.menu = "count"
	w.choice = 1
	w.selectMenu()
	clone := w.settings.Outputs[2].Plugin.(map[string]any)
	clone["merge-key"].(map[string]any)["conflicts"] = "first"
	if o.Plugin.(map[string]any)["merge-key"].(map[string]any)["conflicts"] != "last" {
		t.Fatal("shallow clone")
	}
	w.openSide("output")
	if !strings.Contains(strings.Join(w.sideRows(), "\n"), "\n\n  Plugins:\n") {
		t.Fatal("missing controls")
	}
	data, err := encodeWorkspace(w.settings)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err = yaml.Load(data, &raw); err != nil {
		t.Fatal(err)
	}
}

func TestCopiedPluginCommandMatchesRun(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "go-yaml")
	build := exec.Command("go", "build", "-o", binary, "../..")
	build.Dir = cwd
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	w := testWorkbench(t)
	w.base.input.SetValue("base: &b {x: 1}\nresult: {<<: *b, x: 2}\n")
	w.settings.Outputs[1] = defaultOutput()
	o := w.settings.Outputs[1]
	o.Plugin = "plugins.yaml"
	w.settings.Outputs[1] = o
	os.WriteFile("plugins.yaml", []byte("merge-key: {conflicts: first}"), 0o600)
	args, err := w.pluginArgs(0, []string{"-y"})
	if err != nil {
		t.Fatal(err)
	}
	run := exec.Command(binary, args...)
	run.Stdin = strings.NewReader(w.base.input.Value())
	want, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, want)
	}
	dir, _ := os.Getwd()
	command, err := tuiCLICommand(binary, dir, args, w.base.input.Value())
	if err != nil {
		t.Fatal(err)
	}
	os.Remove("plugins.yaml")
	got, err := exec.Command("bash", "-c", command).CombinedOutput()
	if err != nil || string(got) != string(want) {
		t.Fatalf("copied command: %v\n%s\n%s", err, got, want)
	}
}

func TestPluginLimitsAndUnrepresentedSettings(t *testing.T) {
	w := testWorkbench(t)
	w.pluginUI.control = pluginControl{api: "loader-limits", field: "depth"}
	w.setPluginValue("unlimited")
	m := w.settings.Outputs[1].Plugin.(map[string]any)["loader-limits"].(map[string]any)
	if v, present := m["depth"]; !present || v != nil {
		t.Fatal("unlimited not null")
	}
	w.setPluginValue("default")
	m = w.settings.Outputs[1].Plugin.(map[string]any)["loader-limits"].(map[string]any)
	if _, present := m["depth"]; present {
		t.Fatal("default not omitted")
	}
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"alias-data": map[string]any{"data": map[string]any{"user": "example"}, "stream": false}}
	w.settings.Outputs[1] = o
	w.pluginUI.control = pluginControl{api: "alias-data", field: "path"}
	w.setPluginValue("true")
	cfg := w.settings.Outputs[1].Plugin.(map[string]any)["alias-data"].(map[string]any)
	if cfg["data"].(map[string]any)["user"] != "example" || cfg["stream"] != false {
		t.Fatal("form lost YAML settings")
	}
	w.openSide("output")
	w.panes[0].editor.controls.selected = len(tuiBooleans) + 3
	if _, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlV}); cmd == nil || !w.editing {
		t.Fatal("plugin action not connected")
	}
	if w.pluginUI.temporary || w.pluginUI.path != "" {
		t.Fatal("Ctrl-V opened a separate plugin file")
	}
}

func TestPluginEditorTemplateAndImports(t *testing.T) {
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = nil
	w.settings.Outputs[1] = o
	if cmd := w.editPlugin(); cmd == nil {
		t.Fatal(w.status)
	}
	path := w.pluginUI.path
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "# import: plugin-config-file.yaml") || strings.Contains(string(data), "{}") {
		t.Fatal(string(data), err)
	}
	w.finishPluginEdit(nil)
	if w.pluginUI.failure != "" {
		t.Fatal(w.pluginUI.failure)
	}
	if m := w.settings.Outputs[1].Plugin.(map[string]any); len(m) != 0 {
		t.Fatal(m)
	}
	dir := filepath.Dir(w.sessionPath)
	if err := os.WriteFile(filepath.Join(dir, "import.yaml"), []byte("plugins: {merge-key: true}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.editPlugin()
	path = w.pluginUI.path
	defer os.Remove(path)
	if err := os.WriteFile(path, []byte("import: import.yaml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.finishPluginEdit(nil)
	if w.pluginUI.failure != "" {
		t.Fatal(w.pluginUI.failure)
	}
	if w.settings.Outputs[1].Plugin.(map[string]any)["import"] != "import.yaml" {
		t.Fatal("lost import")
	}
	resolved, err := w.resolvePlugins(0)
	if err != nil || resolved["merge-key"] != true {
		t.Fatal(resolved, err)
	}
}

func TestPluginSectionControlRows(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("output")
	rows := w.sideRows()
	text := strings.Join(rows, "\n")
	if strings.Contains(text, "[plugins]") {
		t.Fatal("obsolete editor button")
	}
	count := len(tuiBooleans) + 4 + len(w.pluginControls())
	for i := 0; i < count; i++ {
		w.panes[w.active].editor.controls.selected = i
		rows = w.sideRows()
		row := w.outputControlRow(i)
		if !strings.HasPrefix(rows[row], "› ") {
			t.Fatalf("control %d mapped to %q", i, rows[row])
		}
	}
	if !strings.Contains(rows[w.outputControlRow(count-1)], "[Reset Output Options]") {
		t.Fatal("reset not last")
	}
}

func TestPluginSpaceToggle(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("output")
	controls := w.pluginControls()
	index := -1
	for i, c := range controls {
		if c.api == "merge-key" && c.field == "state" {
			index = i
			break
		}
	}
	if index < 0 || controls[index].label != "[-] merge-key" {
		t.Fatal(controls)
	}
	w.panes[w.active].editor.controls.selected = len(tuiBooleans) + 3 + index
	for _, enabled := range []bool{true, false} {
		_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
		if cmd == nil || w.menu != "" {
			t.Fatal("toggle did not run directly", w.status)
		}
		mapping := w.settings.Outputs[1].Plugin.(map[string]any)
		value, exists := mapping["merge-key"]
		if exists != enabled || enabled && value != true {
			t.Fatal(mapping)
		}
		data, err := os.ReadFile(w.sessionPath)
		if err != nil {
			t.Fatal(err)
		}
		saved, err := decodeWorkspace(data)
		if err != nil {
			t.Fatal(err)
		}
		stored, _ := saved.Outputs[1].Plugin.(map[string]any)
		if _, exists := stored["merge-key"]; exists != enabled {
			t.Fatal("plugin toggle not persisted correctly", string(data))
		}
		foundOptions := false
		for _, c := range w.pluginControls() {
			if c.api == "merge-key" && c.field == "multiple" {
				foundOptions = true
			}
		}
		if foundOptions != enabled {
			t.Fatal("options visibility", foundOptions)
		}
	}
}

func TestCopyPluginsToPane(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 3
	w.active = 1
	source := w.settings.Outputs[2]
	source.Plugin = map[string]any{"merge-key": map[string]any{"conflicts": "last"}}
	w.settings.Outputs[2] = source
	before := w.settings.Outputs[1]
	control := w.pluginControls()[len(w.pluginControls())-1]
	if control.label != "[Plugin settings ▾]" || !reflect.DeepEqual(control.choices, []string{"read from file", "write to file", "copy to OUTPUT-1", "copy to OUTPUT-3", "copy to all OUTPUTs"}) {
		t.Fatal(control)
	}
	w.activatePlugin(control)
	w.choice = 2
	if cmd := w.selectMenu(); cmd == nil {
		t.Fatal(w.status)
	}
	target := w.settings.Outputs[1]
	if !reflect.DeepEqual(target.Plugin, source.Plugin) {
		t.Fatal(target.Plugin)
	}
	target.Plugin = before.Plugin
	if !reflect.DeepEqual(target, before) {
		t.Fatal("changed other output settings")
	}
	copied := w.settings.Outputs[1].Plugin.(map[string]any)
	copied["merge-key"].(map[string]any)["conflicts"] = "first"
	if source.Plugin.(map[string]any)["merge-key"].(map[string]any)["conflicts"] != "last" {
		t.Fatal("shared plugin map")
	}
	w.active = 0
	w.activatePlugin(w.pluginControls()[len(w.pluginControls())-1])
	w.choice = 4
	if cmd := w.selectMenu(); cmd == nil {
		t.Fatal(w.status)
	}
	for _, pane := range []int{2, 3} {
		mapping := w.settings.Outputs[pane].Plugin.(map[string]any)
		if !reflect.DeepEqual(mapping, copied) {
			t.Fatal("broadcast failed", pane, mapping)
		}
		if w.panes[pane-1].generation == 0 {
			t.Fatal("output was not rerun", pane)
		}
	}
	copied["merge-key"].(map[string]any)["conflicts"] = "last"
	for _, pane := range []int{2, 3} {
		mapping := w.settings.Outputs[pane].Plugin.(map[string]any)
		if mapping["merge-key"].(map[string]any)["conflicts"] != "first" {
			t.Fatal("broadcast shared maps")
		}
	}
	w.settings.Count = 1
	w.active = 0
	for _, c := range w.pluginControls() {
		if c.field == "copy-pane" && len(c.choices) != 2 {
			t.Fatal("copy shown for one pane")
		}
	}
}

func TestPluginFileActions(t *testing.T) {
	w := testWorkbench(t)
	path := filepath.Join(t.TempDir(), "plugins.yaml")
	original := w.settings.Outputs[w.active+1].Plugin
	w.pluginFileAction("write to file", path)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, w.settings.Outputs[w.active+1].Plugin) {
		t.Fatal("export changed settings")
	}
	os.WriteFile(path, []byte("merge-key: false\n"), 0o600)
	w.pluginFileAction("write to file", path)
	if !w.pluginUI.prompt {
		t.Fatal("missing overwrite prompt")
	}
	w.pluginFileAction("overwrite", "no")
	data, _ := os.ReadFile(path)
	if string(data) != "merge-key: false\n" {
		t.Fatal("overwrote without confirmation")
	}
	if w.pluginFileAction("read from file", path) == nil {
		t.Fatal(w.status)
	}
	want := w.settings.Outputs[w.active+1].Plugin
	w.pluginFileAction("read from file", path+"-missing")
	if !reflect.DeepEqual(want, w.settings.Outputs[w.active+1].Plugin) {
		t.Fatal("failed read changed settings")
	}
	w.pluginFileAction("overwrite", "yes")
	data, _ = os.ReadFile(path)
	mapping, err := parsePluginFile(data)
	if err != nil || !reflect.DeepEqual(want, mapping) {
		t.Fatal(string(data), err)
	}
}

func TestSingleImplementationSelectorHidden(t *testing.T) {
	w := testWorkbench(t)
	counts := map[string]int{}
	mapping := map[string]any{}
	for _, registration := range yaml.RegisteredPlugins() {
		counts[registration.API]++
		mapping[registration.API] = true
	}
	o := w.settings.Outputs[1]
	o.Plugin = mapping
	w.settings.Outputs[1] = o
	selectors := map[string]bool{}
	for _, control := range w.pluginControls() {
		if control.field == "implementation" {
			selectors[control.api] = true
		}
	}
	for api, count := range counts {
		if selectors[api] != (count > 1) {
			t.Fatalf("%s: %d implementations, selector shown: %v",
				api, count, selectors[api])
		}
	}
}

func TestPluginDefaultChoices(t *testing.T) {
	registered := false
	for _, r := range yaml.RegisteredPlugins() {
		if r.API == "tab-indent" {
			registered = true
		}
	}
	if !registered {
		if err := tabindent.Register(); err != nil {
			t.Fatal(err)
		}
	}
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"tab-indent": true}
	w.settings.Outputs[1] = o
	find := func(field string) pluginControl {
		t.Helper()
		for _, c := range w.pluginControls() {
			if c.api == "tab-indent" && c.field == field {
				return c
			}
		}
		t.Fatal("missing field", field)
		return pluginControl{}
	}
	mode := find("mode")
	if mode.label != "  mode: ▾" || !reflect.DeepEqual(mode.choices, []string{"default (auto)", "auto", "tabs"}) {
		t.Fatal(mode)
	}
	w.pluginUI.control = mode
	if w.setPluginValue("tabs") == nil {
		t.Fatal(w.status)
	}
	if find("load").choices[0] != "default (tabs)" {
		t.Fatal(find("load"))
	}
	w.setPluginValue("auto")
	if find("mode").label != "  mode: auto ▾" {
		t.Fatal("explicit default value not displayed", find("mode"))
	}
	mapping := w.settings.Outputs[1].Plugin.(map[string]any)
	if pluginConfig("tab-indent", mapping["tab-indent"])["mode"] != "auto" {
		t.Fatal("explicit default value not stored")
	}
	w.setPluginValue("default (auto)")
	mapping = w.settings.Outputs[1].Plugin.(map[string]any)
	if _, ok := pluginConfig("tab-indent", mapping["tab-indent"])["mode"]; ok {
		t.Fatal("default choice did not remove override")
	}
	if find("mode").label != "  mode: ▾" {
		t.Fatal(find("mode"))
	}
	if find("load").choices[0] != "default (auto)" {
		t.Fatal(find("load"))
	}
}

func TestPluginDependentControls(t *testing.T) {
	for _, tc := range []struct {
		name, api string
		config    any
		fields    []string
	}{
		{"v3", "error-format", "v3", []string{"formatter"}},
		{"v3 mapping", "error-format", map[string]any{"v3": map[string]any{}}, []string{"formatter"}},
		{"v4", "error-format", "v4", []string{"formatter", "position"}},
		{"default formatter", "error-format", true, []string{"formatter", "position"}},
		{"tab auto", "tab-indent", true, []string{"mode", "load", "dump", "auto"}},
		{"tab mode", "tab-indent", map[string]any{"mode": "tabs"}, []string{"mode", "load", "dump"}},
		{"explicit auto load", "tab-indent", map[string]any{"mode": "tabs", "load": "auto"}, []string{"mode", "load", "dump", "auto"}},
		{"spaces load", "tab-indent", map[string]any{"load": "spaces"}, []string{"mode", "load", "dump"}},
		{"tabs load", "tab-indent", map[string]any{"load": "tabs", "auto": "stream"}, []string{"mode", "load", "dump"}},
		{"limits", "loader-limits", true, []string{"depth", "alias"}},
		{"aliases", "alias-data", map[string]any{"path": true, "stream": false}, []string{"stream", "path", "env", "file"}},
		{"merge", "merge-key", true, []string{"multiple", "conflicts"}},
		{"parser", "yaml-parser", "go-yaml", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := testWorkbench(t)
			o := w.settings.Outputs[1]
			o.Plugin = map[string]any{tc.api: tc.config}
			w.settings.Outputs[1] = o
			var fields []string
			for _, c := range w.pluginControls() {
				if c.api == tc.api && c.field != "state" && c.field != "implementation" {
					fields = append(fields, c.field)
				}
			}
			if !reflect.DeepEqual(fields, tc.fields) {
				t.Fatal(fields, tc.fields)
			}
		})
	}
	for _, api := range []string{"error-format", "tab-indent", "alias-data", "merge-key", "loader-limits", "yaml-parser"} {
		for _, field := range pluginFields(api) {
			if pluginFieldApplies(api, field.field, map[string]any{"name": "custom"}) {
				t.Fatal("built-in field offered for custom implementation", api, field.field)
			}
		}
	}
}

func TestAliasEnvironmentControl(t *testing.T) {
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"alias-data": map[string]any{
		"env": []any{"HOME", "USER"},
	}}
	w.settings.Outputs[1] = o
	var control pluginControl
	for _, c := range w.pluginControls() {
		if c.api == "alias-data" && c.field == "env" {
			control = c
		}
	}
	if !reflect.DeepEqual(control.choices, []string{"default (false)", "false", "true"}) {
		t.Fatal("unexpected environment choices", control)
	}
	// Editing another field must preserve the editor's environment selector.
	w.pluginUI.control = pluginControl{api: "alias-data", field: "path"}
	w.setPluginValue("true")
	cfg := w.settings.Outputs[1].Plugin.(map[string]any)["alias-data"].(map[string]any)
	if !reflect.DeepEqual(cfg["env"], []any{"HOME", "USER"}) {
		t.Fatal("environment selector lost", cfg)
	}
	w.pluginUI.control = control
	for _, value := range []string{"true", "false", "default (false)"} {
		w.setPluginValue(value)
		cfg = w.settings.Outputs[1].Plugin.(map[string]any)["alias-data"].(map[string]any)
		if value == "default (false)" {
			if _, exists := cfg["env"]; exists {
				t.Fatal("default retained an override", cfg)
			}
		} else if cfg["env"] != (value == "true") {
			t.Fatal("environment option is not the selected boolean", cfg)
		}
	}
}

func TestHiddenPluginFieldCannotChangeConfiguration(t *testing.T) {
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"error-format": "v3", "tab-indent": map[string]any{"mode": "tabs", "auto": "stream"}}
	w.settings.Outputs[1] = o
	before, _ := yaml.Dump(o.Plugin)
	for _, c := range []pluginControl{
		{api: "error-format", field: "position"},
		{api: "tab-indent", field: "auto"},
	} {
		w.pluginUI.control = c
		if w.setPluginValue("default (short)") != nil {
			t.Fatal("hidden field accepted")
		}
		after, _ := yaml.Dump(w.settings.Outputs[1].Plugin)
		if string(before) != string(after) {
			t.Fatal("hidden field changed configuration")
		}
	}
	w.pluginUI.control = pluginControl{api: "error-format", field: "formatter"}
	if w.setPluginValue("v4") == nil {
		t.Fatal(w.status)
	}
	found := false
	for _, c := range w.pluginControls() {
		if c.api == "error-format" && c.field == "position" {
			found = true
		}
	}
	if !found {
		t.Fatal("v4 position did not return")
	}
}

func TestSessionPluginStorage(t *testing.T) {
	s := defaultWorkspace()
	text := "example\n"
	for i, o := range s.Outputs {
		o.Text = &text
		s.Outputs[i] = o
	}
	data, err := encodeWorkspace(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "    plugins: {}") != 2 || strings.Count(string(data), "# See: https://github.com/yaml/go-yaml/blob/main/docs/plugin.md#yaml-configuration") != 1 {
		t.Fatal(string(data))
	}
	for _, entry := range strings.Split(string(data), "    plugins:")[1:] {
		if !strings.Contains(entry, "    output:") {
			t.Fatal("plugins not before output")
		}
	}
	legacy := "layout: grid\noutputs:\n  1:\n    plugin:\n      alias-data:\n        env: [HOME, USER]\n"
	restored, err := decodeWorkspace([]byte(legacy))
	if err != nil {
		t.Fatal(err)
	}
	data, err = encodeWorkspace(restored)
	if err != nil || strings.Contains(string(data), "    plugin:") || !strings.Contains(string(data), "    plugins:") {
		t.Fatal(string(data), err)
	}
	again, err := decodeWorkspace(data)
	if err != nil || !reflect.DeepEqual(again.Outputs[1].Plugin, restored.Outputs[1].Plugin) {
		t.Fatal(err, again)
	}
	if _, err := decodeWorkspace([]byte("outputs:\n  1:\n    plugin: null\n    plugins: {}\n")); err == nil {
		t.Fatal("accepted both spellings")
	}
}

func TestOptionsCtrlVUsesSessionForEveryControl(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("output")
	for _, index := range w.outputControlIndices() {
		w.panes[w.active].editor.controls.selected = index
		_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
		if cmd == nil || !w.editing || w.pluginUI.temporary || w.pluginUI.path != "" {
			t.Fatal("Ctrl-V did not use session", index)
		}
		w.Update(workEditor{config: true})
		if w.invalid != "" {
			t.Fatal(w.invalid)
		}
	}
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"alias-data": map[string]any{"env": []any{"HOME", "USER"}}}
	next := w.settings
	next.Outputs = map[int]outputSettings{1: o, 2: w.settings.Outputs[2]}
	data, err := encodeWorkspace(next)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(w.sessionPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	generation := w.panes[0].generation
	w.Update(workEditor{config: true})
	if w.invalid != "" || !reflect.DeepEqual(w.settings.Outputs[1].Plugin, o.Plugin) || w.panes[0].generation <= generation {
		t.Fatal("session plugin edit not loaded and refreshed", w.invalid)
	}
}
