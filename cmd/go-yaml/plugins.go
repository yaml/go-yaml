// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

type pluginFlags []string

func (s *pluginFlags) String() string {
	if s == nil {
		return ""
	}
	return fmt.Sprint(*s)
}

func (s *pluginFlags) Set(value string) error {
	if value == "" || value == "help" || value == "?" {
		printAvailablePlugins()
		os.Exit(0)
	}
	*s = append(*s, value)
	return nil
}

func printAvailablePlugins() {
	fmt.Println("Available plugins for --plugin (linked into this executable):")
	for _, p := range yaml.RegisteredPlugins() {
		selector := p.API
		if p.Name != p.API {
			selector += "=" + p.Name
		}
		if p.Version != "" {
			selector += "@" + p.Version
		}
		suffix := ""
		if p.Default {
			suffix = " (default implementation)"
		}
		fmt.Printf("  %s%s\n", selector, suffix)
	}
	fmt.Println("\nSelect with API[=NAME][@VERSION] or a YAML mapping; repeat --plugin for overrides.")
	fmt.Println("Default implementation does not mean enabled.")
}

// barePluginFlag follows flag parsing boundaries, skipping other flags' values.
func barePluginFlag(args []string, flags *flag.FlagSet) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" || arg == "-" || !strings.HasPrefix(arg, "-") {
			return false
		}
		key := strings.TrimLeft(arg, "-")
		if strings.Contains(key, "=") {
			continue
		}
		f := flags.Lookup(key)
		if f == nil {
			return false
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		if key == "plugin" && (i+1 == len(args) || strings.HasPrefix(args[i+1], "-")) {
			return true
		}
		i++
	}
	return false
}
