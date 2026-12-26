# Node-End Plugin

The node-end plugin records where each node of a loaded document ends in the
source.
A `yaml.Node` holds where the node starts, in `Line` and `Column`.
With the end position, a diff tool, a linter, or a language server can point
at the whole extent of a node.

## Basic Usage

```go
import (
    "go.yaml.in/yaml/v4"
    "go.yaml.in/yaml/v4/plugin/nodeend"
)

ends := nodeend.New()
var doc yaml.Node
if err := yaml.Load(data, &doc, yaml.WithPlugin(ends)); err != nil {
    return err
}
root := doc.Content[0]
line, column, ok := ends.End(root)
```

`End` returns the position just past the last character of the node.
The line and the column are counted as `Node.Line` and `Node.Column` are.
`ok` is false for a node that the plugin did not record.

## End Positions

| Node | Ends |
|---|---|
| Plain scalar, alias | Past its last character |
| Quoted scalar | Past its closing quote |
| Block scalar | Past the last character of its last content line, or past its header when it has none |
| Flow sequence or mapping | Past its closing `]` or `}` |
| Block sequence or mapping | Where its last child ends |

For this document:

```yaml
name: go-yaml
tags:
  - a
  - bb
```

| Node | Start | End |
|---|---|---|
| Root mapping | 1:1 | 4:7 |
| `go-yaml` | 1:7 | 1:14 |
| `tags` sequence | 3:3 | 4:7 |
| `bb` | 4:5 | 4:7 |

## Limits

- A value that is left out, as in `key:` with nothing after it, has no text.
  It ends where it starts, and a block collection ends at the last child
  that has text.
- A document node and a stream node are not recorded.
  The content node of a document has the extent of the document's content.
- Positions are recorded by node pointer.
  A node that is copied when it is loaded, such as a `yaml.Node` field of a
  struct, is not found; its children are.
- Nodes composed without source text, as in `Node.Dump` round trips, are not
  recorded.
- The plugin holds a reference to every node it records.
  Use one plugin value for the documents of one load, and drop it with them.
- A plugin value is not safe for concurrent use.

## Custom Storage

Implement `yaml.NodeEndPlugin` to store the positions in your own structure:

```go
type spans struct {
    end map[*yaml.Node][2]int
}

func (s *spans) NodeEnd(node *yaml.Node, line, column int) {
    s.end[node] = [2]int{line, column}
}

err := yaml.Load(data, &doc, yaml.WithPlugin(&spans{end: map[*yaml.Node][2]int{}}))
```

`NodeEnd` is called once for each node when its end is known, so for a node
before the collection that holds it.
The node is still being composed at that point: its tag and comments can
change after the call.
Only one node-end plugin can be registered for a load.
