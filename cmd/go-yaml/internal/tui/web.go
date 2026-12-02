// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"fmt"
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

var RepositoryURL = "https://github.com/yaml/go-yaml"

type webOpenResult struct{ err error }

func OpenSessionBrowser(link string) error {
	return launchSessionBrowser(runtime.GOOS, link)
}

func launchSessionBrowser(platform, link string) error {
	var command string
	switch platform {
	case "linux":
		command = "xdg-open"
	case "darwin":
		command = "open"
	default:
		return fmt.Errorf("browser opening is unsupported on %s", platform)
	}
	// Run inside a Tea command, without a shell or terminal output.
	return exec.Command(command, link).Run()
}

func (w *workbench) openRepository() tea.Cmd {
	if w.host != nil {
		return nil
	}
	return w.openWebURL(RepositoryURL, nil)
}

func (w *workbench) openWeb() tea.Cmd {
	if w.host != nil {
		return nil
	}
	link, err := w.sessionURL()
	return w.openWebURL(link, err)
}

func (w *workbench) openWebURL(link string, err error) tea.Cmd {
	if err != nil {
		w.status = err.Error()
		return nil
	}
	w.status = "Opening browser..."
	return func() tea.Msg { return webOpenResult{OpenSessionBrowser(link)} }
}
