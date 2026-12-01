// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
)

type optionSettings struct {
	Defaults string           `yaml:"version-defaults"`
	Plugins  map[string]any   `yaml:"plugins,omitempty"`
	Indent   *int             `yaml:"indent"`
	Width    *int             `yaml:"line-width"`
	Options  map[string]*bool `yaml:",inline"`
}

func optionsSnapshot(o outputSettings) optionSettings {
	return optionSettings{Defaults: o.Defaults, Indent: o.Indent, Width: o.Width, Options: o.Options}
}

func (w *workbench) settingsChoices() []string {
	choices := []string{"read from file", "write to file"}
	if w.settings.Count > 1 {
		for i := 0; i < w.settings.Count; i++ {
			if i != w.active {
				choices = append(choices, fmt.Sprintf("copy to OUTPUT-%d", i+1))
			}
		}
		choices = append(choices, "copy to all OUTPUTs")
	}
	return choices
}

func (w *workbench) optionSettingsAction(action, value string) tea.Cmd {
	if action != "menu" {
		return w.pluginFileAction("options:"+action, value)
	}
	if value == "read from file" || value == "write to file" {
		if w.host != nil {
			return w.browserFile(true, value)
		}
		w.pluginUI.control = pluginControl{field: "options:" + value}
		w.pluginUI.input = textinput.New()
		w.pluginUI.input.Focus()
		w.pluginUI.input.Width = 45
		w.pluginUI.prompt = true
		w.title = "Option settings: " + value
		w.modal = "Filename. Enter: apply; Esc: cancel"
		return textinput.Blink
	}
	var targets []int
	if value == "copy to all OUTPUTs" {
		for i := 0; i < w.settings.Count; i++ {
			if i != w.active {
				targets = append(targets, i)
			}
		}
	} else {
		var pane int
		if _, err := fmt.Sscanf(value, "copy to OUTPUT-%d", &pane); err != nil ||
			pane < 1 || pane > w.settings.Count || pane == w.active+1 {
			w.status = "Invalid target output pane"
			return nil
		}
		targets = []int{pane - 1}
	}
	data, err := yaml.Dump(optionsSnapshot(w.settings.Outputs[w.active+1]))
	if err != nil {
		w.status = err.Error()
		return nil
	}
	return w.applyOptionSettings(data, targets)
}

func (w *workbench) applyOptionSettings(data []byte, targets []int) tea.Cmd {
	fail := func(err error) tea.Cmd { w.status = err.Error(); return nil }
	copies := map[int]outputSettings{}
	for _, slot := range targets {
		var settings optionSettings
		if err := yaml.Load(data, &settings, yaml.WithUniqueKeys(), yaml.WithSingleDocument()); err != nil {
			return fail(err)
		}
		for name := range settings.Options {
			known := false
			for _, key := range tuiBooleans {
				if name == key {
					known = true
					break
				}
			}
			if !known {
				return fail(fmt.Errorf("unknown option %q", name))
			}
		}
		if strings.TrimSpace(settings.Defaults) == "" {
			settings.Defaults = "none"
		}
		o := w.settings.Outputs[slot+1]
		o.Defaults, o.Indent, o.Width, o.Options = settings.Defaults, settings.Indent, settings.Width, settings.Options
		if _, err := o.session(w.settings.Live, 0); err != nil {
			return fail(err)
		}
		copies[slot] = o
	}
	for slot, o := range copies {
		w.settings.Outputs[slot+1] = o
	}
	w.sync()
	if err := w.save(); err != nil {
		return fail(err)
	}
	var cmds []tea.Cmd
	for _, slot := range targets {
		cmds = append(cmds, w.run(slot))
	}
	return tea.Batch(cmds...)
}

// settingsFileData updates one section while retaining the other section.
func settingsFileData(path string, data []byte, options, overwrite bool) ([]byte, error) {
	var old []byte
	if overwrite {
		var err error
		old, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
	}
	return mergeSettingsData(old, data, options)
}

func mergeSettingsData(old, data []byte, options bool) ([]byte, error) {
	var fresh map[string]any
	if err := yaml.Load(data, &fresh); err != nil {
		return nil, err
	}
	if !options {
		fresh = map[string]any{"plugins": fresh}
	}
	if len(old) == 0 {
		return yaml.Dump(fresh)
	}
	var existing map[string]any
	if err := yaml.Load(old, &existing, yaml.WithUniqueKeys(), yaml.WithSingleDocument()); err != nil {
		return nil, err
	}
	if existing == nil {
		existing = map[string]any{}
	}
	// A legacy bare plugin mapping has no option keys or plugins wrapper.
	_, shared := existing["plugins"]
	optionKeys := append([]string{"version-defaults", "indent", "line-width"}, tuiBooleans...)
	for _, key := range optionKeys {
		if _, ok := existing[key]; ok {
			shared = true
		}
	}
	if !shared && len(existing) > 0 {
		existing = map[string]any{"plugins": existing}
	}
	if options {
		for _, key := range optionKeys {
			delete(existing, key)
		}
		for key, value := range fresh {
			existing[key] = value
		}
	} else {
		existing["plugins"] = fresh["plugins"]
	}
	return yaml.Dump(existing)
}
