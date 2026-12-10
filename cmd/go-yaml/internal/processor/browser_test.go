// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package processor

import (
	"bytes"
	"strings"
	"testing"
)

func TestBrowserRejectsHostDependencies(t *testing.T) {
	for _, args := range [][]string{
		{"-y", "-C", "options.yaml"},
		{"-y", "input.yaml"},
		{"-y", "--plugin", "{import: plugins.yaml}"},
		{"-y", "--plugin", "{alias-data: {file: data.yaml}}"},
	} {
		if _, err := BrowserRequest(args); err == nil {
			t.Fatal("accepted host dependency", args)
		}
	}
	request, err := BrowserRequest([]string{"-y", "--plugin", "{alias-data: {env: false}}"})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = Process(strings.NewReader("a: b\n"), &out, request); err != nil {
		t.Fatal(err)
	}
	if out.String() != "a: b\n" {
		t.Fatal(out.String())
	}
}

func TestBrowserDisabledAliasDataIgnoresFile(t *testing.T) {
	request, err := BrowserRequest([]string{"-y", "--plugin", "{alias-data: {disable: true, file: missing.yaml}}"})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Process(strings.NewReader("a: &x b\n"), &out, request); err != nil {
		t.Fatalf("disabled policy tried to load its file: %v", err)
	}
	out.Reset()
	if err := Process(strings.NewReader("a: &x b\nc: *x\n"), &out, request); err == nil ||
		!strings.Contains(err.Error(), "aliases are disabled") {
		t.Fatalf("expected alias rejection, got %v", err)
	}
}
