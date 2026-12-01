// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package processor

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var testBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "processor-test")
	if err != nil {
		panic(err)
	}
	testBinary = filepath.Join(dir, "go-yaml")
	cmd := exec.Command("go", "build", "-o", testBinary, "../..")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.RemoveAll(dir)
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
