package main

import (
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"
)

func TestVersionMetadata(t *testing.T) {
	info := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.1.0"},
		Deps: []*debug.Module{{Path: "go.yaml.in/yaml/v4", Version: "v4.0.1"}},
	}
	cli, library := versions(info)
	if cli != "v0.1.0" || library != "v4.0.1" {
		t.Fatal(cli, library)
	}
	info.Deps[0].Replace = &debug.Module{Path: "../.."}
	_, library = versions(info)
	if library != "(devel)" {
		t.Fatal(library)
	}
	info.Deps[0].Replace.Version = "v4.0.2"
	_, library = versions(info)
	if library != "v4.0.2" {
		t.Fatal(library)
	}
	cli, library = versions(nil)
	if cli != "(devel)" || library != "(devel)" {
		t.Fatal(cli, library)
	}
}

func TestVersionFlag(t *testing.T) {
	for _, args := range [][]string{
		{"--version"},
		{"--tui", "--version"},
		{"--session=missing.yaml", "--version"},
	} {
		cmd := exec.Command(testBinary, args...)
		pipe, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.CombinedOutput()
		pipe.Close()
		if err != nil || !strings.Contains(string(out), "go-yaml CLI: ") ||
			!strings.Contains(string(out), "go-yaml library: ") {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
}
