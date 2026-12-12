# go-yaml

The `go-yaml` binary is a YAML node inspection tool that provides various
modes for analyzing and transforming YAML data.

Below is a summary of its capabilities:

## License

See [LICENSE](../../LICENSE) and [NOTICE](../../NOTICE) for licensing details,
including the MIT license retained by the listed libyaml-derived files.

## Module layout and local builds

The CLI has its own Go module in this directory, within the library repository.
The CLI requires Go 1.26 or newer and imports [CLImit](https://climit.cc) for its terminal and
browser interfaces.
Both interfaces embed [the UI definition](internal/tui/definition.yaml).
It sets the initial panes, available formats, layout, controls and shortcuts.
To add a selector for a CLI formatting option, add a field to `panels.output`.
For example, the Line break field lists its choices, assigns it to the Options
copy group, and passes `-o` and `line-break={value}` to the processor.
The field name is also its key in saved sessions and settings files.
The first choice inherits the processor default.

Go-yaml supplies the YAML processor, type validation, plugin discovery, and
compatibility with older sessions and share links.
The CLImit module owns the terminal and clipboard dependencies.
The library's root module remains dependency-free and supports Go 1.18.
Makes installs the CLI build toolchain automatically.
Make generates an ignored `.cache/cli-work/go.work` for the YAML library and the CLI.
CLImit is downloaded at the version pinned in the CLI module.
Local CLI builds and tests
always use the library source from the same checkout.

Run these commands from the repository root:

```sh
make cli
make test-cmd
make test-cli-build
make tidy
```

Run `make cli-workspace` before using direct Go commands.
Within `make shell`, use
`GOWORK="$PWD/.cache/cli-work/go.work" go test ./cmd/go-yaml/...`.
For installation from a checkout, use the same GOWORK setting with
`go install ./cmd/go-yaml`.
Ordinary Go commands and `make shell` do not activate this workspace.
A root `go test ./...` does not include nested modules.
Use `GOWORK=off` when checking the library independently of the CLI.
`make tidy` maintains the library and CLI module files.
The CLI pins CLImit by version. The remaining local replacement selects the
parent YAML library until a release includes the CLI module split.
Configured builds copy the CLI module's dependency pins and replace the library
with the same checkout.

### Coordinated releases

Both modules stay in this repository and should be released from the same commit.
Before tagging, set the CLI's library requirement to the intended library
release version and run the combined checks above.
Publish the library version first, then the CLI module version.
Go requires nested-module tags with the `cmd/go-yaml/` prefix, for example
`cmd/go-yaml/v0.1.0`; the CLI module path has no trailing major-version suffix,
so it uses v0/v1 module versions independently of the library's v4 numbering.
The library requirement ties each CLI release to its matching library release.

The package installation path remains `go.yaml.in/yaml/v4/cmd/go-yaml`.
Before publishing a CLI tag, configure module discovery for that nested path
on `go.yaml.in` and verify that Go can resolve it from outside a checkout.
The first nested CLI release must depend on a library version containing this
module split: older library archives still include the CLI package and produce
an ambiguous-import error outside the workspace.
Until that coordinated release, build this development version with `make cli`.
The temporary library pin refers to the published base commit; it is replaced
by the workspace during development and must be advanced before release.

## Version information

Run `go-yaml --version` to show the CLI and library versions separately.
Installed releases use Go module build information.
Make builds derive both versions from their respective Git tags, including
commit distance and tracked changes, for example `v4.0.0+12-6dd3bf8-dirty`.
Until a CLI tag exists, local builds use a display-only `v0.0.0` baseline
with the commit count relative to the local `origin/main` reference.
Direct development builds without version metadata report `(devel)`.

## Multiple output formats

Specify multiple output flags to process the same input in command-line order.
Each output is separated from the next by a blank line.
Repeated formats are supported.

```bash
./go-yaml -Y -J -E <<<'foo: bar'
```

This prints YAML preserved, JSON pretty, and detailed events, in that order.
With `--tui`, these flags select separate output panes instead.

## Features

### YAML Parsing and Encoding

- `-y` / `--yaml`: Outputs YAML through ordinary value encoding.
- `-Y` / `--YAML`: Outputs YAML using nodes, retaining supported styles and
  comments without promising exact formatting preservation.

### JSON Conversion

- `-j` / `--json`: Outputs JSON in a compact format.
- `-J` / `--JSON`: Outputs JSON in a pretty-printed format.

### Token Inspection

- `-t` / `--token`: Outputs tokens from the YAML input.
- `-T` / `--TOKEN`: Outputs tokens with line information.

### Event Inspection

- `-e` / `--event`: Outputs events from the YAML input.
- `-E` / `--EVENT`: Outputs events with line information.

### Node Representation

- `-n` / `--node`: Outputs a compact representation of the YAML node structure.
- `-N` / `--NODE`: Outputs nodes with tags and styles.

Collection styles are `Block` or `Flow`.
`Plain` is a scalar style, alongside `Double`, `Single`, `Literal`, and `Folded`.
Detailed node input rejects `Plain` for mappings and sequences.

### Chaining

Token, event, and node output is also accepted as input. The supported forward
pipeline is:

```text
YAML text -> tokens -> events -> nodes -> YAML text
```

Input stages are detected from their sequence/map schema. Use
`-f` / `--from` with `token`, `event`, `node`, or `yaml` (or `t`, `e`, `n`,
or `y`) when input is ambiguous. Backward conversions fail explicitly because
later stages do not retain enough information to reconstruct earlier ones.

```bash
# Exercise the complete pipeline.
go-yaml -t file.yaml | go-yaml -e | go-yaml -N | go-yaml -Y

# Edit an event stream with yq before continuing.
go-yaml -e file.yaml |
  yq '(.[] | select(.event == "SCALAR" and .value == "old")).value = "new"' |
  go-yaml -Y

# Edit detailed nodes and then emit YAML.
go-yaml -N file.yaml |
  yq '(.. | select(.node? == "Scalar" and .value == "old")).value = "new"' |
  go-yaml -Y

# Treat contract-shaped data as ordinary YAML.
go-yaml -f yaml -n contract-shaped-data.yaml
```

The lowercase and uppercase forms select the same stage. Uppercase output adds
metadata such as source positions, tags, and styles; both forms are valid
inputs. Token and event streams include `STREAM-START` and `STREAM-END` so a
pipeline can validate that it received a complete stream.

### Formatting Options

- `-l` / `--long`: Enables long (block) formatted output.

### Processing Modes

The default processing path uses `Load` and `Dump`.
These long flags select the classic APIs for comparison:

- `--unmarshal`: Uses `Unmarshal` for YAML input.
- `--decode`: Uses `Decoder.Decode` for YAML input.
- `--marshal`: Uses `Marshal` for YAML output.
- `--encode`: Uses `Encoder.Encode` for YAML output.

### Help and Build Information

- `-h` / `--help`: Displays help information.
- `-o help`: Lists available option names and presets.

Use Go's build information to identify the installed module revision:

```bash
go version -m "$(command -v go-yaml)"
```

## Usage

Select an output mode and pass a file, or read from standard input.
Put flags before the file name:

```bash
go-yaml -J config.yaml
go-yaml -n < config.yaml
```

It validates flag combinations and provides error messages for incompatible
options.

## Plugin builds

The ordinary command contains the built-in `go-yaml` parser, loader-limits,
tab-indent, alias-data, merge-key, and error-format plugins.
Alias-Data preserves ordinary document-scoped aliases by default.
An explicit `--plugin=alias-data` enables stream anchors.
Use `plugin: {alias-data: {stream: false}}` for document scope or
`plugin: {alias-data: disable}` to reject alias references.
Set `plugin: {alias-data: {path: true}}` in an options file for dotted paths
such as `*settings.server.port` and `*items.3.name`.
This also enables stream anchors unless `stream: false` is explicit.
Run `go-yaml --plugin` to list the plugin implementations linked into the
executable, including configured build plugins and their available versions.
`--plugin help`, `--plugin ?`, and `--plugin=` also list plugins.
Default implementation labels describe selection defaults, not activation.

Optional plugin implementations must be selected while building the command.

`PLUGIN` contains only the plugin selector DSL:

```bash
make cli PLUGIN=yaml-parser=reference@v0.2.6,loader-limits
./go-yaml --plugin=yaml-parser=reference@0.2.6,loader-limits \
  -j data.yaml
```

The selector forms are `API`, `API@VERSION`, `API=IMPLEMENTATION`, and
`API=IMPLEMENTATION@VERSION`.
Comma-separated selectors can be passed in one flag.
A bare API selects its default implementation.
The `yaml-parser` default is `go-yaml`, and the `tab-indent` default is
`tab-indent`.
The `error-format` default implementation is also named `error-format`:

```bash
make cli PLUGIN=error-format
./go-yaml --plugin=error-format -j data.yaml
```

`PLUGIN` names a plugin selector.
`--plugin` also accepts a YAML mapping, including an `import` entry.
For optional implementations, the build resolves the newest v-prefixed plugin
release when a selector omits the version.
Core implementations such as `error-format` are unversioned within the
registry and ship with go-yaml.
Runtime selectors can choose only implementations already linked into the
binary.

## Build with embedded options

`CONFIG` names a YAML file.
The build links its selected optional implementations and embeds the complete
configuration as the command's defaults.

```yaml
indent: 4
plugin:
  yaml-parser: reference@v0.2.6
  loader-limits:
    depth: 50
    alias: 100
  error-format:
    v4:
      position: long
  tab-indent:
    mode: auto
```

```bash
make cli CONFIG=options.yaml
./go-yaml -j data.yaml
```

The binary does not need the options file at runtime.
Rebuild it to pick up file changes.
Missing files, invalid options, and unknown enabled implementations fail before
the existing binary is replaced.

`-C FILE` and `--config=FILE` load a YAML configuration at runtime.
A runtime configuration replaces embedded defaults.
`-o` flags then override individual non-plugin options.
An empty configuration mapping selects ordinary defaults while leaving compiled
implementations available to `--plugin`.

A plugin value may be a mapping, short string, or boolean.
`true` uses the API default.
For optional plugins, `false` or a mapping with `disable: true` leaves the plugin
unselected.
For Merge-Key, disabling turns off merging; for Alias-Data, it rejects alias
references.
Disabling loader-limits leaves the core safety limits active.
Null plugin values are invalid.
Versions may be entered with or without `v`, but documentation and Git tags use
the prefix.

External YAML-parser plugins work in JSON, YAML, node, and event modes.
Token and legacy modes reject them because those paths do not consume
YAML-parser plugin events.
Tab indentation works in YAML, JSON, node, event, and token modes.
Legacy loading and dumping modes reject it because they do not use the
plugin-aware pipeline.

For local development, related checkouts must be under `repos/`.
Set `REFERENCE-PARSER-LOCAL=1` to use the local reference-parser checkout.
Build staging, workspaces, and downloaded build metadata live under `.cache/`.
Go stores downloaded released modules in its module cache.

Use `make cli` without `CONFIG`, `PLUGIN`, or `PLUGIN-PACKAGE` to restore the
ordinary command.

## External plugin packages

`PLUGIN-PACKAGE` accepts a comma-separated list of released Go packages, each
with an explicit tagged version.
Each package must export `Register() error` and register its implementations
using `yaml.RegisterPlugin`.

```bash
make cli \
  PLUGIN-PACKAGE=example.org/custom-parser/goyaml@v1.2.3 \
  PLUGIN=yaml-parser=custom
```

For example, build the published JSON-comments adapter, then select it at
runtime:

```bash
make cli \
  PLUGIN-PACKAGE=github.com/yamlstar/yamlstar-plugin-parser-json-comments/goyaml@v0.1.1
./go-yaml --plugin=yaml-parser=json-comments -J - <<<'a: b // c'
```

A native build reports an unknown implementation for `json-comments`.
Runtime selection cannot add packages to that executable.

Package versions may include release suffixes such as `v1.2.3-rc.1`.
Local paths, unversioned packages, and `@latest` are not supported.
A packages-only build keeps native defaults and permits later selection with
`--plugin` or `--config`.
Packages register in list order; configuration is validated after registration.
Compilation, registration, or configuration failures preserve an existing binary.

See [the plugin documentation](../../docs/plugin.md#external-plugin-packages)
for multiple-package builds and the external registration contract.

Run the [plugin demos](demo/README.md) to try the implementations from a fresh
clone, with optional interactive command editing.

## Typed destinations

Use `--type TYPE` with `-y`, `-j`, or `-J` to load directly into a Go type:

```bash
printf '%s\n' '[before, null, after]' | go-yaml --type '[]string' -j
go-yaml --type 'map[string][]bool' -y input.yaml
printf 'full-name: Ada\n' |
  go-yaml --type='struct { Name string `yaml:"full-name"` }' -y
```

Supported types are string, bool, all signed and unsigned integer types
(including uintptr, byte, and rune), float32, float64, and any.
Compose these with slices, pointers, maps, fixed-size arrays, and anonymous
structs.
Array lengths must be nonnegative integer literals.
Map keys must be comparable.
Structs support named, exported fields and Go field tags, including YAML
options such as `omitempty`, `flow`, and `inline`.
Embedded fields, custom named types, and custom methods are not supported.

The destination is allocated anew for each document and passed directly to
Loader.Load, Decoder.Decode (`--decode`), or Unmarshal (`--unmarshal`).
Loading options apply to Loader.Load; classic APIs do not accept options.
No Go compiler is needed.
Omitting `--type` retains the existing behavior.

Typed loading requires YAML text input and cannot be combined with token,
event, node, or preserved YAML (`-Y`) output.
Use `--from=yaml` when input resembles a CLI inspection representation.
See [reporting typed issues](../../docs/reporting.md) for fixture examples.

## Interactive workbench

Run `go-yaml` without arguments, or use `--tui`, for the interactive workbench.
Compare up to six independently configured output panes with the same input.
Help and Options open as centered overlays above the workspace.
Close them with Escape, the Close button, or a click outside the overlay.
Turn off **Modal layover** in main Options to use side panes instead.
The session saves this as `layover-options`.
Phone layouts keep Help and Options full-screen.
Open a saved session in the browser with `go-yaml --web my-session.yaml`.

Use Ctrl-P followed by 0 for Input or 1-6 for the matching output pane.
Ctrl-G gives the focused output to Input, and Ctrl-T inserts a literal tab.
Ctrl-V opens the focused pane in an editor.
Text panes use `$VISUAL`, then `$EDITOR`, then `vim`; Options uses Vim.
Ctrl-V anywhere in Options edits the session YAML, including each output's
`plugins:` configuration.
The Option settings and Plugin settings menus read, write, and copy settings;
both can share a file with plugins under a top-level `plugins:` mapping.

See the [full TUI guide](internal/tui/README.md) for controls, layouts,
session files, personal defaults, and sharing bug reproductions.

### Plugin mappings on the command line

In addition to selectors, `--plugin` accepts a YAML mapping:

```bash
./go-yaml -y --plugin='{tab-indent: {mode: auto, dump: tabs}}' input.yaml
```

Repeated arguments apply in order.
A later entry replaces the complete configuration for the same plugin API.
Mappings must contain exactly one YAML document with unique keys.
The TUI exposes these settings independently for each output, including
external plugin-file references; see the [TUI guide](internal/tui/README.md#plugins).

Import plugin settings with `--plugin='{import: plugin-config-file.yaml}'`.
The file may contain a plugin mapping directly, or a full CLI configuration
with a top-level `plugins:` mapping; other sections are ignored.
Relative imports resolve from the working directory for CLI arguments and from
the containing file's directory for nested imports.
Entries alongside `import` override imported entries for the same API.

## Browser workbench

From a source checkout, run `make cli-serve` and open `http://localhost:8000`.
The browser version runs the shared TUI and YAML processing locally through
WebAssembly, with a Vim-style editor and session YAML import/export.
Run `make cli-publish` to publish the static build through the `gh-pages` branch.
See [the browser guide](web/README.md) for configuration, publishing, and tests.

## Sharing sessions

Use `[Share]` beside `[Help]` to generate and copy a session URL.
In the terminal, `[Web]` opens the current session in your default browser
using `xdg-open` on Linux or `open` on macOS.
You can click it or use Tab and Enter/Space.
If opening fails, use Share to copy the URL instead.
Click the terminal title `go-yaml` to open the build repository on GitHub.
Builds from a GitHub fork use the fork's origin URL.
Paste a share URL by itself into INPUT to load it without a network request.
The imported session follows the current autosave destination.

`go-yaml --share FILE` prints a URL from session YAML or ordinary input.
`go-yaml --web [FILE]` opens it in the browser; without FILE it uses fresh
defaults and example input. Both accept `-` for stdin.
See the [browser sharing guide](web/README.md#share-sessions) for encoding, limits, and fork defaults.
