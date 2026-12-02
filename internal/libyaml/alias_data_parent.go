// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package libyaml

import (
	"fmt"
	"strconv"
	"strings"
)

type parentReference struct {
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
	if !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "^") {
		if !p.sources.Path || !strings.Contains(name, ".") || len(p.pending) == 0 {
			return false
		}
		parts := strings.Split(name, ".")
		for _, source := range []map[string]*Node{p.current, p.sources.Data, p.sources.File, p.sources.Env, p.prior} {
			if base, ok := source[parts[0]]; ok {
				p.pending[n] = &parentReference{base: base, parts: parts[1:], err: validateAliasPath(name, parts)}
				return true
			}
		}
		return false
	}
	if p.pending == nil {
		p.pending = map[*Node]*parentReference{}
	}
	r := &parentReference{}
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

func (p *anchorPolicy) resolveParent(n *Node) (err error) {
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
		if err := p.prepareParent(node, map[*Node]bool{}); err != nil {
			return err
		}
		var err error
		node, err = walkAliasPath(n.Value, node, []string{part})
		if err != nil {
			return err
		}
	}
	if err := p.completeParent(node, map[*Node]bool{}); err != nil {
		return err
	}
	n.Alias = node
	r.state = 2
	return nil
}

// Resolve alias edges and merge sources needed to select a path segment.
func (p *anchorPolicy) prepareParent(n *Node, seen map[*Node]bool) error {
	if n == nil || seen[n] {
		return nil
	}
	seen[n] = true
	if err := p.resolveParent(n); err != nil {
		return err
	}
	if n.Kind == AliasNode {
		return p.prepareParent(n.Alias, seen)
	}
	if n.Kind == MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if err := p.prepareParent(n.Content[i], seen); err != nil {
				return err
			}
			if n.Content[i].Value == "<<" {
				if err := p.completeParent(n.Content[i+1], seen); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (p *anchorPolicy) completeParent(n *Node, seen map[*Node]bool) error {
	if n == nil || seen[n] {
		return nil
	}
	seen[n] = true
	if err := p.resolveParent(n); err != nil {
		return err
	}
	if err := p.completeParent(n.Alias, seen); err != nil {
		return err
	}
	for _, child := range n.Content {
		if err := p.completeParent(child, seen); err != nil {
			return err
		}
	}
	return nil
}

func (p *anchorPolicy) finishParents() error {
	for n := range p.pending {
		if err := p.resolveParent(n); err != nil {
			return fmt.Errorf("alias-data parent %q at line %d column %d: %w", n.Value, n.Line, n.Column, err)
		}
	}
	p.pending = nil
	return nil
}
