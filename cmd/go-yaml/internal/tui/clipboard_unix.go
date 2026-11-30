//go:build darwin || freebsd || linux || netbsd || openbsd || solaris || dragonfly

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

func writeClipboard(text string) error {
	var candidates [][]string
	if runtime.GOOS == "darwin" {
		candidates = append(candidates, []string{"pbcopy"})
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		candidates = append(candidates, []string{"wl-copy"})
	}
	candidates = append(candidates,
		[]string{"xclip", "-in", "-selection", "clipboard"},
		[]string{"xsel", "--input", "--clipboard"},
		[]string{"termux-clipboard-set"},
		[]string{"clip.exe"},
	)
	for _, args := range candidates {
		path, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		return runClipboardCommand(exec.Command(path, args[1:]...), text)
	}
	return errors.New("no clipboard utility available")
}

func runClipboardCommand(cmd *exec.Cmd, text string) error {
	// Clipboard owners may outlive this command to serve paste requests.
	// Keep them outside the process group suspended by Bubble Tea's Ctrl-Z.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
