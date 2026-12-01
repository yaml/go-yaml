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
| Ctrl-P 0 | Focus Input |
| Ctrl-P 1…6 | Focus the matching output pane |
| Ctrl-C twice | Save and quit after confirmation |
| Ctrl-E | Open the current pane in an external editor |
| Ctrl-H | Toggle Help |
| Ctrl-L | Clear Input and focus it |
| Ctrl-N | Change layout |
| Ctrl-O | Toggle the current output’s Options, or global Options elsewhere |
| Ctrl-G | Replace Input with the focused output and focus Input |
| Ctrl-Q | Save and quit |
| Ctrl-R | Run all visible outputs |
| Ctrl-S | Show and copy the active output's CLI command |
| Ctrl-T | Insert a hard tab at the Input cursor |
| Ctrl-X | Maximize or restore the current pane |
| Ctrl-Z | Suspend to the shell; use `fg` to resume |
| Esc | Close a dropdown or auxiliary pane |

Some terminals encode Backspace as Ctrl-H, which opens Help too.
Ctrl-G replaces Input with the complete raw output, including when empty.
This follows normal input editing behavior: live mode reruns outputs, while
manual mode marks them stale until Ctrl-R.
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
Shift-Tab can switch panes while maximized.
They replace each other rather than opening multiple sidebars.
Output Options follows the active output; global Options remains global.
When the requested arrangement cannot fit, only the active workspace pane is
shown; Shift-Tab still reaches the other panes.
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

Ctrl-E in Input uses `$VISUAL`, then `$EDITOR`, then vi, on a temporary raw-input
file and imports the edited bytes afterward.
Ctrl-E in an output pane opens a temporary copy of its complete output using
the same editor preference.
Changes saved in the editor are discarded on return and do not affect input,
cached output, options, or processing.
Ctrl-E in Help opens the complete help text in a temporary file.
Edits are discarded on return, as with output panes.
Ctrl-E in Options opens the active session file in Vim, positioned at the selected
output entry when editing output configuration.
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

Each output's Options pane has a separate Plugins section after Options.
Reset Output Options appears below the plugin controls.
**Plugin settings ▾** at the end of the Plugins section
copies another output's resolved plugin settings as an independent inline map.
Choose `copy to OUTPUT-N` to copy to that pane, or `copy to all OUTPUTs` to copy the
current pane's plugin settings to every other visible output and rerun them.
Other output options remain unchanged.
Only implementations linked into the current executable are selectable.
Press Space or Enter on a plugin's `[-]` / `[+]` control to toggle it.
Enabling a plugin reveals its implementation and settings controls.
Disabling it hides those controls and applies that API's disabling behavior.
Plugins without a pane override display `[-]`; base CLI settings still apply
until an explicit override is selected.
Disabling Alias-Data rejects aliases, while disabling Loader-Limits retains
the core safety limits.

Selectors cover implementations and built-in enum settings.
Editable limits accept an integer, `default` (omit the setting), or
`unlimited` (YAML null).
Alias-Data file paths use a text field.
Use **Ctrl-E** anywhere in Options to edit the session YAML at the active output.
Edit its `plugins:` mapping for custom settings, alias data/environment mappings,
or settings not represented by forms.
Unknown settings survive edits to other fields.
Every control change reruns the affected output, even with Live run disabled.

The session always includes `plugins: {}` when no overrides are configured.
OUTPUT-1 includes a link to the plugin configuration documentation.
An empty or comments-only file means no overrides, just like `{}`.
Imports accept either a direct plugin mapping or a CLI configuration with a
`plugins:` mapping; other CLI configuration keys are ignored.
Relative import paths resolve against the session directory, and nested imports
resolve against their containing file's directory.
Local entries replace imported settings for the same plugin API.
Imports are reread on each run, and import cycles are rejected.

Sessions can store an inline mapping or a filename:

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

Referenced files contain either a bare plugin mapping or a top-level `plugins:`
section in a shared settings file.
Relative plugin filenames resolve against the session file's directory.
Paths inside plugin settings retain ordinary CLI working-directory semantics.
Files are reread on each run; there is no background file watcher.

File-backed controls are read-only.
Use **Edit file** to edit the shared file, or **Copy into session** to make an
independent inline copy before changing controls.
Returning from the file editor reruns all panes referencing that file.
Invalid edits offer R to re-edit or D to discard and restore the original file.
Missing files and unavailable implementations produce errors in the affected
output without deleting its configuration.

Existing plugin selections in saved CLI arguments are imported into the plugin
mapping.
Explicit mapping entries take precedence for the same API.
Base configuration from embedded defaults or `-C` remains in effect for APIs
without overrides.
Repeated plugin selections replace each API's configuration rather than merging
its individual settings.
Non-plugin option precedence is unchanged.

Ctrl-S copies an inline snapshot of the resolved plugin mapping using
`--plugin='{...}'` or equivalent quoted YAML.
The copied command needs no temporary plugin-configuration file.
Files referenced inside that mapping are still required.
Reset Output Options clears its plugin overrides; Full Reset clears all overrides.

The Plugin settings menu starts with `read from file` and `write to file`.
Read copies settings into the active output for editing in the session.
Write exports resolved settings as YAML and asks before overwriting a file.
Relative filenames use the session directory; imports use the importing file's
directory.
Copy actions appear only when multiple outputs are visible.

Press Ctrl-P, release it, then press 0 for Input or 1–6 for an output.
Escape cancels pane selection; other keys cancel and keep their usual behavior.
Help and Options do not count as numbered panes.
Shortcuts for outputs that are not open do nothing.

**Option settings ▾** at the end of the Options section reads or writes option settings
and copies them to another output or all outputs.
It transfers version defaults, boolean options, indent, and line width.
Output format, plugin settings, and output text remain unchanged.
Files use a YAML mapping with the same option keys as the session file.
Relative filenames use the session directory, and overwriting requires confirmation.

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
Plugin exports use the top-level `plugins:` mapping; bare plugin mappings remain
supported for reading.
Session output entries also use `plugins:`.
Legacy singular `plugin:` entries are read and rewritten as `plugins:`.

Plugin controls show only settings applicable to the selected configuration.
The error-format `position` control appears for v4, including the default
formatter, and is hidden for v3.
The tab-indent `auto` scope control appears only when the effective load style
is auto-detection; explicit `load` overrides the mode's load default.
Hidden settings are retained, and editing a hidden field cannot silently switch
the formatter or mode.
Custom implementations do not receive built-in implementation controls.
