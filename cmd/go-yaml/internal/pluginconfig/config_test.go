// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package pluginconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMappingsAndSelectors(t *testing.T) {
	for _, spec := range []string{"{tab-indent: {mode: tabs}}", "tab-indent:\n  mode: tabs\n"} {
		got, err := Parse(spec)
		if err != nil || !reflect.DeepEqual(got["tab-indent"], map[string]any{"mode": "tabs"}) {
			t.Fatal(got, err)
		}
	}
	for _, spec := range []string{"{tab-indent: true, tab-indent: false}", "{tab-indent: null}", "{}\n---\n{}"} {
		if _, err := Parse(spec); err == nil {
			t.Fatal("accepted", spec)
		}
	}
	args, m, err := Extract([]string{"-C", "--plugin", "--plugin=tab-indent", "--plugin", "{tab-indent: false, merge-key: true}", "-y"})
	if err != nil || !reflect.DeepEqual(args, []string{"-C", "--plugin", "-y"}) || m["tab-indent"] != false || m["merge-key"] != true {
		t.Fatal(args, m, err)
	}
}

func TestEmptyPluginFiles(t *testing.T) {
	for _, data := range []string{"", "# examples only\n# import: example.yaml\n", "{}"} {
		m, err := Mapping([]byte(data))
		if err != nil || len(m) != 0 {
			t.Fatalf("%q: %v %v", data, m, err)
		}
	}
}

func TestImports(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	write("base.yaml", "merge-key: true\ntab-indent: false\n")
	write("sub/cli.yaml", "options: {indent: 4}\nplugins:\n  import: ../base.yaml\n  tab-indent: true\n")
	source := map[string]any{"import": "sub/cli.yaml", "merge-key": false}
	got, err := Resolve(source, dir)
	want := map[string]any{"merge-key": false, "tab-indent": true}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	if source["import"] != "sub/cli.yaml" || len(source) != 2 {
		t.Fatal("source changed")
	}
	for _, data := range []string{"plugins: false", "plugins: null", "plugins: []", "import: bad.yaml", "plugins: {import: bad.yaml}", "plugins: {merge-key: null}", "plugins: {}\n---\n{}"} {
		write("bad.yaml", data)
		if _, err := Resolve(map[string]any{"import": "bad.yaml"}, dir); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
	if _, err := Resolve(map[string]any{"import": "missing.yaml"}, dir); err == nil {
		t.Fatal("missing import accepted")
	}
}
