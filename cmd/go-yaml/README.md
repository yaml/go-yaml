# go-yaml

The `go-yaml` binary is a YAML node inspection tool that provides various
modes for analyzing and transforming YAML data.

Below is a summary of its capabilities:

## License

See [LICENSE](../../LICENSE) and [NOTICE](../../NOTICE) for licensing details,
including the MIT license retained by the listed libyaml-derived files.

## Module layout and local builds

The CLI has its own Go module in this directory, within the library repository.
TUI and clipboard dependencies belong only to this module.
The library's root module remains dependency-free.
Make generates an ignored `.cache/cli-work/go.work` using both modules.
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
`make tidy` maintains both modules, using a temporary local library replacement
for the CLI without recording that replacement in its published `go.mod`.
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
The first nested CLI release must depend on a library version containing this
module split: older library archives still include the CLI package and produce
an ambiguous-import error outside the workspace.
Until that coordinated release, build this development version with `make cli`.
The temporary library pin refers to the published base commit; it is replaced
by the workspace during development and must be advanced before release.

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

`PLUGIN` and `--plugin` never name files and never contain YAML.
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
```

Supported types are string, bool, all signed and unsigned integer types
(including uintptr, byte, and rune), float32, float64, and any.
Compose these with slices, pointers, maps, and fixed-size arrays.
Array lengths must be nonnegative integer literals.
Map keys must be comparable.
Structs, custom named types, and custom methods are not supported.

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

Run `go-yaml` without arguments, or add `--tui`, to open the terminal UI.
Piped input initializes the input panel.
A controlling terminal is required.
An optional input filename initializes the pane; subsequent runs use its edits.
Input bytes are preserved, including tabs and CRLF line endings.
Tabs and carriage returns appear as visible markers in the editor.
Config scrolls to keep keyboard selections visible; the mouse wheel navigates
its controls.

Use Tab/Shift-Tab to navigate panels and the top Config and Help buttons.
Click buttons or activate them with Enter or Space.
Config starts hidden; Ctrl-G or the Config button toggles it.
Escape closes an open dropdown or dialog first, then configuration.
Ctrl-H or Help toggles a third pane in the same position as Config.
Terminals that send Ctrl-H for Backspace will open Help with Backspace too.
Config and Help replace each other; Escape closes either pane.
The selector beside the OUTPUT title changes output mode without opening Config.
The Config panel’s Reset button restores Columns layout, YAML output, live run,
and default options, clearing advanced arguments while preserving input text.
Activate Reset with a mouse click or select it and press Enter/Space.
Version defaults starts at none.
Selecting v2, v3, or v4 sets Indent, Line width, compact-seq-indent, unicode,
and unique-keys to that preset’s library values.
Selecting none removes the preset while retaining the current option values.
Line width offers Unlimited and 40, 60, 80, 100, 120, or 160 columns.
Use `line-width:` in session YAML for any custom integer.
The Indent dropdown selects default or 2–9 spaces and reruns processing.
Default follows the selected version defaults without an explicit override.
The session YAML stores this as `indent:`; blank uses the default.
Boolean controls show `[+]` for true, `[-]` for false, and `[ ]` for default.
Ctrl-E in input opens `$VISUAL`/`$EDITOR` (falling back to vi).
Ctrl-R runs immediately, and Ctrl-S copies and shows the CLI command.
Ctrl-N cycles layouts.
Ctrl-L clears and focuses Input.
Ctrl-Q saves and exits; Escape closes dialogs.
Ctrl-C prompts for a second Ctrl-C to save and exit.
Any other key or mouse action cancels the quit prompt.
Ctrl-V remains available for paste; use End for end-of-line navigation.
Function keys are not bound.
Edits trigger live runs after 300 milliseconds.
Click `[Clear]` beside INPUT to empty and save the input.
Clearing immediately refreshes output when live run is enabled.

The configuration panel updates the saved YAML session.
Additional CLI arguments can be stored in its `args` sequence.
Use `-C` in that sequence to select an existing YAML options file.
Input and session settings are saved in the launch directory's ignored
`.go-yaml/` directory and restored on startup.

The command appears in a bordered box confirming clipboard success.
If clipboard access fails, the box reports that failure and still shows the command.

Configuration is saved as YAML without a version field, with named `layout` and `output`
selections and comments listing every available choice.
The `options` mapping always includes every boolean control.
Blank values inherit defaults; `true` and `false` set explicit overrides.
Ctrl-E in configuration opens `.go-yaml/session.yaml` in Vim.
Option changes always rerun the command, including changes made in Vim.
Live mode controls automatic reruns for input edits.
Layout changes only redraw the interface.
Invalid edits remain on disk for repair and prevent configuration autosave.
Escape closes configuration.
