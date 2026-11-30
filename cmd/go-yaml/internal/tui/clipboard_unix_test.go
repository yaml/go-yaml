//go:build darwin || freebsd || linux || netbsd || openbsd || solaris || dragonfly

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestClipboardProcessGroup(t *testing.T) {
	if os.Getenv("GO_YAML_CLIPBOARD_HELPER") == "1" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			os.Exit(1)
		}
		fmt.Printf("%d\n%s", syscall.Getpgrp(), data)
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestClipboardProcessGroup$")
	cmd.Env = append(os.Environ(), "GO_YAML_CLIPBOARD_HELPER=1")
	var output bytes.Buffer
	cmd.Stdout = &output
	text := "clipboard text\nwith a second line"
	if err := runClipboardCommand(cmd, text); err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(output.String(), "\n", 2)
	group, err := strconv.Atoi(parts[0])
	if err != nil || group == syscall.Getpgrp() || group != cmd.Process.Pid {
		t.Fatalf("clipboard helper was not isolated: %q, %v", output.String(), err)
	}
	if len(parts) != 2 || parts[1] != text {
		t.Fatalf("clipboard content changed: %q", output.String())
	}
}
