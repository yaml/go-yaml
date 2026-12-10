// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os/exec"
	"strings"
	"testing"

	climit "github.com/climit-cc/climit"
	"github.com/climit-cc/climit/profile"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/tui"
)

func workspaceFromLink(t *testing.T, link string) *climit.Workspace {
	t.Helper()
	data, err := tui.App.UnshareSession(link)
	if err != nil {
		t.Fatal(err)
	}
	a, err := tui.App.Open(tui.App.NewInput(), profile.Options{Browser: &climit.BrowserHost{Load: func() ([]byte, error) { return data, nil }}})
	if err != nil {
		t.Fatal(err)
	}
	w := a.Workspace
	if w.Invalid != "" {
		t.Fatal(w.Invalid)
	}
	return w
}

func TestHistoricalShare(t *testing.T) {
	const fragment = "session=v1.eJzsUTFu5DAM7P0KPeBY3Jb-yuEKQaIdZilSK1F2DOTxgYzFRkECp" +
		"EmZRqBmyOFguCocPvHsmlxFd5lIcrPZvU7OVZ8y4-z-qeAfZ7v-n9gfumEBzUYqd" +
		"XZWGk5JW8V7zbQ9Sn9o11oLxUmb5WYQtInN7nL_13ly7m9_nMvcVuqa0phPZNGSv" +
		"M2uO4RcsGLZMJ7UhqWSCkRcfGPrUyp4UiQRxQYZJkHYKdrTAHpmiBpaQrFxZ_CiQ" +
		"sHziGnKPhhUvMEndXzJTIEMUOJXcDVfxv6FdYdKPVoIyuOe8wKwEHIcLVWSlfHhd" +
		"mSsoE8gGnEcaEJBI35Ebg3hisd73-W72J-rSo_d7PjN_CcyfxsAg-Ee7w"
	w := workspaceFromLink(t, "https://example.org/#"+fragment)
	if w.Input.Value() != "sample: [one, two]\n" || w.Settings.Count != 2 {
		t.Fatal("historical input or outputs lost")
	}
}

func TestShareFlagRestoresProcessingOptions(t *testing.T) {
	const session = `layout: rows
input: |
  name: example
  unused: drop
outputs:
  1:
    format: json
    args: [--type, 'struct { Name string "yaml:\"name\"" }', --decode]
    plugins: {yaml-parser: go-yaml}
`
	share := exec.Command(testBinary, "--share", "-")
	share.Stdin = strings.NewReader(session)
	link, err := share.CombinedOutput()
	if err != nil {
		t.Fatalf("share: %v: %s", err, link)
	}
	w := workspaceFromLink(t, strings.TrimSpace(string(link)))
	flags, err := w.Bindings.PaneArgs(0)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(testBinary, flags...)
	cmd.Stdin = strings.NewReader(w.Input.Value())
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(strings.ToLower(string(out)), `"name":"example"`) || strings.Contains(string(out), "unused") {
		t.Fatalf("%q: %s (%v)", flags, out, err)
	}
}
