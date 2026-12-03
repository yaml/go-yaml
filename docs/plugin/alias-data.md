# Alias-Data

Alias-Data controls anchor storage and alias lookup while loading.
The default policy is active and behaves like ordinary go-yaml v4:
anchors belong to one document and unknown aliases are errors.
Dumping behavior is unchanged.

For example, supply an anchor named `defaults` in `options.yaml`:

```yaml
plugin:
  alias-data:
    data:
      defaults: {color: blue, size: 3}
```

An `input.yaml` file can reference that value without declaring an anchor:

```yaml
item: *defaults
```

```console
$ go-yaml --config=options.yaml -j input.yaml
{"item":{"color":"blue","size":3}}
```

Use mapping settings such as `{stream: true}` and `{disable: true}` when
explicit configuration is easiest to read.
The shorter forms below follow the shared plugin configuration convention:
`true` selects the default implementation, an implementation-name string
selects a named implementation, and a mapping supplies settings.
The built-in implementation is named `alias-data`, just as a parser
implementation can be named `go-yaml` or `reference`.
`disable` is an Alias-Data rejection shorthand, also usable in the CLI's
string-only selector syntax as `--plugin=alias-data=disable`.
`false` and `{disable: true}` select the same rejection policy because
ordinary YAML alias processing is otherwise active by default.

| Configuration under `plugin.alias-data` | Behavior |
|---|---|
| Omitted | Ordinary document-scoped aliases |
| `true`, `{}`, or `alias-data` | Retain anchors across documents |
| `{stream: false}` | Ordinary document-scoped aliases |
| `{stream: true}` | Retain anchors across documents |
| `{path: true}` | Dotted paths and stream retention |
| `{path: true, stream: false}` | Dotted paths within each document |
| `{relative: true}` | Relative paths, sibling offsets, and snapshots |
| `false`, `disable`, or `{disable: true}` | Reject alias references |

Disabling aliases permits unused `&anchor` declarations and quoted `'*text'`.
It rejects local, external, cross-document, and merge-value alias references.
Saved settings in a disabled mapping are ignored without reading their sources.
Other plugin APIs keep their existing disabling semantics.

## Configuration

```yaml
plugin:
  alias-data:
    data:
      defaults: {color: blue, size: 3}
    file: aliases.yaml
    env: APP_*
    stream: false
```

`data` maps anchor names to arbitrary values.
`file` names exactly one mapping document, parsed with the selected parser and
ordinary aliases, without external alias sources.
Values retain their YAML tags, scalar spellings, styles, and alias edges until
destination decoding.
This supports values such as `!!binary` and application tags used by custom
unmarshalers.
Root merge directives are applied before validating the resulting anchor names.
Relative paths use the working directory.

`env` accepts `true` for the full environment, `false` to select nothing, a
string selector, or a sequence of exact names.
Only `*` has wildcard meaning in a string selector.
Environment values stay strings, including strings such as `001` and `false`.
Missing exact names are errors; an unmatched wildcard selects nothing.

Names supplied by data, file, and environment sources must match
`[A-Za-z0-9_-]+`.
Ordinary YAML anchor names retain go-yaml's existing rules.

Lookup order is current-document anchors, inline data, file data, environment
data, then anchors retained from previous documents.
A local definition takes precedence only after its position in the input.
Null and false are valid found values.
Mapping values work with merge keys.

An explicit empty selection enables stream retention.
A nonempty configuration defaults to document scope unless `stream: true`
or `path: true` is present.
An explicit `stream: false` overrides the path default.
`disable: false` is a host control field, so it does not make an otherwise
empty configuration nonempty.

Sources are read once when a new stream begins loading.
Configuration parsing, CLI builds, and help do not read sources.
Reusing a plugin or options creates a fresh snapshot and independent anchors
for each loader.
Callers must not mutate supplied Go values during snapshot creation.

## Dotted anchor paths

```yaml
# Options file
plugin:
  alias-data:
    path: true
```

```yaml
# Input
settings: &x1 {foo: {bar: 42}}
items: &x2 [zero, one, two, {baz: found}]
answer: *x1.foo.bar
selected: *x2.3.baz
numbers: &foo {'42': {bar: found}}
numeric: *foo.'42'.bar
```

The results include `answer: 42` and `selected: found`.
Split dotted aliases on `.` and validate every component against these
patterns, using ASCII word characters:

```text
^[\w\-\+]+$
^[0-9]+$
^'[+-]?[0-9]+'$
```

The first component is the verbatim anchor name.
For later components, bare digits are sequence indices, single-quoted numbers
are string mapping keys, and other matches are ordinary string mapping keys.
Check digit-only components before the overlapping ordinary-name pattern.
Sequence indices must match `0` or `[1-9][0-9]*`, without leading zeros.
Reject `00`, `01`, and `042` instead of treating them as mapping keys.
Numeric string keys require quotes: `*foo.'42'.bar` selects key `"42"`.
`'042'` selects the distinct string key `"042"`, without numeric conversion.
Actual integer mapping keys remain unsupported.
Bare indices cannot select mapping keys, and quoted digits cannot index
sequences.
Quoted words, fractions, exponents, and double-quoted components are invalid.
Quoted numeric keys allow an optional sign and preserve leading zeros.
Unquoted `-42` and `+42` are sequence-only and fail on mappings.
Intermediate aliases are followed, and merged mappings preserve normal key
precedence, including the first mapping's priority in a merge sequence.
Terminal null and false values count as found.

Empty or invalid segments, missing keys, scalar traversal, invalid indices,
and cycles are errors identifying the full alias and failing segment.
The base anchor is selected by the normal source precedence before traversal.
A missing path never falls through to a lower-priority source.
Dots always separate segments when enabled, including when an exact dotted
anchor name exists.
The default `path: false` preserves literal dotted anchor names.
Aliases without dots bypass path validation even when path mode is enabled.
Document and stream root paths require `relative: true`, described below.

`path: true` enables stream retention unless `stream: false` is explicit.
The built-in and reference parsers accept dotted aliases.

## Go API

The implementation is included in the core module and named registry.
No registration or optional module is required.

```go
import (
    "go.yaml.in/yaml/v4"
    "go.yaml.in/yaml/v4/plugin/aliasdata"
)

plugin, err := aliasdata.New(
    aliasdata.WithData(map[string]any{
        "defaults": map[string]any{"color": "blue", "size": 3},
    }),
    aliasdata.WithStream(false),
)
if err != nil {
    return err
}
var value map[string]any
err = yaml.Load([]byte("<<: *defaults\nsize: 5\n"), &value,
    yaml.WithPlugin(plugin))
```

Other options are `WithFile`, `WithEnv`, `WithPath`, `WithRelative`, and
`WithDisable`, and `WithPathFail`.
Use `aliasdata.WithPath(true)` for dotted paths.
`New()` explicitly selects stream mode.
`WithPath(true)` enables stream retention by default, including plain aliases.
`WithStream(false)` explicitly selects document scope, regardless of option
order.
With only source options, use `WithStream(true)` to enable stream retention.
`yaml.WithNamedPlugin("alias-data")` does the same.
`NewFromYAML` accepts the implementation settings directly.
Multiple explicit Alias-Data plugins are an error.

Values are converted to node graphs and decoded through normal go-yaml
construction, including structs, custom unmarshaling, and merge keys.
The policy does not inject Go objects directly or preserve their identity.
Supplied node graphs are copied for each stream.
Normal alias expansion limits and recursive-alias errors remain active.

## Custom policies

Implement `yaml.AliasDataPlugin` to create a fresh `yaml.AliasDataContext`
for each stream, and pass it to `yaml.WithPlugin`.
Named implementations use `yaml.RegisterPlugin` with API `alias-data`.
The context owns all anchor storage and lookup, including local definitions.
Custom policies receive the complete alias name, including dots.
Path traversal belongs to the built-in policy and does not change the callback
contract.

The host supplies `yaml.AliasDataServices` with `NewNode`, `LoadFile`, and
`Environment` functions for operation-local conversion and snapshots.
`NewNode` returns a resolved data node and copies supplied node graphs.

Each document calls `BeginDocument`, then `DefineAnchor` and `ResolveAlias`
in input order, followed by `EndDocument` after successful composition.
Collection anchors are defined before their children are composed.
Policies may retain the live node pointer but must not mutate it.
They return data nodes, a found boolean, and an optional error.
External targets must have resolved tags; locally defined targets are resolved
by the host after composition.
A null value is a null scalar node, not a nil pointer.

Contexts must not retain open resources; there is no teardown callback.
Factories must allow concurrent context creation.
Callback errors preserve their cause through go-yaml load errors.

## CLI

```bash
go-yaml --plugin=alias-data -j stream.yaml
go-yaml --plugin=alias-data=disable -j input.yaml
go-yaml --config=options.yaml -y input.yaml
make cli PLUGIN=alias-data
make cli CONFIG=options.yaml
```

Normal JSON, YAML, and composed-node loading support Alias-Data.
Explicit policies are rejected in token/event output, preserving output,
legacy loading modes, and precomposed node input.
`yaml.Node.Load` also rejects explicit Alias-Data options; a node graph has
already passed composition, so its anchor policy cannot be applied again.
Those paths either bypass composition or preserve alias spellings instead of
materializing external values.
Default invocations keep the ordinary behavior of each mode.

Alias-Data is an in-process policy API with no shared-library installation.

## Relative aliases

Enable `relative: true` or `aliasdata.WithRelative(true)` for relative aliases.
These select related data, including siblings and ancestors, using positions
within the current document or stream.
This option is independent of `path` and does not enable named-anchor
retention across documents.
It also enables document and stream root aliases.

```yaml
first: *.later
later: 42
nested:
  local: value
  sibling: *.local
  outer: *^.later
  snapshot: *^
```

`*.foo` selects from the containing collection.
Each caret steps one collection outward, counting both mappings and sequences:
`*^^.0.foo` steps outward twice, selects index zero, then key `foo`.
Document wrappers do not count as collections.
Paths use the same segment rules as dotted anchor paths and resolve against
completed document data, including forward references.
Missing targets, invalid paths, excessive ancestor depth, and cyclic relative
references are errors.

Bare `*.` snapshots the containing collection; bare `*^`, `*^^`, and so on
snapshot ancestors.
Snapshots copy completed mapping pairs and sequence entries at that position,
excluding unfinished children.
Captured references still resolve in their original document context, including
references to later values, but later collection entries are not added.
In the example, `snapshot` contains `first: 42` and `later: 42`, without `nested`.

When relative mode is disabled, ordinary literal alias lookup remains unchanged.
Disabling aliases also disables relative aliases.

### Sequences and sibling offsets

Unsigned sequence indices are absolute and zero-based: `*.1` selects the
second entry of the containing sequence.
A signed first segment selects relative to the current entry: `*.-1` selects
the previous sibling, and `*.+2` selects the sibling two entries ahead.
Negative offsets do not count from the end of a sequence.
Forward references work with both absolute indices and relative offsets.

```yaml
# Input with relative: true
- {items: [red, blue]}
- *.-1.items.1
- *.+2.items.0
- middle
- {items: [green, gold]}
```

The result is:

```yaml
- {items: [red, blue]}
- blue
- green
- middle
- {items: [green, gold]}
```

Paths can mix mappings and sequences after selecting a sibling.
Only the first segment of a relative sequence path accepts a sibling offset;
subsequent sequence indices remain unsigned and absolute.
Signed numeric segments fail on mappings; quote them to select string keys,
for example `*.'-1'`.
Named-anchor paths retain their existing rules.

Ancestor sequences also support indices and offsets:

```yaml
- first
- {items: [red, blue]}
- - - *^^.1.items.0
    - *^^.-1.items.1
```

Here `*^^` selects the outermost sequence.
The absolute index `1` selects its second entry, while offset `-1` selects the
entry preceding the outermost entry containing the alias.
The innermost sequence becomes `[red, blue]`.

Out-of-range offsets are errors.
Leading zeros such as `+01` and `-01` are invalid.
Offsets `+0` and `-0` select the current entry and trigger cycle detection when
they refer back to the alias itself.
Bare collection snapshots also work in sequences: `[1, 2, *.]` becomes
`[1, 2, [1, 2]]`.

### Failed paths

`pathfail` controls failures in both named-anchor and relative paths:

```yaml
plugin:
  alias-data:
    relative: true
    pathfail: string
```

The default `error` mode reports a load error.
Mode `nil` produces YAML null; mode `string` produces the full alias spelling,
including the leading `*`.
For example, `foo: *.missing` produces `foo: null` with `nil`, and
`foo: '*.missing'` with `string`.
Use `nil`, not YAML `null`, as the setting value.
In Go, use `aliasdata.WithPathFail(aliasdata.PathFailNil)`;
`PathFailError` and `PathFailString` select the other modes.

The policy covers invalid segments, missing keys or path base anchors,
wrong container types, scalar traversal, index and offset bounds, and
unavailable ancestors.
Cycles, malformed merge sources, invalid YAML, resource limits, invalid
configuration, and plain unknown anchors always remain errors.
A reference uses the resolved fallback of any reference it depends on.
Successful null and false lookups do not trigger fallback.

Quoted numeric keys select string keys only:

```yaml
'123': found
nested:
  inner:
    value: *^^.'123'
```

With `relative: true`, `value` becomes `found`.
An integer mapping key `123` is distinct and cannot be selected by this path.
Quoted numeric keys fail on sequences, just as unquoted indices and offsets
fail on mappings.

### Document and stream roots

With `relative: true`, `*/foo.bar` selects a path from the completed current
root, including forward references.
For sequence roots, `*/0.foo` selects the first entry and then key `foo`.
Bare `*/` references the completed root, not a snapshot.
Embedding that root inside itself is a cycle error in every `pathfail` mode.

`*//` returns a sequence of previously completed document roots.
It excludes the current and future documents and returns `[]` in the first
document.
`*//2.foo.bar` selects the third completed document, then follows its path.
`*//-1.foo` selects the most recent document, then key `foo`.
Negative indices count backward from the end of completed history.

```yaml
---
foo: {bar: 42}
---
previous: *//0.foo.bar
recent: *//-1.foo.bar
local: */later
later: 7
```

The second document contains `previous: 42`, `recent: 42`, and `local: 7`.
A history sequence retains the same entries when later documents load.
Each parsed document counts, including explicit empty documents as null.
Each loader starts with independent history.
History works with `stream: false`; that setting controls named anchors only.
Enabling relative aliases retains prior document roots for the loader's lifetime.

Stream selectors accept `0`, positive decimal indices without leading zeros,
and negative indices such as `-1`.
Reject `+1`, `-0`, leading zeros, quoted selectors, and integer overflow.
Only the initial stream selector supports negative indexing.
Remaining segments follow the existing mapping and sequence path rules;
document-root sequence indices are unsigned absolute indices.
Paths immediately follow the slash prefix: `*/foo` and `*//0.foo` are valid,
while `*/.foo`, `*//.0`, and `*///foo` are invalid.

Invalid selectors, unavailable documents, and other path lookup failures use
`pathfail: error`, `nil`, or `string` as configured.
Cycles and structural errors remain fatal.
With relative mode disabled, slash-prefixed names retain ordinary alias behavior.
