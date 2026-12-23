// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package libyaml

import (
	"errors"
	"fmt"
	"reflect"
)

// CustomMarshaler returns the value to marshal in place of the given value.
//
// The result may have the type of the given value, which is then marshaled
// without calling the function again.
type CustomMarshaler = func(value any) (any, error)

// CustomUnmarshaler constructs a value from a node.
//
// It receives a pointer to the target value.
// It may construct the value itself, or return a [SubstituteError] to continue
// with a different node or with the concrete value of an interface:
//
//	func(out any, node *yaml.Node) error {
//	    *out.(*Shape) = new(Circle)
//	    return &yaml.SubstituteError{Dereference: true}
//	}
//
// The plugin does not apply to [Node.Decode] calls made by the function.
// Use [Node.Load] and pass the plugin to it instead.
type CustomUnmarshaler = func(out any, node *Node) error

// CustomType holds the functions which marshal and unmarshal a Go type.
// They take precedence over the type's own methods and the built-in behavior.
// Either function may be nil, but not both.
//
// Null nodes, nil pointers and nil interfaces are handled without calling the
// functions. This includes an interface which holds a nil pointer.
// Names of struct fields are not values, so functions for string do not apply
// to them.
// In mappings with merge keys, functions can be called twice for a map key.
type CustomType struct {
	// Type may be an interface type, but not a pointer type.
	// The functions for an interface type are called for values declared with
	// that type, such as struct fields and slice elements.
	// It must not be [Node].
	Type reflect.Type
	// Marshal is not called for inlined struct fields.
	//
	// The result must not hold the value in a field or element of the
	// registered type, since the function would be called for it again.
	// Use a field of type any instead when wrapping an interface.
	Marshal CustomMarshaler
	// Unmarshal is called with the whole enclosing mapping for inlined struct
	// fields.
	Unmarshal CustomUnmarshaler
}

// CustomTypePlugin supplies functions for Go types.
// CustomTypes is called once, when the plugin is passed to WithPlugin.
// The functions must support independent concurrent calls.
type CustomTypePlugin interface {
	CustomTypes() []CustomType
}

// maxCustomDepth limits the nesting of custom functions.
// It matches the default nesting limit for documents, and stops functions which
// keep producing values that they are called for again.
const maxCustomDepth = 10000

// CustomTypeSet holds validated custom types, ready for use by any number of
// operations.
type CustomTypeSet struct {
	marshalers   map[reflect.Type]CustomMarshaler
	unmarshalers map[reflect.Type]CustomUnmarshaler
}

// NewCustomTypeSet validates types. The last function for a type wins.
func NewCustomTypeSet(types []CustomType) (*CustomTypeSet, error) {
	s := &CustomTypeSet{
		marshalers:   make(map[reflect.Type]CustomMarshaler),
		unmarshalers: make(map[reflect.Type]CustomUnmarshaler),
	}
	for _, t := range types {
		switch {
		case t.Type == nil:
			return nil, errors.New("yaml: custom-type: type must not be nil")
		case t.Type.Kind() == reflect.Pointer:
			return nil, fmt.Errorf("yaml: custom-type: use %s instead of the pointer type %s", t.Type.Elem(), t.Type)
		case t.Type == nodeType:
			return nil, errors.New("yaml: custom-type: Node is not supported")
		case t.Marshal == nil && t.Unmarshal == nil:
			return nil, fmt.Errorf("yaml: custom-type: no function for %s", t.Type)
		}
		if t.Marshal != nil {
			s.marshalers[t.Type] = t.Marshal
		}
		if t.Unmarshal != nil {
			s.unmarshalers[t.Type] = t.Unmarshal
		}
	}
	return s, nil
}

// AddCustomTypes registers the functions of s, replacing earlier ones.
// The maps of the first set are shared, and copied when there is another one.
func (o *Options) AddCustomTypes(s *CustomTypeSet) {
	if o.CustomMarshalers == nil && o.CustomUnmarshalers == nil {
		o.CustomMarshalers = s.marshalers
		o.CustomUnmarshalers = s.unmarshalers
		return
	}
	if !o.ownCustomTypes {
		o.ownCustomTypes = true
		marshalers, unmarshalers := o.CustomMarshalers, o.CustomUnmarshalers
		o.CustomMarshalers = make(map[reflect.Type]CustomMarshaler)
		o.CustomUnmarshalers = make(map[reflect.Type]CustomUnmarshaler)
		o.AddCustomTypes(&CustomTypeSet{marshalers, unmarshalers})
	}
	for t, fn := range s.marshalers {
		o.CustomMarshalers[t] = fn
	}
	for t, fn := range s.unmarshalers {
		o.CustomUnmarshalers[t] = fn
	}
}

// apply returns the node and target which replace n and out.
func (e *SubstituteError) apply(n *Node, out reflect.Value) (*Node, reflect.Value, error) {
	switch {
	case e == nil:
		return nil, out, errors.New("nil SubstituteError")
	case e.Dereference:
		if out.Kind() != reflect.Interface || out.Elem().Kind() != reflect.Pointer || out.Elem().IsNil() {
			return nil, out, errors.New("SubstituteError.Dereference needs an interface holding a non-nil pointer")
		}
		out = out.Elem()
	case !e.Once:
		// Construction would call the same unmarshaler again, forever.
		return nil, out, errors.New("SubstituteError needs Once or Dereference")
	}
	if e.Node != nil {
		position := n
		n = e.Node
		if n.Line == 0 && n.Kind != AliasNode && !n.IsZero() {
			// Report errors at the position of the node which was replaced.
			node := *n
			node.Line, node.Column = position.Line, position.Column
			n = &node
		}
	}
	// Entering a document would reset the state of the current one.
	if n.Kind == DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	} else if n.Kind == AliasNode && n.Alias != nil &&
		n.Alias.Kind == DocumentNode && len(n.Alias.Content) == 1 {
		alias := *n
		alias.Alias = n.Alias.Content[0]
		n = &alias
	}
	if n.Kind == DocumentNode || n.Kind == AliasNode && n.Alias == nil ||
		n.Kind == MappingNode && len(n.Content)%2 != 0 {
		return nil, out, errors.New("SubstituteError has an invalid node")
	}
	return n, out, nil
}

// isNull reports whether n is null, or an alias of null.
func isNull(n *Node) bool {
	if n.Kind == AliasNode {
		n = n.Alias
	}
	return n.IsZero() || n.Kind == ScalarNode && n.ShortTag() == nullTag
}
