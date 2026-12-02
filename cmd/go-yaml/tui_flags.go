// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"strings"
)

var tuiOutputFormats = map[string]string{
	"y": "yaml", "yaml": "yaml",
	"Y": "yaml-preserved", "YAML": "yaml-preserved",
	"j": "json", "json": "json",
	"J": "json-pretty", "JSON": "json-pretty",
	"t": "tokens", "token": "tokens",
	"T": "tokens-detailed", "TOKEN": "tokens-detailed",
	"e": "events", "event": "events",
	"E": "events-detailed", "EVENT": "events-detailed",
	"n": "nodes", "node": "nodes",
	"N": "nodes-detailed", "NODE": "nodes-detailed",
}

// Track each occurrence while retaining normal CLI boolean flag behavior.
type tuiOutputFlag struct {
	flag.Value
	format  string
	outputs *[]string
}

func (f tuiOutputFlag) String() string {
	if f.Value == nil {
		return "false"
	}
	return f.Value.String()
}

func (f tuiOutputFlag) IsBoolFlag() bool { return true }

func (f tuiOutputFlag) Set(value string) error {
	if err := f.Value.Set(value); err != nil {
		return err
	}
	if f.String() == "true" {
		*f.outputs = append(*f.outputs, f.format)
	}
	return nil
}

func trackOutputFlags(flags *flag.FlagSet, outputs *[]string) {
	for name, format := range tuiOutputFormats {
		if f := flags.Lookup(name); f != nil {
			f.Value = tuiOutputFlag{f.Value, format, outputs}
		}
	}
}

// optionalWebArgs supplies an empty value only for a bare web flag.
// Respect flag values and positional boundaries so filenames stay untouched.
func optionalWebArgs(args []string, flags *flag.FlagSet) []string {
	result := append([]string(nil), args...)
	for i := 0; i < len(result); i++ {
		arg := result[i]
		if arg == "--" || arg == "-" || !strings.HasPrefix(arg, "-") {
			break
		}
		name := strings.TrimLeft(arg, "-")
		if strings.Contains(name, "=") {
			continue
		}
		f := flags.Lookup(name)
		if f == nil {
			break
		}
		if name == "web" && (i+1 == len(result) || (result[i+1] != "-" && strings.HasPrefix(result[i+1], "-"))) {
			result[i] = arg + "="
			continue
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		i++
	}
	return result
}
