# go-yaml interactive workbench

The TUI helps explore YAML behavior, compare output formats and options, and
share reproducible examples with bug reports and pull requests.
It uses the same processing engine as the [go-yaml CLI](../../README.md).

The embedded [TUI definition](definition.yaml) sets the maximum and initial
outputs, available formats and flag aliases, sidebar split range, and option
menu choices for both the terminal and browser.
It also defines plugin shorthands and conditional defaults, settings copy
groups, session field order, and the flags used in command previews.
Both entry points use the session application from `climit`.
To add a formatting field, declare its label, choices (or `kind: text`),
argument template and copy group in the output panel.
The shared controller uses the same field for editing, session storage and
command generation.
The shared profile also converts fields to flags and reads historical sessions.
The CLI supplies effective YAML defaults, Go type validation and plugin discovery,
resolution and validation.
Changes take effect when the CLI or browser bundle is rebuilt.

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
./go-yaml --web my-session.yaml
```

A controlling terminal is required.
An input filename or piped input overrides the session's input.
Output format flags select one to six panes in command-line order, including
repeated formats: `./go-yaml --tui -Y -e -j`.
Other processing flags apply to all outputs selected this way.
Without format flags, processing flags initialize output pane 1.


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

Global Options controls Live run, Mouse support, layout, and Full Reset.
Each output has its own format, options, scroll position, and processing result.
On desktop, use `+` to duplicate an output immediately after it, up to six
outputs. Use `<` or `>` to swap configurations and `X` to remove an output.
On phones, the output dropdown switches which configured output is visible.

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
Indent offers 2-9 spaces.
Line width offers Unlimited and several common widths.
The session file accepts custom widths.
For Indent, Line width, Line break, and Quote preference, a blank selector
means the value is inherited.
The menu shows the inherited value as `default (value)` when it can be
resolved from the CLI configuration and version preset.
Choosing that entry clears the override.

Boolean controls show `[+]` for true, `[-]` for false, and `[ ]` for default.
A blank YAML value uses the default, while true and false explicitly override it.
Options unsupported by a selected processing mode retain ordinary CLI behavior.
Open **Copy Settings** above **Reset Output Options**.
In **Copy to**, check one or more destination outputs, or check **All**.
In **Copy from**, pick one source output to copy into the current output.
The **Write to file** and **Read from file** sections save or load the current
output's settings.
Each section has Options, API, and Plugins checkboxes and its own action button.
Use **All** in the settings row to select all three categories.
Copy to becomes available once you select a destination and a category.
Options includes formatting settings. API includes the Go type and input and
output API selections.
Relative filenames use the session directory.
The terminal asks before overwriting an existing file.
The browser offers a new download or a download merged with a file you select.

Reset Output Options restores defaults for that output and reruns it.
Full Reset restores the four default outputs, live processing, Grid layout,
and the built-in example input.
It does not reread personal defaults.

New sessions start with four outputs: YAML preserved, JSON pretty, Events, and Nodes.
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

1. An existing local `.go-yaml.yaml` restores the local session.
2. With `--tui`, the home template initializes a new local session.
3. Otherwise, built-in defaults and example input are used.

Ordinary local saves never modify the home template.
Edit the home template directly with a text editor.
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
This includes the plugin controls and the Copy Settings button.
Edit plugin configuration in that output's `plugins:` mapping.
Background saves pause during session editing.
Invalid edits offer re-edit or discard; discard restores the last valid state.
Editing cached output alone does not trigger processing.

Share a session file alongside a bug report or pull request.
The recipient can run `go-yaml --web FILE` to open it directly.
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

Use **Line break** to choose LF (`ln`), CR (`cr`), or CRLF (`crln`).
Use **Quote preference** to choose `single`, `double`, or `legacy` when YAML
needs quotes.
Choosing `default` clears the override and uses the underlying options or
version preset.
Both settings are stored under their own names in the output's session YAML.

## API

Each output has a Type editor and two API selectors.
Choose Load, Decode, or Unmarshal for input and Dump, Encode, or Marshal for
output.
Load and Dump are the defaults.
Selecting an API clears the other flags for that direction.
Enter a Go type expression such as `[]string` or
``struct { Name string `yaml:"name"` }``.
Clear Type to load without a destination type.
Use the session editor for multiline type expressions.
The classic selections use the same processing rules as the equivalent CLI flags.

The fields live directly under each output in session YAML.
`from`, `long`, and `config` are also available in session YAML.
`config` names a file on the terminal host and is unavailable in the browser.
Option settings file and copy actions include these fields.
Reset Output Options clears them.

Older sessions and share links can still supply `args`.
Supported flags move to named fields when the session is saved or shared.
An unsupported argument is reported with its output number so it can be
corrected in the old session.
New share links use named settings and require the updated browser build.

## Plugins

Each output's Options pane has a Plugins section after Options.
Use **Copy Settings** below the Plugins section to transfer plugin settings.
Only implementations linked into the executable are selectable.
An Implementation selector appears only when more than one is available.

Press Space or Enter on a plugin's `[-]` / `[+]` control to toggle its override.
Enabling it reveals applicable settings.
Turning it off removes its entry from the session instead of storing `false`.
Base configuration from embedded defaults or `-C` then applies for that API.
For Alias-Data, set `disable: true` to reject alias references.
The other Alias-Data controls are hidden while aliases are disabled, and their
saved values are restored when you set Disable to false or default.
An existing `alias-data: false` entry also shows the Disable control.
For plugins without this control, use the session editor to set an explicit
`false` value where supported.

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
Its `data: [Edit]` control opens the session editor for inline anchor values.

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
Use the editor for custom `env` selectors and `data` mappings:

```yaml
plugins:
  alias-data:
    env: [HOME, USER]
    data:
      defaults: {size: 3}
```

Other `env` values include `true` for all environment variables, `false` for none,
a single variable name, or a wildcard string such as `APP_*`.
Environment values are read during processing; the session stores the selector.
Existing custom fields survive changes to other controls.

### Plugin settings files and copying

Copy Settings transfers independent snapshots of the source output's resolved
plugin settings.
A plugin import copies the resolved settings into the current output.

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

Copy Settings reads or writes the checked settings.
Checking both Options and Plugins on import requires both sections in the file.
Writing to an existing file preserves unselected sections and unrelated keys.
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

Use `[Share]` at the end of the header to generate and copy a session URL.
The notice next to it confirms actions such as copying settings, loading and
writing settings files, resetting options, clearing input, and changing layouts.
Notices use the status line when the header is too narrow.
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
See the [browser sharing guide](../../web/README.md#share-sessions) for encoding, limits, and fork defaults.
