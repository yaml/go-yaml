// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import "flag"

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
