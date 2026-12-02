// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import "strings"

const (
	tuiConfigKey   = "ctrl+o"
	tuiHelpKey     = "ctrl+h"
	tuiPaneEditKey = "ctrl+v"
	tuiRunKey      = "ctrl+r"
	tuiCommandKey  = "ctrl+s"
	tuiLayoutKey   = "ctrl+n"
	tuiMaximizeKey = "ctrl+x"
	tuiClearKey    = "ctrl+l"
	tuiInsertKey   = "ctrl+g"
	tuiPaneKey     = "ctrl+p"
	tuiTabKey      = "ctrl+t"
	tuiQuitKey     = "ctrl+q"
	tuiSuspendKey  = "ctrl+z"
)

func tuiKeyLabel(key string) string {
	parts := strings.Split(key, "+")
	for i, part := range parts {
		switch part {
		case "ctrl":
			parts[i] = "Ctrl"
		case "alt":
			parts[i] = "Alt"
		default:
			parts[i] = strings.ToUpper(part)
		}
	}
	return strings.Join(parts, "-")
}

func tuiShortcutHelp(separator string) string {
	bindings := []struct{ key, action string }{
		{tuiInsertKey, "give focused output to input"},
		{tuiHelpKey, "help pane"},
		{tuiClearKey, "clear and focus input"},
		{tuiLayoutKey, "next layout configuration"},
		{tuiConfigKey, "option settings pane"},
		{tuiPaneKey, "then 0 for input, 1-6 for outputs"},
		{tuiQuitKey, "save and quit"},
		{tuiRunKey, "run"},
		{tuiCommandKey, "show CLI command"},
		{tuiTabKey, "insert a hard tab in input"},
		{tuiPaneEditKey, "open pane in editor (default vim)"},
		{tuiSuspendKey, "suspend (fg to resume)"},
	}
	var labels []string
	for _, binding := range bindings {
		labels = append(labels, tuiKeyLabel(binding.key)+" — "+binding.action)
	}
	return strings.Join(labels, separator)
}
