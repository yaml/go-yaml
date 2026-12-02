// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLaunchSessionBrowser(t *testing.T) {
	for _, platform := range []string{"linux", "darwin"} {
		t.Run(platform, func(t *testing.T) {
			dir := t.TempDir()
			name := "xdg-open"
			if platform == "darwin" {
				name = "open"
			}
			capture := filepath.Join(dir, "url")
			t.Setenv("CAPTURE", capture)
			t.Setenv("PATH", dir)
			path := filepath.Join(dir, name)
			script := "#!/bin/sh\nprintf '%s' \"$1\" > \"$CAPTURE\"\n"
			if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			link := "https://example.org/#session=test&literal=$(nothing)"
			if err := launchSessionBrowser(platform, link); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(capture)
			if err != nil || string(got) != link {
				t.Fatalf("URL changed: %q, %v", got, err)
			}
			if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			if launchSessionBrowser(platform, link) == nil {
				t.Fatal("opener failure was ignored")
			}
		})
	}
}

func TestWebUsesCurrentSessionAndIsTerminalOnly(t *testing.T) {
	w := testWorkbench(t)
	w.base.input.SetValue("current: input\n")
	link, err := w.sessionURL()
	if err != nil {
		t.Fatal(err)
	}
	data, err := UnshareSession(link)
	if err != nil || !strings.Contains(string(data), "current: input") {
		t.Fatalf("wrong snapshot: %s, %v", data, err)
	}
	if !strings.Contains(w.View(), "[Web]") {
		t.Fatal("missing terminal Web button")
	}
	w.host = &BrowserHost{}
	if strings.Contains(w.View(), "[Web]") || w.openWeb() != nil {
		t.Fatal("Web is available in browser")
	}
	for _, target := range w.targets() {
		if target.kind == "web" {
			t.Fatal("browser can focus Web")
		}
	}
}
