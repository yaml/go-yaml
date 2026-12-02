//go:build !darwin && !freebsd && !linux && !netbsd && !openbsd && !solaris && !dragonfly

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import "github.com/atotto/clipboard"

func writeClipboard(text string) error {
	return clipboard.WriteAll(text)
}
