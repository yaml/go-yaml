//go:build js && wasm

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"syscall/js"

	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/processor"
	"go.yaml.in/yaml/v4/plugin/tabindent"
)

func main() {
	os.Clearenv()
	for k, v := range map[string]string{"HOME": "/home/yaml", "PATH": "/usr/local/bin:/usr/bin:/bin", "USER": "yaml", "TMPDIR": "/tmp", "EDITOR": "vim"} {
		_ = os.Setenv(k, v)
	}
	if err := tabindent.Register(); err != nil {
		panic(err)
	}
	run := js.FuncOf(func(_ js.Value, args []js.Value) any {
		var flags []string
		if err := json.Unmarshal([]byte(args[1].String()), &flags); err != nil {
			return map[string]any{"text": "", "error": err.Error()}
		}
		request, err := processor.BrowserRequest(flags)
		var out bytes.Buffer
		if err == nil {
			err = processor.Process(strings.NewReader(args[0].String()), &out, request)
		}
		message := ""
		if err != nil {
			message = err.Error()
		}
		return map[string]any{"text": out.String(), "error": message}
	})
	js.Global().Set("processYAML", run)
	js.Global().Call("postMessage", map[string]any{"ready": true})
	select {}
}
