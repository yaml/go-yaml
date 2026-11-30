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
Use Ctrl-O, arrow keys, and Enter to re-enable it without the mouse.
The `mouse` session setting defaults to true and is restored after editor use.
Hold Shift while dragging to select terminal text in terminals that support it.

| Shortcut | Action |
| --- | --- |
| Ctrl-O | Toggle global Options |
| Ctrl-H | Toggle Help |
| Ctrl-E | Open the current pane in an external editor |
| Ctrl-R | Run all visible outputs |
| Ctrl-S | Show and copy the active output's CLI command |
| Ctrl-N | Change layout |
| Ctrl-X | Maximize or restore the current pane |
| Ctrl-L | Clear Input and focus it |
| Ctrl-Q | Save and quit |
| Ctrl-Z | Suspend to the shell; use `fg` to resume |
| Ctrl-C twice | Save and quit after confirmation |
| Esc | Close a dropdown or auxiliary pane |

Some terminals encode Backspace as Ctrl-H, which opens Help too.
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
Tab can switch panes while maximized.
They replace each other rather than opening multiple sidebars.
Output Options follows the active output; global Options remains global.
When the requested arrangement cannot fit, only the active workspace pane is
shown; Tab still reaches the other panes.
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

Reset Output restores defaults for that output and reruns it.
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
