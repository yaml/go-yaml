//go:build js && wasm

// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"syscall/js"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/tui"
	"go.yaml.in/yaml/v4/plugin/tabindent"
)

var (
	host  js.Value
	runID atomic.Int64
)

type terminalOutput struct{}

func (terminalOutput) Write(data []byte) (int, error) {
	host.Call("write", string(data))
	return len(data), nil
}

// Browser promises complete asynchronously, keeping the Go event loop runnable.
func await(p js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	ch := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, a []js.Value) any { ch <- result{value: a[0]}; return nil })
	fail := js.FuncOf(func(_ js.Value, a []js.Value) any { ch <- result{err: fmt.Errorf("%s", a[0].String())}; return nil })
	p.Call("then", ok, fail)
	r := <-ch
	ok.Release()
	fail.Release()
	return r.value, r.err
}

func main() {
	host = js.Global().Get("yamlBrowser")
	if err := tabindent.Register(); err != nil {
		panic(err)
	}
	lipgloss.SetColorProfile(termenv.TrueColor)
	reader, writer := io.Pipe()
	services := &tui.BrowserHost{
		InputArea: func(x, y, width, height int, focused bool) {
			host.Call("inputArea", x, y, width, height, focused)
		},
		ShareLoaded:      func(link string) { host.Call("shareLoaded", link) },
		ShareBase:        func() string { return host.Call("shareBase").String() },
		PhoneOrientation: func() string { return host.Call("phoneOrientation").String() },
		Load: func() ([]byte, error) {
			v := host.Call("load")
			if v.IsNull() {
				return nil, os.ErrNotExist
			}
			text := v.String()
			if strings.HasPrefix(text, "https://") || strings.HasPrefix(text, "http://") {
				data, err := tui.UnshareSession(text)
				if err == nil {
					host.Call("shareLoaded", text)
				}
				return data, err
			}
			return []byte(text), nil
		},
		Save: func(data []byte) error {
			err := host.Call("save", string(data)).String()
			if err != "" {
				return fmt.Errorf("%s", err)
			}
			return nil
		},
		Run: func(ctx context.Context, slot int, input string, args []string) (string, error) {
			data, _ := json.Marshal(args)
			done := make(chan struct{})
			id := int(runID.Add(1))
			go func() {
				select {
				case <-ctx.Done():
					host.Call("cancelRun", slot, id)
				case <-done:
				}
			}()
			v, err := await(host.Call("run", slot, input, string(data), id))
			close(done)
			if err != nil {
				return "", err
			}
			if e := v.Get("error").String(); e != "" {
				return v.Get("text").String(), fmt.Errorf("%s", e)
			}
			return v.Get("text").String(), nil
		},
		Edit: func(kind, text string, readonly bool, validate func(string) error) (string, bool, error) {
			check := js.FuncOf(func(_ js.Value, a []js.Value) any {
				if err := validate(a[0].String()); err != nil {
					return err.Error()
				}
				return ""
			})
			defer check.Release()
			v, err := await(host.Call("edit", kind, text, readonly, check))
			if err != nil {
				return "", false, err
			}
			return v.Get("text").String(), v.Get("apply").Bool(), nil
		},
		File: func(options bool, action string, data []byte) ([]byte, bool, error) {
			v, err := await(host.Call("file", options, action))
			if err != nil {
				return nil, false, err
			}
			return []byte(v.Get("text").String()), v.Get("apply").Bool(), nil
		},
		Download: func(name, text string) error { host.Call("download", name, text); return nil },
		Copy:     func(text string) error { _, err := await(host.Call("copy", text)); return err },
	}
	var program *tea.Program
	start := func() {
		program = tui.NewBrowserProgram(services, reader, terminalOutput{})
		currentProgram, currentReader, currentWriter := program, reader, writer
		go func() {
			_, err := currentProgram.Run()
			currentReader.Close()
			currentWriter.Close()
			if err != nil {
				host.Call("status", err.Error())
			}
			host.Call("stopped")
		}()
	}
	bind := func(name string, fn func([]js.Value)) {
		js.Global().Set(name, js.FuncOf(func(_ js.Value, a []js.Value) any { fn(a); return nil }))
	}
	type inputChunk struct {
		writer *io.PipeWriter
		text   string
	}
	inputQueue := make(chan inputChunk, 1024)
	go func() {
		for chunk := range inputQueue {
			_, _ = io.WriteString(chunk.writer, chunk.text)
		}
	}()
	bind("yamlInput", func(a []js.Value) { inputQueue <- inputChunk{writer, a[0].String()} })
	bind("yamlResize", func(a []js.Value) {
		msg := tea.WindowSizeMsg{Width: a[0].Int(), Height: a[1].Int()}
		p := program
		go p.Send(msg)
	})
	bind("yamlAction", func(a []js.Value) {
		msg := tui.BrowserAction{Name: a[0].String(), Text: a[1].String()}
		p := program
		go p.Send(msg)
	})
	bind("yamlResume", func(a []js.Value) { reader, writer = io.Pipe(); start(); host.Call("ready") })
	start()
	host.Call("ready")
	select {}
}
