// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Package nodeend records where each node of a loaded document ends.
//
// A [yaml.Node] holds where the node starts, in Line and Column.
// This plugin records the position just past the last character of each
// node, so that the two bound the whole extent of the node in the source.
//
// # Usage
//
//	import (
//	    "go.yaml.in/yaml/v4"
//	    "go.yaml.in/yaml/v4/plugin/nodeend"
//	)
//
//	ends := nodeend.New()
//	var doc yaml.Node
//	if err := yaml.Load(data, &doc, yaml.WithPlugin(ends)); err != nil {
//	    return err
//	}
//	line, column, ok := ends.End(doc.Content[0])
//
// # End positions
//
// A scalar or an alias ends past its last character, and a quoted scalar
// past its closing quote.
// A block scalar ends past the last character of its last content line, or
// past its header when it has no content line.
// A flow collection ends past its closing bracket or brace.
// A block collection ends where the text of its last child ends: a value
// that is left out has no text, and ends where it starts.
// A document node is not recorded: its content node has the extent of the
// content of the document.
//
// # Third-Party Plugins
//
// You can implement [yaml.NodeEndPlugin] directly instead of using this
// package, to store the positions in your own structure:
//
//	type Ends struct{ ... }
//	func (e *Ends) NodeEnd(node *yaml.Node, line, column int) { ... }
//	yaml.Load(data, &doc, yaml.WithPlugin(&Ends{}))
//
// [yaml.Node]: https://pkg.go.dev/go.yaml.in/yaml/v4#Node
// [yaml.NodeEndPlugin]: https://pkg.go.dev/go.yaml.in/yaml/v4#NodeEndPlugin
package nodeend

import "go.yaml.in/yaml/v4/internal/libyaml"

// Node is an alias for the node type the positions are recorded for.
// See [yaml.Node] for field documentation.
//
// [yaml.Node]: https://pkg.go.dev/go.yaml.in/yaml/v4#Node
type Node = libyaml.Node

type position struct{ line, column int }

// Plugin records the end position of each node that is composed while it is
// registered.
// It holds a reference to every node it records, so a Plugin should live no
// longer than the documents it was used to load.
// A Plugin is not safe for concurrent use.
type Plugin struct {
	ends map[*Node]position
}

// New creates a Plugin with no positions recorded.
func New() *Plugin {
	return &Plugin{ends: map[*Node]position{}}
}

// NodeEnd implements the node-end plugin API.
func (p *Plugin) NodeEnd(node *Node, line, column int) {
	p.ends[node] = position{line: line, column: column}
}

// End returns the position just past the last character of node, counted as
// the Line and Column of the node are.
// ok is false for a node that p did not record: a document node, a copy of
// a node, or a node that was not composed from YAML text while p was
// registered.
func (p *Plugin) End(node *Node) (line, column int, ok bool) {
	end, ok := p.ends[node]
	return end.line, end.column, ok
}
