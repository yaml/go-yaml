# go-yaml interactive workbench

The TUI helps explore YAML behavior, compare output formats and options, and
share reproducible examples with bug reports and pull requests.
It uses the same processing engine as the [go-yaml CLI](../../README.md).

## Starting a session

Build and run from a checkout:

```bash
make cli
./go-yaml
```

No arguments opens the TUI.
Use `--tui` to supply CLI options or an input filename:

```bash
./go-yaml --tui -J example.yaml
printf 'a: b\n' | ./go-yaml --tui
./go-yaml --session=my-session.yaml
```

Bare `--session` restores the built-in example input while retaining saved
formats and options; `--session FILE` opens a named session.
An explicit empty value (`--session=`) also restores the example input.
This input reset takes precedence over piped input or an input operand.

A controlling terminal is required.
An input filename or piped input overrides the session's input.
Output format flags select one to six panes in command-line order, including
repeated formats: `./go-yaml --tui -Y -e -j`.
Other processing flags apply to all outputs selected this way.
Without format flags, processing flags initialize output pane 1.
`--session` selects a session file, rather than a YAML input document.
The file must exist, and subsequent saves update that same file.
Relative paths are resolved from the working directory.

## Navigation and controls

Click controls or use Tab and Shift-Tab to move between panes and buttons.
Use Enter or Space to activate a button, and arrow keys to navigate dropdowns
and configuration options.
The mouse wheel scrolls the pane under the pointer: Input, Output, Options,
or Help.
Page Up and Page Down scroll the focused pane.
A scrollbar appears on the right only when content exceeds the pane height.
Options arrow keys select controls and bring the selection back into view.
Disable Mouse support to use native terminal text selection.
Focus Input or the navbar Options button, then use Ctrl-O, arrow keys, and
Enter to re-enable it without the mouse.
The `mouse` session setting defaults to true and is restored after editor use.
Hold Shift while dragging to select terminal text in terminals that support it.

| Shortcut | Action |
| --- | --- |
| Ctrl-C twice | Save and quit after confirmation |
| Ctrl-G | Replace Input with the focused output and focus Input |
| Ctrl-H | Toggle Help |
| Ctrl-L | Clear Input and focus it |
| Ctrl-N | Next layout configuration |
| Ctrl-O | Toggle the current output’s Options, or global Options elsewhere |
| Ctrl-P 0 | Focus Input |
| Ctrl-P 1…6 | Focus the matching output pane |
| Ctrl-Q | Save and quit |
| Ctrl-R | Run all visible outputs |
| Ctrl-S | Show and copy the active output's CLI command |
| Ctrl-T | Insert a hard tab at the Input cursor |
| Ctrl-V | Open the focused pane in an editor (default `vim`) |
| Ctrl-X | Maximize or restore the current pane |
| Ctrl-Z | Suspend to the shell; use `fg` to resume |
| Esc | Close a dropdown or auxiliary pane |

Press Ctrl-P, release it, then press 0 for Input or 1–6 for an output.
Escape cancels pane selection; other keys cancel and keep their usual behavior.
Help and Options do not count as numbered panes.
Shortcuts for outputs that are not open do nothing.

Some terminals encode Backspace as Ctrl-H, which opens Help too.
Ctrl-G replaces Input with the complete raw output, including when empty.
This follows normal input editing behavior: live mode reruns outputs, while
manual mode marks them stale until Ctrl-R.
Tabs display as `⟶ ` in Input and output panes, using two terminal columns.
Saved input, output, and Ctrl-G copies retain literal tab characters.
Ctrl-T inserts one literal tab at the Input cursor.
The Input header's Clear button clears the input.
Output headers contain the pane number, format selector, and Options button.
The last active output remains the command target while Input or Help has focus.

## Output panes and layouts

Global Options controls Live run, Mouse support, the number of outputs (one to six), layout,
and Full Reset.
Each output has its own format, options, scroll position, and processing result.
New panes copy the highest-numbered existing configuration, then run against
the current input without copying its cached output.
Removing panes deletes their settings and results.

- **Columns:** Input and every output side by side.
- **Grid (default):** Full-height Input beside a responsive output grid.
  Input has the same width as each output column, allowing one-cell rounding.
- **Stacked:** Input above a responsive output grid.
- **Rows:** Input and outputs arranged vertically.

Options and Help normally occupy a separate sidebar.
Ctrl-X temporarily maximizes the current pane, including Options or Help,
without changing the saved layout.
Ctrl-X again or Esc restores the layout.
Tab and Shift-Tab can switch panes while maximized.
Options and Help replace each other rather than opening multiple sidebars.
Output Options follows the active output; global Options remains global.
When the requested arrangement cannot fit, only the active workspace pane is
shown; Tab and Shift-Tab still reach the other panes.
Older sessions using the removed Focus layout load as Grid.
Columns keeps all panes visible as long as their borders and content can fit.

Live run processes input edits after a short delay.
Option changes rerun the affected output even when Live run is disabled.
Adding an output runs it immediately.
Layout changes only redraw the interface.
Canceled and superseded runs cannot overwrite newer output.

## Output configuration

Formats include ordinary YAML, preserved YAML, compact or pretty JSON, and
compact or detailed tokens, events, and nodes.

Version defaults offers none, v2, v3, and v4.
Selecting a version applies its Indent, Line width, compact-seq-indent, unicode,
and unique-keys values.
Selecting none removes the preset while retaining the current option values.
Indent offers default or 2-9 spaces.
Line width offers Unlimited and several common widths; the session file accepts
custom integers.

Boolean controls show `[+]` for true, `[-]` for false, and `[ ]` for default.
A blank YAML value uses the default, while true and false explicitly override it.
Options unsupported by a selected processing mode retain ordinary CLI behavior.
Advanced CLI arguments can be stored in a pane's `args` sequence.
They must not include an input filename or TUI/session launch flags.

**Option settings ▾** at the end of the Options section reads or writes option settings
and copies them to another output or all outputs.
It transfers version defaults, boolean options, indent, and line width.
Output format, plugin settings, and output text remain unchanged.
Files use a YAML mapping with the same option keys as the session file.
Relative filenames use the session directory, and overwriting requires confirmation.


Reset Output Options restores defaults for that output and reruns it.
Full Reset restores the two default outputs, live processing, Grid layout,
and the built-in example input.
It does not reread personal defaults.

New sessions start with two outputs: YAML preserved and JSON pretty.
Use `./go-yaml --tui -y -y -y` for three YAML outputs.
Format flags override the session's pane count and output formats.

## Session files and personal defaults

The default session file is `.go-yaml.yaml` in the working directory.
It contains configuration, input, and cached output for every selected pane.
The output count is inferred from contiguous numeric keys `1` through `N`.
There is no separate `output-count` field or session-format version.
The `go-yaml` field records the CLI version, not a processing preset.
Loading a different version's session does not switch library versions.

Configuration fields are flat within each pane.
Pane 1 contains explanatory comments and blank lines between options;
later panes use the same keys without repeated comments.
Each output stores `plugins:` immediately before its cached `output:`.
With no plugins configured, it contains `plugins: {}`.
OUTPUT-1 includes a single plugin documentation link above that mapping.
Legacy singular `plugin:` entries are read and rewritten as `plugins:` on save;
entries containing both spellings are rejected.
Input and cached output use literal scalars when possible.
Escaped or binary scalars preserve bytes that literal YAML cannot represent.
Saved results appear immediately on opening; Live run refreshes them when enabled.
With Live run disabled, use Ctrl-R or change an output option to refresh results.

Save a customized session as `~/.go-yaml/session.yaml` to initialize new sessions
started with explicit `--tui`.
Starting `./go-yaml` without arguments does not read this template.
Selection order is:

1. An explicit `--session=FILE` uses that file directly.
2. An existing local `.go-yaml.yaml` restores the local session.
3. With `--tui`, the home template initializes a new local session.
4. Otherwise, built-in defaults and example input are used.

Ordinary local saves never modify the home template.
To edit it directly, explicitly select it with `--session`.
When selected, malformed home templates produce an error.
Existing `.go-yaml` files are renamed automatically.
Legacy directory sessions migrate with their old files retained in a numbered
`.go-yaml.backup` directory.
Default session files and migration backups are ignored locally in Git.
Named session files are not automatically ignored, so they can be shared or
committed deliberately.
`make clean` removes the local `.go-yaml.yaml`, not named sessions or templates.

## External editing and sharing

Ctrl-V opens the focused pane in an editor.
It replaces the input editor's Ctrl-V clipboard-paste binding.
Terminal paste, such as Ctrl-Shift-V in GNOME Terminal, still works.
Dropdowns and prompts retain their own key handling.

Ctrl-V in Input uses `$VISUAL`, then `$EDITOR`, then vim, on a temporary raw-input
file and imports the edited bytes afterward.
Ctrl-V in an output pane opens a temporary copy of its complete output using
`$VISUAL`, then `$EDITOR`, then vim.
Changes saved in the editor are discarded on return and do not affect input,
cached output, options, or processing.
Ctrl-V in Help opens the complete help text in a temporary file.
Edits are discarded on return, as with output panes.
Ctrl-V anywhere in Options opens the active session file in Vim, positioned at
the selected output entry when editing output configuration.
This includes plugin controls and both settings menus.
Edit plugin configuration in that output's `plugins:` mapping.
Background saves pause during session editing.
Invalid edits offer re-edit or discard; discard restores the last valid state.
Editing cached output alone does not trigger processing.

Share a session file alongside a bug report or pull request.
The recipient can run `go-yaml --session=FILE` to open it directly.
CLI arguments that reference external files or plugins still require those
resources; the session embeds input and results, not external dependencies.

Ctrl-S shows and copies a Bash here-string command, for example:

```bash
<<<$'foo: bar' ./go-yaml -J
```

Here-strings append a newline.
One existing final newline is removed before quoting, so input lacking a final
newline gains one when the command runs.
Bash cannot represent NUL bytes in a here-string.
Clipboard errors leave the command visible for manual copying.

## Plugins

Each output's Options pane has a Plugins section after Options.
The **Plugin settings ▾** selector is at the end of that section, followed by
Reset Output Options.
Only implementations linked into the executable are selectable.
An Implementation selector appears only when more than one is available.

Press Space or Enter on a plugin's `[-]` / `[+]` control to toggle its override.
Enabling it reveals applicable settings.
Turning it off removes its entry from the session instead of storing `false`.
Base configuration from embedded defaults or `-C` then applies for that API.
To request explicit disabling behavior, set the plugin to `false` in the session
YAML with Ctrl-V.
For example, explicit `alias-data: false` rejects aliases; explicit
`loader-limits: false` retains the core safety limits.

Dropdowns distinguish inheritance from explicit values:

```text
formatter: ▾
Select:
› default (v4)
  v4
  v3
```

Selecting default removes the field override and leaves its displayed value blank.
Selecting `v4` stores and displays it explicitly, even though it is the default.
Default labels reflect dependent settings, such as tab-indent's load mode.
Editable limits accept an integer, `default` (omit), or `unlimited` (YAML null).
Alias-Data file paths use a text field.

Controls appear only when applicable:

- Error-format `position` appears for v4, including the default formatter.
- Tab-indent `auto` scope appears only when the effective load style is `auto`.
  An explicit `load` overrides the mode's load default.
- Custom implementations do not receive built-in implementation controls.

Tab-indent retains a saved auto-detection scope while that control is hidden.
Switching the error formatter replaces its formatter-specific configuration.
Editing a hidden field cannot silently switch the formatter or mode.
Every control change reruns the affected output, even with Live run disabled.

Use Ctrl-V anywhere in Options to edit the session YAML, including plugin
settings not represented by controls.
Alias-Data's visual `env` selector offers default (false), true, and false.
Use the editor for `data` mappings and all valid `env` selectors:

```yaml
plugins:
  alias-data:
    env: [HOME, USER]
```

Other `env` values include `true` for all environment variables, `false` for none,
a single variable name, or a wildcard string such as `APP_*`.
Environment values are read during processing; the session stores the selector.
Existing custom fields survive changes to other controls.

### Plugin settings files and copying

The Plugin settings menu lists `read from file`, `write to file`, each other
visible output as `copy to OUTPUT-N`, then `copy to all OUTPUTs`.
Copy actions appear only with multiple outputs.
They copy the active output's resolved settings as independent inline mappings
and rerun the destination outputs, preserving their other options and formats.

Read copies resolved settings into the active output for editing in the session.
Write exports resolved settings under `plugins:` and asks before overwriting.
Relative filenames resolve against the session directory.
Both settings menus can use the same file, as described below.

Sessions can also reference a plugin file directly:

```yaml
outputs:
  1:
    format: yaml
    plugins:
      tab-indent:
        mode: auto
        dump: tabs
  2:
    format: json-pretty
    plugins: ./plugins.yaml
```

Referenced files accept a bare plugin mapping or a top-level `plugins:` section.
Relative filenames resolve against the session directory.
Paths inside plugin settings retain ordinary CLI working-directory semantics.
Files are reread on each run; there is no background file watcher.
File-backed controls are read-only.
Use **Edit file** to edit the shared file, or **Copy into session** for an
independent editable copy.
Ctrl-V still opens the session YAML, where the filename reference is stored.
Returning from Edit file reruns all panes referencing that file.
Invalid file edits offer R to re-edit or D to discard and restore the original.
Missing files and unavailable implementations produce errors in the affected
output without deleting its configuration.

Plugin mappings can contain `import: plugin-config-file.yaml`.
Imports accept bare mappings or a top-level `plugins:` section.
Relative import paths resolve against the containing file's directory, or the
session directory for inline settings.
Local entries replace imported settings for the same plugin API.
Imports are reread on each run, and cycles are rejected.
An empty or comments-only plugin file means no overrides, just like `{}`.

Saved CLI plugin arguments are migrated into the output's plugin mapping.
Explicit mapping entries take precedence for the same API.
Repeated plugin selections replace each API's complete configuration.
Ctrl-S embeds a resolved snapshot using `--plugin='{...}'` or equivalent YAML.
Files referenced inside that snapshot are still required.
Reset Output Options clears that output's plugin overrides.
Full Reset clears all output overrides.

## Shared settings files

Options and plugins can share one settings file:

```yaml
version-defaults: none
indent: 2
line-width: null
unicode: true
plugins:
  tab-indent:
    mode: auto
```

Each settings menu reads its own section and preserves the other section when
writing to an existing file.
Plugin exports use `plugins:`; bare plugin mappings remain supported for reading.
These reusable settings files are separate from complete TUI sessions.
The core library's `yaml.OptsYAML` and CLI build options use singular `plugin:`;
TUI sessions and shared settings files use plural `plugins:`.

## Browser version

`make cli-serve` runs this workbench locally in a browser using Go WebAssembly.
`make cli-publish` deploys the static build through the `gh-pages` branch.
The same Go pane model, rendering, plugin controls, and session YAML serve both
terminal and browser interfaces.
The browser provides a Vim-style editor, session import/export, and toolbar icon
buttons for shortcuts reserved by the browser.
See [the browser guide](../../web/README.md) for build commands, publishing,
clipboard behavior, and filesystem/environment limitations.

## Sharing sessions

Use `[Share]` beside `[Help]` to generate and copy a session URL.
Paste a share URL by itself into INPUT to load it without a network request.
The imported session follows the current autosave destination.

`go-yaml --share session.yaml` prints a URL, and `go-yaml --unshare URL`
prints session YAML. Either option accepts `-` for stdin.
Use `--share-base-url URL` to override the browser address.
See the [browser sharing guide](../../web/README.md#share-sessions) for encoding, limits, and fork defaults.
