# Browser CLI

The browser runs the shared Go TUI and YAML processor through WebAssembly.
No YAML processing server is involved.
All JavaScript, styles, and Wasm assets are bundled with the static site.

## Build and serve

From the repository root:

```bash
make cli-serve
make cli-serve PORT=9000
```

Open `http://localhost:8000` by default.
The server binds to `127.0.0.1`; override `HOST` to change that.
It serves only `.cache/web/site/` and rebuilds before starting.
Restart it to pick up source changes.
`make web` builds the static files without starting a server.

Makes installs Go and Node under `.cache/` on Linux and macOS.
JavaScript dependencies use the committed lockfile and a repository-local npm
cache.
The build copies pinned Bubble Tea and clipboard dependencies into
`.cache/web/deps/` and adds the small compatibility files from `climit/web/compat/`.
A generated Go workspace selects those copies only for browser builds.
The native module configuration and Go module cache are unchanged.
The shared CLI requires Go 1.26 or newer, including Wasm builds.
The browser supplies initial terminal dimensions and newline conversion for
Bubble Tea v2; subsequent resize events update the shared renderer.

## Using the CLI

The panes, layouts, dropdowns, options, and built-in plugins are shared with the
terminal version.
Supported TUI shortcuts take precedence while the terminal is focused.
Use the pencil button to open a pane in the editor.
Ctrl-V uses normal browser paste behavior.
Browsers reserve some keys, such as Ctrl-T or Ctrl-N; use the toolbar icon buttons for
any shortcut your browser intercepts.
Ctrl-P followed by 0 through 6 focuses the input or matching output pane.
The Help icon opens a browser guide covering panes, options, plugins, editing,
sessions, clipboard access, and shortcuts.
Ctrl-H opens the compact help overlay inside the terminal.
Help and Options appear over the workspace without rearranging its panes.
Use Close, Escape, or tap outside the overlay to dismiss it.
Turn off **Modal layover** in main Options to use side panes instead.
The session saves this as `layover-options`.
Phone layouts keep Help and Options full-screen.
On touch devices, only tapping the input content or an editable field opens the
keyboard; navigation controls do not.
Ctrl-G still gives the focused output to INPUT; it has no toolbar button.
Use browser copy and paste commands for clipboard access.

The editor uses CodeMirror with Normal and Vim modes.
Select the mode at the top of the editor.
Normal is the default; the browser remembers your selection.
Tab inserts a literal tab, displayed as ⟶ with two-column tab stops.
In Vim mode, Tab inserts only in insert mode; otherwise it does nothing.
The arrow is visual only; saved and copied text retains the tab character.
Input and session settings can be edited; output and Help open as read-only
previews.
Save applies changes and closes the editor.
In Vim mode, `:w`, `:wq`, and `:x` do the same.
Invalid session settings remain open with an error.
Cancel or `:q!` discards edits; `:q` closes an unchanged editor.
Escape changes Vim modes and does not dismiss the editor.

Sessions autosave in browser storage, separately for each site path.
Share links exchange sessions with the native TUI.
Clearing browser data removes saved sessions; copy settings YAML for a backup.
Storage failures are shown in the page status and do not prevent processing.
Close the browser tab when finished; there is no Save and Quit action.

The Option Settings and Plugin Settings menus import and export YAML files.
When exporting, select an existing file to merge its other section into the
new download, or choose New file.
Downloads do not overwrite the selected source file automatically.

Filesystem paths and plugin imports are unavailable in the browser.
Alias-data environment access uses only the simulated values below.
Imported sessions retain those settings, but affected outputs explain why they
cannot run.
Use inline plugin data and import settings through the file picker instead.
External compiled plugins are not included in the browser build.

## Publish to GitHub Pages

```bash
make cli-publish
make cli-publish PAGES_REMOTE=origin
```

The target builds the site and publishes only generated assets to `gh-pages`.
It uses an isolated temporary checkout, preserves deployment history and an
existing `CNAME`, removes obsolete assets, and skips unchanged deployments.
It does not change the current branch or force-update the remote branch.
Your local Git credentials must permit publishing to the selected remote.
Concurrent remote changes cause publication to fail; rerun to rebuild on the
new branch tip.

In the repository's GitHub Pages settings, select **Deploy from a branch**,
then **gh-pages** and **/(root)** after the first publication.
The generated `.nojekyll` disables Jekyll processing.
Relative asset paths work under a project URL such as `/go-yaml/`.
Browser sessions and imported files are never part of the generated site.

## Validation

```bash
make test-cmd test-cli-build
make test-web
make test-web WEB_TEST_ARGS=--project=chromium
```

`make test-web` installs Playwright browsers under `.cache/web/browsers/` and
runs Chromium, Firefox, and WebKit scenarios plus publication tests against a
temporary local Git remote.
No live GitHub publication is performed by these tests.
Linux may require additional browser system libraries; Playwright reports any
missing packages.
The test suite also requires an environment that permits browser processes.
macOS browser dependencies are supplied by Playwright and the operating system.

Browser tests cover native/Wasm output parity, cancellation, editing, session
persistence, settings editing, shortcut routing, clipboard fallbacks, and storage
failures.
Native tests continue covering the shared controls and processing behavior.

Ctrl-L clears and focuses INPUT.
Use the Next Layout button to cycle layouts.
Ctrl-N is left to the browser for opening a new window.
Ctrl-C retains browser copy behavior and does not quit the CLI.

Live Run and Mouse Support are always enabled in the browser, including for
imported sessions. Their switches and the toolbar Run button are hidden.

At portrait phone widths, INPUT is stacked above the selected output.
Use the output title dropdown to switch between configured outputs.
Other outputs and the desktop layout are retained for wider screens.
Help and Options fill the terminal area; tap Close to return to the panes.

In phone landscape view, INPUT and the selected output appear side by side.
Help and Options still fill the terminal area and have a Close button.

## Share sessions

Click `[Share]` beside `[Help]` to copy a snapshot URL.
The status line confirms copying; a URL preview opens if copying fails.
Paste a share URL by itself into INPUT to load it in the browser or terminal.
Opening the URL in a browser loads it ahead of locally saved state.
After a valid link loads, its fragment and refresh parameter are removed without adding a history entry.
Invalid links leave the current session intact.
Loaded sessions use the current save destination and autosave behavior.

Links include `?refresh=<epoch-seconds>` to request fresh HTML when opened.
Links contain compressed session data in the fragment; no upload is required.
Anyone with the link can read the input and configuration.
Cached outputs and resolved environment values are excluded.
External files are not embedded.
Links above 8 KiB show a notice because some sharing channels truncate them.
The limits are 1 MiB compressed and 8 MiB decoded; copy settings YAML for larger
sessions.

```bash
go-yaml --share session.yaml
go-yaml --share - < session.yaml
go-yaml --web session.yaml
```

`--share -` and `--web -` read session YAML or input from stdin.
Bare `--web` opens fresh defaults and example input.
Builds derive the default from the GitHub origin remote, including forks.
Use `make cli SHARE_BASE_URL=https://example.com/demo/` for a custom address.
Without a recognizable remote the default is `https://yaml.github.io/go-yaml/`.
Browser links use the current page address.

The browser worker has only this dummy environment:

```yaml
HOME: /home/yaml
PATH: /usr/local/bin:/usr/bin:/bin
USER: yaml
TMPDIR: /tmp
EDITOR: vim
```

Alias-data accepts `env: true`, a single name, or a list of names.
Unknown names report an error; the terminal uses its real environment.

Runtime asset URLs include a content-derived build version so cached JavaScript,
CSS, and Wasm assets do not get mixed across deployments.
Startup errors are shown in the page status instead of leaving Loading CLI
visible indefinitely.

The terminal header title links to the GitHub repository in a new tab.
Browser builds derive this link from the origin remote, so fork builds link
to their fork; builds without a GitHub origin link to yaml/go-yaml.

On touch screens, swipe vertically inside a TUI pane to scroll it.
The gesture stays with the pane where it started; taps and pinch zoom remain
available. The editor and browser guide use their normal touch scrolling.

## UI definition

Both builds embed `cmd/go-yaml/internal/tui/definition.yaml`.
Edit it to change default panes, formats, settings sections, shortcuts, toolbar
actions, page titles, or help text, then rebuild the CLI or site.
The browser guide body is in `cmd/go-yaml/web/help.html`.

The CLI binds the definition to its YAML processor, plugin settings, session
files, and share URLs. The CLImit module supplies the pane renderer, input
handling, settings-transfer dialog, and browser terminal.
Its `web/` directory also supplies the static site builder, local server,
GitHub Pages publisher, and shared browser editor tests.
