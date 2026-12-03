// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package libyaml

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type relativeReference struct {
	root     bool
	base     *Node
	parts    []string
	err      error
	state    int
	sibling  bool
	position int
	offset   int
}

func (p *anchorPolicy) relative(n *Node) bool {
	name := n.Value
	if strings.HasPrefix(name, "/") {
		return p.rootReference(n)
	}
	if !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "^") {
		if !p.sources.Path || !strings.Contains(name, ".") || len(p.pending) == 0 {
			return false
		}
		parts := strings.Split(name, ".")
		for _, source := range []map[string]*Node{p.current, p.sources.Data, p.sources.File, p.sources.Env, p.prior} {
			if base, ok := source[parts[0]]; ok {
				p.pending[n] = &relativeReference{base: base, parts: parts[1:], err: validateAliasPath(name, parts)}
				return true
			}
		}
		return false
	}
	if p.pending == nil {
		p.pending = map[*Node]*relativeReference{}
	}
	r := &relativeReference{}
	p.pending[n] = r
	depth := 0
	suffix := name
	if name[0] == '.' {
		suffix = name[1:]
	} else {
		for len(suffix) > 0 && suffix[0] == '^' {
			depth++
			suffix = suffix[1:]
		}
		if suffix != "" {
			if suffix[0] != '.' {
				r.err = aliasPathError(name, name, "invalid ancestor alias")
				return true
			}
			suffix = suffix[1:]
			if suffix == "" {
				r.err = aliasPathError(name, "", "empty path segment")
				return true
			}
		}
	}
	index := len(p.parents) - 1 - depth
	if index < 0 {
		r.err = aliasPathError(name, name, "exceeds available ancestor depth")
		return true
	}
	r.base = p.parents[index]
	if suffix != "" {
		r.parts = strings.Split(suffix, ".")
		r.err = validateAliasPath(name, append([]string{"relative"}, r.parts...))
		first := r.parts[0]
		if r.err == nil && r.base.Kind == SequenceNode && len(first) > 1 &&
			(first[0] == '+' || first[0] == '-') && aliasPathDigits.MatchString(first[1:]) {
			r.sibling = true
			// The active child is appended only after composition returns.
			r.position = len(r.base.Content)
			if len(first) > 2 && first[1] == '0' {
				r.err = aliasPathError(name, first, "sibling offset must not have leading zeros")
			} else {
				var err error
				r.offset, err = strconv.Atoi(first)
				if err != nil {
					r.err = aliasPathError(name, first, "sibling offset out of range")
				}
			}
		}
	} else {
		r.base = p.snapshot(r.base, map[*Node]*Node{})
	}
	return true
}

func (p *anchorPolicy) snapshot(n *Node, copies map[*Node]*Node) *Node {
	if n == nil {
		return nil
	}
	if c := copies[n]; c != nil {
		return c
	}
	c := *n
	copies[n] = &c
	c.Content = nil
	NewResolver(nil).Resolve(&c)
	count := len(n.Content)
	if n.Kind == MappingNode {
		count -= count % 2
	}
	for _, child := range n.Content[:count] {
		c.Content = append(c.Content, p.snapshot(child, copies))
	}
	if r := p.pending[n]; r != nil {
		copied := *r
		copied.state = 0
		p.pending[&c] = &copied
	} else {
		c.Alias = p.snapshot(n.Alias, copies)
	}
	return &c
}

func (p *anchorPolicy) resolveRelative(n *Node) (err error) {
	r := p.pending[n]
	if r == nil || r.state == 2 {
		return nil
	}
	if r.state == 1 {
		return fmt.Errorf("cyclic relative alias %q", n.Value)
	}
	r.state = 1
	defer func() {
		if err != nil {
			// A dependency reports its own failures before control returns here.
			if replacement := p.pathFallback(n.Value, err); replacement != nil {
				n.Alias = replacement
				r.state = 2
				err = nil
			}
		}
	}()
	if r.err != nil {
		return r.err
	}
	node := r.base
	if r.root {
		node = p.document.Content[0]
	}
	parts := r.parts
	if r.sibling {
		// Check bounds before addition to avoid integer overflow.
		if r.offset < -r.position || r.offset >= len(node.Content)-r.position {
			return aliasPathError(n.Value, parts[0], "sibling offset out of range")
		}
		node = node.Content[r.position+r.offset]
		parts = parts[1:]
	}
	for _, part := range parts {
		var err error
		node, err = walkAliasPathWithResolver(n.Value, node, []string{part}, p.resolveRelative)
		if err != nil {
			return err
		}
	}
	n.Alias = node
	r.state = 2
	return nil
}

// Validate completed targets separately from binding. A collection may be
// traversed while another reference to it is still awaiting completion.
func checkRelativeCycles(n *Node, active, done map[*Node]bool) error {
	if n == nil || done[n] {
		return nil
	}
	if active[n] {
		return errors.New("cyclic relative alias graph")
	}
	active[n] = true
	if err := checkRelativeCycles(n.Alias, active, done); err != nil {
		return err
	}
	for _, child := range n.Content {
		if err := checkRelativeCycles(child, active, done); err != nil {
			return err
		}
	}
	delete(active, n)
	done[n] = true
	return nil
}

func (p *anchorPolicy) finishRelatives() error {
	for n := range p.pending {
		if err := p.resolveRelative(n); err != nil {
			return fmt.Errorf("alias-data relative %q at line %d column %d: %w", n.Value, n.Line, n.Column, err)
		}
	}
	done := map[*Node]bool{}
	for n := range p.pending {
		if err := checkRelativeCycles(n, map[*Node]bool{}, done); err != nil {
			return fmt.Errorf("alias-data relative %q at line %d column %d: %w", n.Value, n.Line, n.Column, err)
		}
	}
	p.pending = nil
	return nil
}

// Root references share deferred binding and failure handling with other relative references.
func (p *anchorPolicy) rootReference(n *Node) bool {
	if p.pending == nil {
		p.pending = map[*Node]*relativeReference{}
	}
	r := &relativeReference{}
	p.pending[n] = r
	name := n.Value
	if !strings.HasPrefix(name, "//") {
		r.root = true
		if suffix := name[1:]; suffix != "" {
			r.parts = strings.Split(suffix, ".")
			r.err = validateAliasPath(name, append([]string{"root"}, r.parts...))
		}
		return true
	}
	// Copy the slice so later documents cannot extend this history view.
	history := &Node{
		Kind: SequenceNode, Tag: seqTag,
		Content: append([]*Node(nil), p.documents...),
	}
	r.base = history
	suffix := name[2:]
	if suffix == "" {
		return true
	}
	parts := strings.Split(suffix, ".")
	selector := parts[0]
	digits := selector
	negative := strings.HasPrefix(selector, "-")
	if negative {
		digits = selector[1:]
	}
	if !aliasPathDigits.MatchString(digits) ||
		(len(digits) > 1 && digits[0] == '0') || (negative && digits == "0") {
		r.err = aliasPathError(name, selector, "invalid document index")
		return true
	}
	index, err := strconv.Atoi(selector)
	if err != nil {
		r.err = aliasPathError(name, selector, "document index out of range")
		return true
	}
	if negative {
		index += len(p.documents)
	}
	if index < 0 || index >= len(p.documents) {
		r.err = aliasPathError(name, selector, "document index out of range")
		return true
	}
	r.base = p.documents[index]
	r.parts = parts[1:]
	r.err = validateAliasPath(name, append([]string{"root"}, r.parts...))
	return true
}
