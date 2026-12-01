// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"go.yaml.in/yaml/v4"
)

func TestBrowserStorageFailureAllowsProcessing(t *testing.T) {
	w := testWorkbench(t)
	w.host = &BrowserHost{Save: func([]byte) error { return errors.New("storage full") }}
	if cmd := w.runAll(); cmd == nil {
		t.Fatal("storage failure prevented processing")
	}
	if w.status != "storage full" {
		t.Fatal(w.status)
	}
}

func TestBrowserSettingsMergeAndInvalidImport(t *testing.T) {
	w := testWorkbench(t)
	var exported string
	w.host = &BrowserHost{Save: func([]byte) error { return nil }, Download: func(_ string, text string) error { exported = text; return nil }}
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"alias-data": map[string]any{"env": []any{"HOME", "USER"}}}
	w.settings.Outputs[1] = o
	w.finishBrowserFile(browserFileResult{slot: 0, action: "write to file", apply: true, data: []byte("indent: 4\nplugins: {}\n")})
	var parsed map[string]any
	if err := yaml.Load([]byte(exported), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["indent"] != 4 || !strings.Contains(exported, "HOME") {
		t.Fatal(exported)
	}
	before, _ := encodeWorkspace(w.settings)
	w.finishBrowserFile(browserFileResult{action: "session", apply: true, data: []byte("outputs: [")})
	after, _ := encodeWorkspace(w.settings)
	if string(before) != string(after) {
		t.Fatal("invalid import changed workspace")
	}
	if w.status == "Ready" {
		t.Fatal("missing import error")
	}
}

func TestBrowserReferencesPreservedButCannotRun(t *testing.T) {
	w := testWorkbench(t)
	w.host = &BrowserHost{}
	for _, source := range []any{"plugins.yaml", map[string]any{"import": "plugins.yaml"}} {
		o := w.settings.Outputs[1]
		o.Plugin = source
		w.settings.Outputs[1] = o
		if _, err := w.resolvePlugins(0); err == nil || !strings.Contains(err.Error(), "browser") {
			t.Fatal(err)
		}
		data, err := encodeWorkspace(w.settings)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "plugins.yaml") {
			t.Fatal("lost reference")
		}
	}
}

func TestBrowserGlobalOptions(t *testing.T) {
	w := testWorkbench(t)
	w.host = &BrowserHost{Save: func([]byte) error { return nil }}
	w.settings.Live = false
	w.settings.Mouse = false
	w.sync()
	if !w.settings.Live || !w.settings.Mouse {
		t.Fatal("browser settings must enable live processing and mouse support")
	}
	w.sidebar = "global"
	rows := strings.Join(w.sideRows(), "\n")
	if strings.Contains(rows, "Live run") || strings.Contains(rows, "Mouse support") {
		t.Fatal("browser shows terminal-only switches")
	}
	w.globalRow = 0
	w.activateSide()
	if w.menu != "count" {
		t.Fatal("first browser option must select output count")
	}
	w.globalRow = 1
	w.activateSide()
	if w.menu != "layout" {
		t.Fatal("second browser option must select layout")
	}
}

func TestBrowserPhoneLayout(t *testing.T) {
	w := testWorkbench(t)
	w.host = &BrowserHost{}
	w.settings.Count = 2
	count := w.settings.Count
	layout := w.settings.Layout
	w.width, w.height = 44, 48
	w.geometry()
	if w.inputRect.w != 44 || w.panes[0].rect.w != 44 || w.panes[0].rect.y <= w.inputRect.y {
		t.Fatal("phone should stack input and first output")
	}
	for _, pane := range w.panes[1:] {
		if pane.rect.w != 0 {
			t.Fatal("extra output visible on phone")
		}
	}
	for _, side := range []string{"global", "help", "output"} {
		w.openSide(side)
		if w.sideRect.w != 44 || w.inputRect.w != 0 {
			t.Fatal("sidebar must fill phone")
		}
		w.mouse(tea.MouseMsg{X: w.sideRect.x + w.sideRect.w - 5, Y: w.sideRect.y + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		if w.sidebar != "" || w.inputRect.w != 44 {
			t.Fatal("close should restore panes")
		}
	}
	w.width, w.height = 160, 40
	w.geometry()
	if w.settings.Count != count || w.settings.Layout != layout || w.panes[1].rect.w == 0 {
		t.Fatal("desktop configuration was not preserved")
	}
}
