// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/pluginconfig"
)

type (
	pluginControl struct {
		label, api, field string
		choices           []string
	}
	pluginInteraction struct {
		control   pluginControl
		input     textinput.Model
		prompt    bool
		path      string
		writePath string
		backup    []byte
		temporary bool
		slot      int
		failure   string
	}
)
type pluginEditorResult struct{ err error }

func pluginFields(api string) []pluginControl {
	var fields []pluginControl
	add := func(name string, choices ...string) {
		fields = append(fields, pluginControl{api: api, field: name, choices: choices})
	}
	switch api {
	case "tab-indent":
		add("mode", "default", "auto", "tabs")
		add("load", "default", "auto", "spaces", "tabs")
		add("dump", "default", "spaces", "tabs")
		add("auto", "default", "document", "stream")
	case "loader-limits":
		add("depth")
		add("alias")
	case "alias-data":
		add("stream", "default", "true", "false")
		add("path", "default", "true", "false")
		add("env", "default", "true", "false")
		add("file")
	case "merge-key":
		add("multiple", "default", "error", "combine")
		add("conflicts", "default", "first", "last", "error")
	case "error-format":
		add("formatter", "default", "v3", "v4")
		add("position", "default", "short", "long", "line")
	}
	return fields
}

func pluginConfig(api string, value any) map[string]any {
	switch v := value.(type) {
	case map[string]any:
		return v
	case string:
		if api == "error-format" && (v == "v3" || v == "v4") {
			return map[string]any{v: map[string]any{}}
		}
		if (api == "alias-data" || api == "merge-key") && v == "disable" {
			return map[string]any{"disable": true}
		}
		name, version, _ := strings.Cut(v, "@")
		c := map[string]any{"name": name}
		if version != "" {
			c["version"] = version
		}
		return c
	default:
		return map[string]any{}
	}
}

func (w *workbench) pluginControls() (controls []pluginControl) {
	source := w.settings.Outputs[w.active+1].Plugin
	defer func() {
		controls = append(controls, pluginControl{
			label: "[Plugin settings ▾]", field: "copy-pane",
			choices: w.settingsChoices(),
		})
	}()
	mapping, _ := source.(map[string]any)
	if path, ok := source.(string); ok {
		controls = append(controls, pluginControl{label: "File: " + path + " [Edit file]", field: "edit"}, pluginControl{label: "[Copy into session]", field: "copy"})
		var err error
		mapping, err = w.resolvePlugins(w.active)
		if err != nil {
			return append(controls, pluginControl{label: err.Error(), field: "readonly"})
		}
	}
	apis := map[string]bool{}
	for _, r := range yaml.RegisteredPlugins() {
		apis[r.API] = true
	}
	for api := range mapping {
		if api == "import" {
			continue
		}
		apis[api] = true
	}
	names := []string{}
	for api := range apis {
		names = append(names, api)
	}
	sort.Strings(names)
	for _, api := range names {
		value, exists := mapping[api]
		marker := "[-]"
		if exists && !pluginDisabled(api, value) {
			marker = "[+]"
		}
		controls = append(controls, pluginControl{
			label: marker + " " + api, api: api, field: "state",
		})
		if !exists || pluginDisabled(api, value) {
			continue
		}
		cfg := pluginConfig(api, value)
		choices := []string{"default"}
		for _, r := range yaml.RegisteredPlugins() {
			if r.API == api {
				name := r.Name
				if r.Version != "" {
					name += "@" + r.Version
				}
				choices = append(choices, name)
			}
		}
		selected := "default"
		if name, ok := cfg["name"].(string); ok {
			selected = name
		}
		if v, ok := cfg["version"].(string); ok {
			selected += "@" + v
		}
		// The default choice is not a separate implementation.
		if len(choices) > 2 {
			controls = append(controls, pluginControl{
				label: "  Implementation: " + selected + " ▾",
				api:   api, field: "implementation", choices: choices,
			})
		}
		if selected != "default" && selected != api {
			continue
		}
		for _, field := range pluginFields(api) {
			if !pluginFieldApplies(api, field.field, cfg) {
				continue
			}
			text := ""
			v, present := cfg[field.field]
			if api == "error-format" {
				if field.field == "formatter" {
					if _, ok := cfg["v3"]; ok {
						text = "v3"
					}
					if _, ok := cfg["v4"]; ok {
						text = "v4"
					}
				} else if inner, ok := cfg["v4"].(map[string]any); ok {
					v, present = inner["position"]
				}
			}
			if present {
				text = fmt.Sprint(v)
				if v == nil {
					text = "unlimited"
				}
			}
			if len(field.choices) > 0 {
				defaultValue := pluginFieldDefault(api, field.field, cfg)
				choices := []string{"default (" + defaultValue + ")"}
				for _, choice := range field.choices {
					if choice == defaultValue {
						choices = append(choices, choice)
					}
				}
				for _, choice := range field.choices {
					if choice != "default" && choice != defaultValue {
						choices = append(choices, choice)
					}
				}
				field.choices = choices
			}
			field.label = "  " + field.field + ":"
			if text != "" {
				field.label += " " + text
			}
			if len(field.choices) > 0 {
				field.label += " ▾"
			} else {
				field.label += " [Edit]"
			}
			controls = append(controls, field)
		}
	}
	return controls
}

func (w *workbench) pluginChanged() tea.Cmd {
	w.sync()
	if err := w.save(); err != nil {
		w.status = err.Error()
		return nil
	}
	return w.run(w.active)
}

func (w *workbench) activatePlugin(c pluginControl) tea.Cmd {
	if _, file := w.settings.Outputs[w.active+1].Plugin.(string); file && c.api != "" {
		w.status = "File settings are read-only; choose Copy into session or Edit file"
		return nil
	}
	if c.field == "readonly" {
		return nil
	}
	w.pluginUI.control = c
	switch c.field {
	case "state":
		mapping, _ := w.settings.Outputs[w.active+1].Plugin.(map[string]any)
		value, exists := mapping[c.api]
		if exists && !pluginDisabled(c.api, value) {
			return w.setPluginValue("Disabled")
		}
		return w.setPluginValue("Enabled")
	case "edit":
		return w.editPlugin()
	case "copy":
		mapping, err := w.resolvePlugins(w.active)
		if err != nil {
			w.status = err.Error()
			return nil
		}
		o := w.settings.Outputs[w.active+1]
		o.Plugin = mapping
		w.settings.Outputs[w.active+1] = o
		return w.pluginChanged()
	}
	if len(c.choices) > 0 {
		w.menu = "plugin"
		w.choice = 0
		return nil
	}
	w.pluginUI.input = textinput.New()
	w.pluginUI.input.Focus()
	w.pluginUI.input.Width = 45
	w.pluginUI.prompt = true
	w.modal = "Enter value (default or unlimited for limits). Enter: apply; Esc: cancel"
	w.title = c.label
	return textinput.Blink
}

func (w *workbench) setPluginValue(value string) tea.Cmd {
	c := w.pluginUI.control
	if strings.HasPrefix(c.field, "options:") {
		return w.optionSettingsAction(strings.TrimPrefix(c.field, "options:"), value)
	}
	// Default menu entries remove the override rather than pin its value.
	if c.api != "" && c.field != "implementation" &&
		strings.HasPrefix(value, "default (") && strings.HasSuffix(value, ")") {
		value = "default"
	}
	o := w.settings.Outputs[w.active+1]
	if c.field == "copy-pane" {
		if value == "read from file" || value == "write to file" {
			if w.host != nil {
				return w.browserFile(false, value)
			}
			w.pluginUI.control = pluginControl{field: value}
			w.pluginUI.input = textinput.New()
			w.pluginUI.input.Focus()
			w.pluginUI.input.Width = 45
			w.pluginUI.prompt = true
			w.title = value
			w.modal = "Filename. Enter: apply; Esc: cancel"
			return textinput.Blink
		}
		pane := w.active + 1
		all := value == "copy to all OUTPUTs"
		if !all {
			if _, err := fmt.Sscanf(value, "copy to OUTPUT-%d", &pane); err != nil ||
				pane < 1 || pane > w.settings.Count || pane == w.active+1 {
				w.status = "Invalid target output pane"
				return nil
			}
		}
		mapping, err := w.resolvePlugins(w.active)
		if err != nil {
			w.status = err.Error()
			return nil
		}
		data, err := yaml.Dump(mapping)
		if err != nil {
			w.status = err.Error()
			return nil
		}
		copies := map[int]map[string]any{}
		for i := 0; i < w.settings.Count; i++ {
			if (all && i == w.active) || (!all && i != pane-1) {
				continue
			}
			var copied map[string]any
			if err := yaml.Load(data, &copied); err != nil {
				w.status = err.Error()
				return nil
			}
			copies[i] = copied
		}
		for i, copied := range copies {
			target := w.settings.Outputs[i+1]
			target.Plugin = copied
			w.settings.Outputs[i+1] = target
		}
		w.sync()
		if err := w.save(); err != nil {
			w.status = err.Error()
			return nil
		}
		var cmds []tea.Cmd
		for i := 0; i < w.settings.Count; i++ {
			if _, changed := copies[i]; changed {
				cmds = append(cmds, w.run(i))
			}
		}
		return tea.Batch(cmds...)
	}
	if c.field == "read from file" || c.field == "write to file" || c.field == "overwrite" {
		return w.pluginFileAction(c.field, value)
	}
	if c.field == "source" {
		if strings.TrimSpace(value) == "" {
			w.status = "Plugin filename is required"
			return nil
		}
		o.Plugin = value
		w.settings.Outputs[w.active+1] = o
		return w.pluginChanged()
	}
	mapping, _ := o.Plugin.(map[string]any)
	if mapping == nil {
		mapping = map[string]any{}
	}
	// Clone before changing a form so invalid values cannot alter saved settings.
	data, _ := yaml.Dump(mapping)
	var next map[string]any
	yaml.Load(data, &next)
	cfg := pluginConfig(c.api, next[c.api])
	if c.field != "state" && c.field != "implementation" &&
		!pluginFieldApplies(c.api, c.field, cfg) {
		w.status = "This option does not apply to the selected plugin configuration"
		return nil
	}
	switch c.field {
	case "state":
		switch value {
		case "Default", "Disabled":
			delete(next, c.api)
		case "Enabled":
			next[c.api] = true
		}
	case "implementation":
		delete(cfg, "name")
		delete(cfg, "version")
		if value != "default" {
			name, ver, _ := strings.Cut(value, "@")
			cfg["name"] = name
			if ver != "" {
				cfg["version"] = ver
			}
		}
		next[c.api] = cfg
	case "formatter":
		delete(cfg, "v3")
		delete(cfg, "v4")
		if value != "default" {
			cfg[value] = map[string]any{}
		}
		next[c.api] = cfg
	case "position":
		inner, _ := cfg["v4"].(map[string]any)
		if inner == nil {
			inner = map[string]any{}
		}
		if value == "default" {
			delete(inner, "position")
		} else {
			inner["position"] = value
		}
		cfg["v4"] = inner
		next[c.api] = cfg
	default:
		switch {
		case value == "default" || value == "":
			delete(cfg, c.field)
		case c.api == "loader-limits":
			if value == "unlimited" {
				cfg[c.field] = nil
			} else {
				n, err := strconv.Atoi(value)
				if err != nil {
					w.status = "Enter an integer, default, or unlimited"
					return nil
				}
				cfg[c.field] = n
			}
		case (c.field == "stream" || c.field == "path" || c.field == "env") && value == "true":
			cfg[c.field] = true
		case (c.field == "stream" || c.field == "path" || c.field == "env") && value == "false":
			cfg[c.field] = false
		default:
			cfg[c.field] = value
		}
		next[c.api] = cfg
	}
	// Validate only the edited API, so unavailable plugins elsewhere remain editable.
	if v, ok := next[c.api]; ok {
		encoded, _ := yaml.Dump(map[string]any{"plugin": map[string]any{c.api: v}})
		if _, err := yaml.OptsYAML(string(encoded)); err != nil {
			w.status = err.Error()
			return nil
		}
	}
	o.Plugin = next
	w.settings.Outputs[w.active+1] = o
	return w.pluginChanged()
}

func (w *workbench) editPlugin() tea.Cmd {
	if w.host != nil {
		return w.editConfig()
	}
	u := &w.pluginUI
	u.slot = w.active
	if u.path == "" {
		if source, ok := w.settings.Outputs[w.active+1].Plugin.(string); ok {
			u.path = w.pluginPath(source)
			data, err := os.ReadFile(u.path)
			if err != nil {
				w.status = err.Error()
				u.path = ""
				return nil
			}
			u.backup = data
		} else {
			mapping, _ := w.settings.Outputs[w.active+1].Plugin.(map[string]any)
			data := []byte(pluginTemplate)
			if len(mapping) > 0 {
				encoded, err := yaml.Dump(mapping)
				if err != nil {
					w.status = err.Error()
					return nil
				}
				data = append(data, encoded...)
			}
			f, err := os.CreateTemp("", "go-yaml-plugins-*.yaml")
			if err != nil {
				w.status = err.Error()
				return nil
			}
			u.path = f.Name()
			u.backup = data
			u.temporary = true
			if _, err = f.Write(data); err != nil {
				f.Close()
				os.Remove(u.path)
				*u = pluginInteraction{}
				w.status = err.Error()
				return nil
			}
			f.Close()
		}
	}
	w.editing = true
	u.failure = ""
	w.modal = ""
	return externalPaneEditor(u.path, func(err error) tea.Msg { return pluginEditorResult{err} })
}

func (w *workbench) finishPluginEdit(editErr error) tea.Cmd {
	u := &w.pluginUI
	data, err := os.ReadFile(u.path)
	if editErr != nil {
		err = editErr
	}
	var mapping map[string]any
	if err == nil {
		mapping, err = parsePluginFile(data)
	}
	if err == nil {
		base := filepath.Dir(w.sessionPath)
		if !u.temporary {
			base = filepath.Dir(u.path)
		}
		var resolved map[string]any
		resolved, err = pluginconfig.Resolve(mapping, base)
		if err == nil {
			encoded, _ := yaml.Dump(map[string]any{"plugin": resolved})
			_, err = yaml.OptsYAML(string(encoded))
		}
	}
	if err != nil {
		u.failure = err.Error()
		w.title = "Invalid plugin configuration"
		w.modal = err.Error() + "\n\nR: re-edit  D: discard"
		return w.mouseCommand()
	}
	w.editing = false
	var cmds []tea.Cmd
	if u.temporary {
		o := w.settings.Outputs[u.slot+1]
		o.Plugin = mapping
		w.settings.Outputs[u.slot+1] = o
		os.Remove(u.path)
		cmds = append(cmds, w.run(u.slot))
	} else {
		for i := 0; i < w.settings.Count; i++ {
			if path, ok := w.settings.Outputs[i+1].Plugin.(string); ok && w.pluginPath(path) == u.path {
				cmds = append(cmds, w.run(i))
			}
		}
	}
	*u = pluginInteraction{}
	w.modal = ""
	if err := w.save(); err != nil {
		w.status = err.Error()
	}
	return tea.Batch(append(cmds, w.mouseCommand())...)
}

func (w *workbench) pluginPath(path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(w.sessionPath), path)
	}
	absolute, err := filepath.Abs(path)
	if err == nil {
		return absolute
	}
	return filepath.Clean(path)
}

func pluginDisabled(api string, value any) bool {
	if value == false {
		return true
	}
	config := pluginConfig(api, value)
	if disabled, ok := config["disable"].(bool); ok {
		return disabled
	}
	if shorthand, ok := config["disable"].(map[string]any); ok {
		return len(shorthand) == 0
	}
	return false
}

const pluginTemplate = `# Plugin configuration for this output.
# Uncomment examples to enable them. Comments alone mean no overrides.
# Import paths are relative to the session file (or the importing file).
# import: plugin-config-file.yaml
# Imports accept a plugin mapping or a CLI config with a plugins: section.
#
# Local entries override imported entries for the same plugin API.
#
# yaml-parser: go-yaml
#
# tab-indent:
#   mode: auto
#   load: auto
#   dump: tabs
#   auto: document
#
# loader-limits:
#   depth: 100
#   alias: 1000
# Use null for an unlimited limit; omit a setting for its default.
#
# alias-data:
#   stream: false
#   path: true
#   data:
#     example: {name: value}
#   file: aliases.yaml
#
# merge-key:
#   multiple: combine
#   conflicts: first
#
# error-format:
#   v4:
#     position: long
#
# Set a plugin to false to disable it explicitly.
# Only implementations linked into this executable are available.

`

func (w *workbench) pluginFileAction(action, value string) tea.Cmd {
	options := strings.HasPrefix(action, "options:")
	action = strings.TrimPrefix(action, "options:")
	kind, prefix := "Plugin", ""
	if options {
		kind, prefix = "Option", "options:"
	}

	fail := func(err error) tea.Cmd { w.status = err.Error(); return nil }
	if action == "overwrite" {
		if value != "yes" {
			return nil
		}
		value = w.pluginUI.writePath
	}
	if strings.TrimSpace(value) == "" {
		return fail(fmt.Errorf("%s filename is required", kind))
	}
	path := w.pluginPath(value)
	if action == "read from file" {
		data, err := os.ReadFile(path)
		if err != nil {
			return fail(err)
		}
		if options {
			return w.applyOptionSettings(data, []int{w.active})
		}
		mapping, err := parsePluginFile(data)
		if err != nil {
			return fail(err)
		}
		mapping, err = pluginconfig.Resolve(mapping, filepath.Dir(path))
		if err != nil {
			return fail(err)
		}
		encoded, err := yaml.Dump(map[string]any{"plugin": mapping})
		if err != nil {
			return fail(err)
		}
		if _, err = yaml.OptsYAML(string(encoded)); err != nil {
			return fail(err)
		}
		o := w.settings.Outputs[w.active+1]
		o.Plugin = mapping
		w.settings.Outputs[w.active+1] = o
		return w.pluginChanged()
	}
	var data []byte
	var err error
	if options {
		data, err = yaml.Dump(optionsSnapshot(w.settings.Outputs[w.active+1]))
	} else {
		var mapping map[string]any
		mapping, err = w.resolvePlugins(w.active)
		if err == nil {
			data, err = yaml.Dump(mapping)
		}
	}
	if err != nil {
		return fail(err)
	}
	data, err = settingsFileData(path, data, options, action == "overwrite")
	if err != nil {
		return fail(err)
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if action == "overwrite" {
		flags = os.O_WRONLY | os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o600)
	if os.IsExist(err) && action != "overwrite" {
		w.pluginUI.writePath = path
		w.pluginUI.control = pluginControl{field: prefix + "overwrite"}
		w.pluginUI.input = textinput.New()
		w.pluginUI.input.Focus()
		w.pluginUI.prompt = true
		w.title = "Overwrite " + path + "?"
		w.modal = "Type yes to overwrite. Enter: confirm; Esc: cancel"
		return textinput.Blink
	}
	if err != nil {
		return fail(err)
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return fail(err)
	}
	if closeErr != nil {
		return fail(closeErr)
	}
	w.pluginUI.writePath = ""
	w.status = kind + " settings written to " + path
	return nil
}

func pluginFieldDefault(api, field string, cfg map[string]any) string {
	switch api {
	case "tab-indent":
		switch field {
		case "mode":
			return "auto"
		case "load":
			if cfg["mode"] == "tabs" {
				return "tabs"
			}
			return "auto"
		case "dump":
			return "tabs"
		case "auto":
			return "document"
		}
	case "alias-data":
		if field == "path" || field == "env" {
			return "false"
		}
		if field == "stream" {
			if cfg["path"] == true {
				return "true"
			}
			for key := range cfg {
				if key != "stream" && key != "disable" && key != "name" && key != "version" {
					return "false"
				}
			}
			return "true"
		}
	case "merge-key":
		if field == "multiple" {
			return "inherit loader"
		}
		return "first"
	case "error-format":
		if field == "formatter" {
			return "v4"
		}
		return "short"
	}
	return "default"
}

// Field visibility and edits use the same applicability rules.
func pluginFieldApplies(api, field string, cfg map[string]any) bool {
	if name, ok := cfg["name"].(string); ok && name != "" && name != api {
		return false
	}
	switch api {
	case "error-format":
		if field == "position" {
			_, v3 := cfg["v3"]
			return !v3
		}
	case "tab-indent":
		if field == "auto" {
			load, _ := cfg["load"].(string)
			if load == "" {
				load = pluginFieldDefault(api, "load", cfg)
			}
			return load == "auto"
		}
	}
	return true
}
