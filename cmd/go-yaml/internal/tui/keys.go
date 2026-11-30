// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import "strings"

const (
	tuiConfigKey   = "ctrl+o"
	tuiHelpKey     = "ctrl+h"
	tuiEditKey     = "ctrl+e"
	tuiRunKey      = "ctrl+r"
	tuiCommandKey  = "ctrl+s"
	tuiLayoutKey   = "ctrl+n"
	tuiMaximizeKey = "ctrl+x"
	tuiClearKey    = "ctrl+l"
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
		{tuiConfigKey, "toggle options pane"},
		{tuiHelpKey, "toggle help pane"},
		{tuiEditKey, "external edit current pane"},
		{tuiRunKey, "run"},
		{tuiCommandKey, "show CLI command"},
		{tuiLayoutKey, "change layout"},
		{tuiClearKey, "clear and focus input"},
		{tuiQuitKey, "save and quit"},
		{tuiSuspendKey, "suspend (fg to resume)"},
	}
	var labels []string
	for _, binding := range bindings {
		labels = append(labels, tuiKeyLabel(binding.key)+" "+binding.action)
	}
	return strings.Join(labels, separator)
}
