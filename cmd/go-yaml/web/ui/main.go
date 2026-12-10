//go:build js && wasm

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/climit-cc/climit/browser"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/tui"
	"go.yaml.in/yaml/v4/plugin/tabindent"
)

func main() {
	if err := tabindent.Register(); err != nil {
		panic(err)
	}
	browser.RunProfile(tui.App)
}
