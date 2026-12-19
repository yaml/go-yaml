// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"debug/buildinfo"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func cliRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cli := filepath.Join(root, "cmd", "go-yaml")
	if _, err := os.Lstat(filepath.Join(cli, ".git")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Fatal("CLI tests need the cmd/go-yaml submodule, which is not initialized. \n" +
				"Run `make cli-source` once in this checkout, then rerun the tests. \n" +
				"This setup persists for future runs.")
		}
		t.Fatalf("check cmd/go-yaml submodule: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cli, "go.mod")); err != nil {
		t.Fatalf("initialized cmd/go-yaml submodule is missing go.mod: %v", err)
	}
	return root
}

func TestStageNativeDoesNotEditParentModuleWithoutCLI(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "cmd", "go-yaml")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	goMod := filepath.Join(root, "go.mod")
	original := []byte("module example.org/root\n\ngo 1.18\n")
	if err := os.WriteFile(goMod, original, 0o600); err != nil {
		t.Fatal(err)
	}

	err := stageNative(root, filepath.Join(root, ".cache", "cli-config"), "go")
	if err == nil || !strings.Contains(err.Error(), "CLI source module is missing") {
		t.Fatalf("stageNative error = %v, want missing CLI module", err)
	}
	got, err := os.ReadFile(goMod)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("parent go.mod changed: got %q, want %q", got, original)
	}
}

func TestInspectConfig(t *testing.T) {
	for _, tc := range []struct {
		name, config                 string
		external, reference, invalid bool
		version                      string
	}{
		{
			name:   "error format",
			config: "plugin: {error-format: true}",
		},
		{
			name:   "error format implementation",
			config: "plugin: {error-format: error-format}",
		},
		{
			name:   "error format v3",
			config: "plugin: {error-format: {v3: {}}}",
		},
		{
			name:   "error format v3 shorthand",
			config: "plugin: {error-format: v3}",
		},
		{
			name:   "error format v4 shorthand",
			config: "plugin: {error-format: v4}",
		},
		{
			name: "error format v4",
			config: "plugin: {error-format: " +
				"{name: error-format, v4: {position: long}}}",
		},
		{
			name:    "invalid error format",
			config:  "plugin: {error-format: {v4: {position: bad}}}",
			invalid: true,
		},
		{
			name:    "versioned error format",
			config:  "plugin: {error-format: {version: 1.2.3}}",
			invalid: true,
		},
		{
			name:    "unknown error format implementation",
			config:  "plugin: {error-format: {name: missing}}",
			invalid: true,
		},
		{
			name:    "old error format API",
			config:  "plugin: {errfmt: true}",
			invalid: true,
		},
		{
			name:    "old error format implementation",
			config:  "plugin: {error-format: errfmt}",
			invalid: true,
		},
		{
			name:   "disabled old error format API",
			config: "plugin: {errfmt: false}",
		},
		{
			name:    "old limit API",
			config:  "plugin: {limit: true}",
			invalid: true,
		},
		{
			name:    "old limit implementation",
			config:  "plugin: {loader-limits: limit}",
			invalid: true,
		},
		{
			name:    "old explicit limit implementation",
			config:  "plugin: {loader-limits: {name: limit}}",
			invalid: true,
		},
		{
			name:    "limit API conflict",
			config:  "plugin: {limit: true, loader-limits: true}",
			invalid: true,
		},
		{
			name:   "YAML parser",
			config: "plugin: {yaml-parser: go-yaml}",
		},
		{
			name:    "old parser API",
			config:  "plugin: {parser: go-yaml}",
			invalid: true,
		},
		{
			name:   "disabled invalid host fields",
			config: "plugin: {absent: {name: 1, version: bad, disable: true}}",
		},
		{name: "defaults", config: "{}"},
		{name: "limit", config: "plugin: {loader-limits: {depth: 50, alias: null}}"},
		{name: "tab indent", config: "plugin: {tab-indent: true}"},
		{name: "merge key", config: "plugin: {merge-key: true}"},
		{name: "merge disabled", config: "plugin: {merge-key: disable}"},
		{name: "merge false", config: "plugin: {merge-key: false}"},
		{
			name:   "merge policy",
			config: "plugin: {merge-key: {multiple: combine, conflicts: last}}",
		},
		{
			name:   "invalid merge policy",
			config: "plugin: {merge-key: {multiple: last}}", invalid: true,
		},
		{
			name:   "tab details",
			config: "plugin: {tab-indent: {load: spaces, dump: spaces, auto: stream}}",
		},
		{name: "limit disabled", config: "plugin: {loader-limits: false}"},
		{
			name:   "disabled mapping",
			config: "plugin: {loader-limits: {depth: 3, disable: true}}",
		},
		{name: "unknown disabled", config: "plugin: {absent: false}"},
		{
			name:   "unknown disabled mapping",
			config: "plugin: {absent: {disable: true, name: 1}}",
		},
		{name: "null plugin", config: "plugin: null", invalid: true},
		{name: "null limit", config: "plugin: {loader-limits: null}", invalid: true},
		{
			name:    "invalid disable",
			config:  "plugin: {loader-limits: {disable: null}}",
			invalid: true,
		},
		{name: "unknown plugin", config: "plugin: {absent: {}}", invalid: true},
		{name: "unknown option", config: "indnet: 4", invalid: true},
		{name: "bad indent", config: "indent: 100", invalid: true},
		{
			name:    "bad limit",
			config:  "plugin: {loader-limits: {depth: nope}}",
			invalid: true,
		},
		{
			name:    "bad tab indent",
			config:  "plugin: {tab-indent: {mode: spaces}}",
			invalid: true,
		},
		{
			name:    "removed tab scope",
			config:  "plugin: {tab-indent: {scope: document}}",
			invalid: true,
		},
		{name: "bad plugins", config: "plugin: [loader-limits]", invalid: true},
		{name: "syntax", config: "[", invalid: true},
		{name: "documents", config: "--- {}\n--- {}", invalid: true},
		{
			name:      "reference",
			config:    "plugin: {yaml-parser: reference@v0.2.6}",
			reference: true,
			version:   "v0.2.6",
		},
		{
			name:      "reference mapping",
			config:    "plugin: {yaml-parser: {name: reference, version: 0.2.6}}",
			reference: true,
			version:   "v0.2.6",
		},
		{
			name:    "reference null version",
			config:  "plugin: {yaml-parser: {name: reference, version: null}}",
			invalid: true,
		},
		{
			name:    "reference latest version",
			config:  "plugin: {yaml-parser: reference@latest}",
			invalid: true,
		},
		{
			name:     "external parser",
			config:   "plugin: {yaml-parser: custom}",
			external: true,
		},
		{
			name:     "external limit",
			config:   "plugin: {loader-limits: custom}",
			external: true,
		},
		{
			name:     "external API",
			config:   "plugin: {custom: {setting: true}}",
			external: true,
		},
		{
			name:      "external with reference",
			config:    "plugin: {yaml-parser: reference@v0.2.6, custom: true}",
			external:  true,
			reference: true,
			version:   "v0.2.6",
		},
		{
			name:     "external invalid core option",
			config:   "indent: 100",
			external: true,
			invalid:  true,
		},
		{
			name:     "external invalid plugin value",
			config:   "plugin: {custom: null}",
			external: true,
			invalid:  true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := inspectConfig([]byte(tc.config), tc.external)
			if tc.invalid {
				if err == nil {
					t.Fatal("invalid configuration accepted")
				}
				return
			}
			if err != nil || got.referenceParser != tc.reference ||
				got.referenceVersion != tc.version {
				t.Fatalf("got %+v, %v", got, err)
			}
			if string(got.embedded) != tc.config {
				t.Fatal("embedded configuration changed")
			}
		})
	}
}

func TestConfiguredTabIndentCLI(t *testing.T) {
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "go-yaml")
	if err := buildCLIWithPlugins(
		root, "", "tab-indent", binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-y")
	cmd.Stdin = strings.NewReader("root:\n\tvalue: true\n")
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "root:\n\tvalue: true\n" {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestConfiguredAliasDataCLI(t *testing.T) {
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	config := filepath.Join(directory, "options.yaml")
	binary := filepath.Join(directory, "go-yaml")
	// Building and --help must not read the configured missing source file.
	text := "plugin: {alias-data: {file: /not/a/real/file}}\n"
	if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-j")
	cmd.Stdin = strings.NewReader("value: 1\n")
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "alias-data: file") {
		t.Fatalf("source not read at load time: %q, %v", output, err)
	}
	for _, selector := range []string{"alias-data", "alias-data=disable"} {
		if err := buildCLIWithPlugins(root, "", selector,
			binary, goTool, ""); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "-j")
		cmd.Stdin = strings.NewReader("--- &a 1\n--- *a\n")
		output, err := cmd.CombinedOutput()
		if selector == "alias-data" {
			if err != nil || string(output) != "1\n1\n" {
				t.Fatalf("stream selection: %q, %v", output, err)
			}
		} else if err == nil || !strings.Contains(string(output), "aliases are disabled") {
			t.Fatalf("disabled selection: %q, %v", output, err)
		}
	}
	text = "plugin: {alias-data: {path: true, data: " +
		"{settings: {port: 8080, '42': {bar: 42}}}}}\n"
	if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(binary, "-j")
	cmd.Stdin = strings.NewReader("--- &saved {foo: 42}\n---\n" +
		"copy: *saved.foo\nport: *settings.port\nnumeric: *settings.'42'.bar\n")
	output, err = cmd.CombinedOutput()
	want := "{\"foo\":42}\n{\"copy\":42,\"numeric\":42,\"port\":8080}\n"
	if err != nil || string(output) != want {
		t.Fatalf("embedded path configuration: %q, %v", output, err)
	}
}

func TestInspectAliasDataConfig(t *testing.T) {
	for _, setting := range []string{
		"true", "false", "disable", "{}", "{disable: true}",
		"{stream: false}", "{data: {external: 42}}",
		"{disable: true, file: /not/a/real/file}",
		"{path: true}", "{path: true, stream: false}",
		"{path: false}", "{disable: true, path: invalid}",
	} {
		config := "plugin: {alias-data: " + setting + "}"
		if _, err := inspectConfig([]byte(config), false); err != nil {
			t.Fatalf("%s: %v", setting, err)
		}
	}
	for _, setting := range []string{
		"{stream: wrong}", "{disable: wrong}", "{path: wrong}", "{path: null}",
	} {
		config := "plugin: {alias-data: " + setting + "}"
		if _, err := inspectConfig([]byte(config), false); err == nil {
			t.Fatalf("invalid build config accepted: %s", setting)
		}
	}
}

func TestConfiguredErrorFormatCLI(t *testing.T) {
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	config := filepath.Join(directory, "options.yaml")
	binary := filepath.Join(directory, "go-yaml")
	data := "plugin:\n  error-format:\n    v4:\n" +
		"      position: long\n"
	if err := os.WriteFile(config, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run := func(want string, flags ...string) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"-j"}, flags...)...)
		cmd.Stdin = strings.NewReader("value: -\n")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), want) {
			t.Fatalf("%v: got %q, %v; want %q", flags, out, err, want)
		}
	}
	run("go-yaml load error in scanner at line 1, column 8:")
	for _, selector := range []string{
		"error-format", "error-format=error-format",
	} {
		run("go-yaml load error in scanner at L1.C8:", "--plugin="+selector)
		if err := buildCLIWithPlugins(
			root, "", selector, binary, goTool, ""); err != nil {
			t.Fatal(err)
		}
		run("go-yaml load error in scanner at L1.C8:")
	}
	data = "plugin: {error-format: {v3: {}}}\n"
	if err := os.WriteFile(config, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	run("yaml: line 1: block sequence entries are not allowed in this context",
		"-C", config)
	data = "plugin: {error-format: v3}\n"
	if err := os.WriteFile(config, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	want := "yaml: line 1: block sequence entries are not allowed in this context"
	run(want, "-C", config)
	run(want, "--plugin=error-format=v3")
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run(want)
	if err := buildCLIWithPlugins(
		root, "", "error-format=v3", binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run(want)
	run(`plugin "errfmt" has no default implementation`, "--plugin=errfmt")
	run(`unknown implementation "errfmt"`, "--plugin=error-format=errfmt")
}

func TestConfiguredCLI(t *testing.T) {
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	config := filepath.Join(directory, "options with spaces.yaml")
	binary := filepath.Join(directory, "go-yaml")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(want string, flags ...string) {
		t.Helper()
		cmd := exec.Command(binary, flags...)
		cmd.Stdin = strings.NewReader("a: {b: 1}\n")
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != want {
			t.Fatalf("%v: got %q, %v; want %q", flags, out, err, want)
		}
	}
	write("indent: 4\n")
	t.Setenv("SHARE_BASE_URL", "https://example.org/configured/")
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	var ldflags string
	for _, setting := range info.Settings {
		if setting.Key == "-ldflags" {
			ldflags = setting.Value
			break
		}
	}
	const linkFlag = "-X go.yaml.in/yaml/v4/config-cli/internal/tui.ShareBaseURL=https://example.org/configured/"
	if !strings.Contains(ldflags, linkFlag) {
		t.Fatalf("configured build linker flags = %q, want %q", ldflags, linkFlag)
	}
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	run("a:\n    b: 1\n", "-y")
	run("a:\n  b: 1\n", "-y", "-o", "indent=2")
	write("indent: 6\n")
	run("a:\n      b: 1\n", "-y", "-C", config)

	// Rebuilding with the same file name must embed its new contents.
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run("a:\n      b: 1\n", "-y")
	before, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("invalid share URL", func(t *testing.T) {
		t.Setenv("SHARE_BASE_URL", "invalid")
		err := buildCLI(root, config, binary, goTool, "")
		if err == nil || !strings.Contains(err.Error(), "Invalid SHARE_BASE_URL") {
			t.Fatalf("configured build error = %v, want invalid share URL diagnostic", err)
		}
		after, err := os.ReadFile(binary)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("failed build replaced the binary")
		}
	})
	write("indent: 100\n")
	if err := buildCLI(root, config, binary, goTool, ""); err == nil {
		t.Fatal("invalid config built")
	}
	after, err := os.ReadFile(binary)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed build replaced the binary")
	}
	if err := buildCLI(root, config+".missing", binary, goTool, ""); err == nil {
		t.Fatal("missing config built")
	}
	modules, err := exec.Command(goTool, "version", "-m", binary).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(modules, []byte("glojure")) {
		t.Fatal("ordinary configured build linked Glojure")
	}
	write("plugin: {absent: {disable: true, version: 1.2.3}}\n")
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-j")
	cmd.Stdin = strings.NewReader("a: true // comment\n")
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "{\"a\":\"true // comment\"}\n" {
		t.Fatalf("disabled plugin: got %q, %v", out, err)
	}
	modules, err = exec.Command(goTool, "version", "-m", binary).CombinedOutput()
	if err != nil || bytes.Contains(modules, []byte("glojure")) {
		t.Fatalf("disabled plugin linked Glojure: %v", err)
	}
}

func TestConfiguredReferenceCLI(t *testing.T) {
	if os.Getenv("GO_YAML_TEST_REFERENCE_PARSER") == "" {
		t.Skip("run make test-reference-parser for the optional plugin")
	}
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	config := filepath.Join(directory, "options.yaml")
	binary := filepath.Join(directory, "go-yaml")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(flags ...string) {
		t.Helper()
		cmd := exec.Command(binary, flags...)
		cmd.Stdin = strings.NewReader("a: 1\n")
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != "{\"a\":1}\n" {
			t.Fatalf("%v: got %q, %v", flags, out, err)
		}
	}
	write("plugin: {yaml-parser: reference@v0.2.6}\n")
	if err := buildCLI(root, config, binary, goTool,
		os.Getenv("GO_YAML_BUILD_PERL")); err != nil {
		t.Fatal(err)
	}
	run("-j")
	run("-j", "--plugin=yaml-parser=reference@0.2.6")
	run("-j", "--plugin=yaml-parser=go-yaml")
	cmd := exec.Command(binary, "-j",
		"--plugin=yaml-parser=reference,alias-data")
	cmd.Stdin = strings.NewReader("--- &saved {x: 1}\n---\ncopy: *saved\n")
	output, err := cmd.CombinedOutput()
	if err != nil || string(output) != "{\"x\":1}\n{\"copy\":{\"x\":1}}\n" {
		t.Fatalf("reference parser stream aliases: %q, %v", output, err)
	}
	cmd = exec.Command(binary, "-j",
		"--plugin=yaml-parser=reference,alias-data=disable")
	cmd.Stdin = strings.NewReader("[&a 1, *a]\n")
	output, err = cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "aliases are disabled") {
		t.Fatalf("reference parser alias rejection: %q, %v", output, err)
	}
	write("plugin: {yaml-parser: reference, alias-data: {path: true, " +
		"data: {numeric: {'42': {bar: 43}}}}}\n")
	cmd = exec.Command(binary, "-j", "-C", config)
	cmd.Stdin = strings.NewReader("--- &saved {foo: {bar: 42}}\n---\n" +
		"copy: *saved.foo.bar\nnumeric: *numeric.'42'.bar\n")
	output, err = cmd.CombinedOutput()
	want := "{\"foo\":{\"bar\":42}}\n{\"copy\":42,\"numeric\":43}\n"
	if err != nil || string(output) != want {
		t.Fatalf("reference parser dotted path: %q, %v", output, err)
	}
	modules, err := exec.Command(goTool, "version", "-m", binary).CombinedOutput()
	if err != nil || !bytes.Contains(modules, []byte(
		"github.com/yamlstar/yamlstar-plugin-parser-reference\tv0.2.6")) {
		t.Fatalf("linked plugin version: %v\n%s", err, modules)
	}
	write("plugin: {yaml-parser: reference@v0.2.4}\n")
	if err := buildCLI(root, config, binary, goTool,
		os.Getenv("GO_YAML_BUILD_PERL")); err == nil {
		t.Fatal("unavailable parser version built")
	}
}

func TestConfiguredMergeKeyCLI(t *testing.T) {
	root := cliRoot(t)
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	binary := filepath.Join(directory, "go-yaml")
	if err := buildCLIWithPlugins(root, "", "merge-key=disable",
		binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run := func(input, want string, flags ...string) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"-j"}, flags...)...)
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != want {
			t.Fatalf("got %q, %v; want %q", out, err, want)
		}
	}
	run("<<: {x: 1}", `{"\u003c\u003c":{"x":1}}`)
	run("<<: {x: 1}", `{"x":1}`, "--plugin=merge-key")
	config := filepath.Join(directory, "merge.yaml")
	if err := os.WriteFile(config, []byte(
		"plugin: {merge-key: {multiple: combine, conflicts: last}}\n"),
		0o600); err != nil {
		t.Fatal(err)
	}
	if err := buildCLI(root, config, binary, goTool, ""); err != nil {
		t.Fatal(err)
	}
	run("<<: {x: 1, a: 1}\n<<: {x: 2, b: 2}", `{"a":1,"b":2,"x":2}`)
}
