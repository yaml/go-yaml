// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"path/filepath"
	"strings"
)

func tuiCLICommand(binary, cwd string, args []string, input ...string) (string, error) {
	args, _, err := splitInputArgs(args)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(cwd, binary)
	if err != nil {
		return "", err
	}
	relative = filepath.ToSlash(relative)
	if !strings.HasPrefix(relative, "../") {
		relative = "./" + relative
	}
	// Generated pane arguments start with the output format.
	// Put it last in the displayed command without changing processing args.
	if len(args) > 0 {
		for _, mode := range tuiModes {
			if args[0] == mode {
				args = append(append([]string{}, args[1:]...), args[0])
				break
			}
		}
	}
	parts := []string{shellQuote(relative)}
	for _, arg := range args {
		parts = append(parts, shellQuote(arg))
	}
	if len(input) > 0 {
		if strings.ContainsRune(input[0], 0) {
			return "", errors.New("bash here-strings cannot represent NUL bytes")
		}
		text := strings.TrimSuffix(input[0], "\n")
		text = strings.NewReplacer("\\", "\\\\", "'", "\\'", "\n", "\\n", "\r", "\\r", "\t", "\\t").Replace(text)
		return "<<<$'" + text + "' " + strings.Join(parts, " "), nil
	}
	parts = append(parts, ".go-yaml/input.yaml")
	return strings.Join(parts, " "), nil
}

func shellQuote(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' || strings.ContainsRune("_@%+=:,./-", r))
	}) == -1 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
