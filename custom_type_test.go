// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/internal/testutil/assert"
	"go.yaml.in/yaml/v4/plugin/customtype"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

func withMarshaler(typ reflect.Type, fn yaml.CustomMarshaler) yaml.Option {
	return yaml.WithPlugin(customtype.New(customtype.WithMarshaler(typ, fn)))
}

func withUnmarshaler(typ reflect.Type, fn yaml.CustomUnmarshaler) yaml.Option {
	return yaml.WithPlugin(customtype.New(customtype.WithUnmarshaler(typ, fn)))
}

// shape is an interface whose concrete type is selected by a "type" key.
type shape interface{ Kind() string }

type circle struct {
	Radius int
	Label  string `yaml:",omitempty"`
}

func (*circle) Kind() string { return "circle" }

// square has its own methods, which run after the type is selected.
type square struct{ side int }

func (*square) Kind() string { return "square" }

func (s *square) UnmarshalYAML(n *yaml.Node) error {
	var v struct{ Side int }
	if err := n.Decode(&v); err != nil {
		return err
	}
	s.side = v.Side
	return nil
}

func (s *square) MarshalYAML() (any, error) {
	return map[string]int{"side": s.side}, nil
}

// group nests the interface in itself.
type group struct{ Members []shape }

func (*group) Kind() string { return "group" }

// named accepts only scalars, through [encoding.TextUnmarshaler].
type named struct{ name string }

func (*named) Kind() string { return "named" }

func (n *named) UnmarshalText(b []byte) error {
	n.name = string(b)
	return nil
}

var shapeType = reflect.TypeOf((*shape)(nil)).Elem()

type taggedShape struct {
	Type   string
	Config any
}

// withShapes loads and dumps shapes as {type: ..., config: ...}.
func withShapes() yaml.Option {
	return yaml.Options(
		withUnmarshaler(shapeType, func(out any, n *yaml.Node) error {
			var tagged struct {
				Type   string
				Config yaml.Node
			}
			if err := n.Load(&tagged); err != nil {
				return err
			}
			target := out.(*shape)
			switch tagged.Type {
			case "circle":
				*target = new(circle)
			case "square":
				*target = new(square)
			case "group":
				*target = new(group)
			case "named":
				*target = new(named)
			default:
				return fmt.Errorf("unknown shape %q", tagged.Type)
			}
			return &yaml.SubstituteError{Node: &tagged.Config, Dereference: true}
		}),
		withMarshaler(shapeType, func(v any) (any, error) {
			return taggedShape{v.(shape).Kind(), v}, nil
		}),
	)
}

func TestCustomType_DiscriminatedInterface(t *testing.T) {
	type drawing struct {
		Main   shape
		List   []shape
		ByName map[string]shape
		None   shape
	}
	const input = `main:
  type: circle
  config:
    radius: 1
list:
- type: square
  config:
    side: 2
- type: group
  config:
    members:
    - type: circle
      config:
        radius: 3
        label: inner
    - type: square
      config:
        side: 4
byname:
  a:
    type: named
    config: some text
none: null
`
	want := drawing{
		Main: &circle{Radius: 1},
		List: []shape{
			&square{2},
			&group{[]shape{&circle{3, "inner"}, &square{4}}},
		},
		ByName: map[string]shape{"a": &named{"some text"}},
	}

	var got drawing
	assert.NoError(t, yaml.Load([]byte(input), &got, withShapes()))
	assert.DeepEqual(t, want, got)

	// named has no exported fields, and no marshaling method.
	got.ByName = nil
	out, err := yaml.Dump(got, withShapes())
	assert.NoError(t, err)
	var again drawing
	assert.NoError(t, yaml.Load(out, &again, withShapes()))
	want.ByName = map[string]shape{}
	assert.DeepEqual(t, want, again)
}

func TestCustomType_InterfaceAsRootValue(t *testing.T) {
	var got shape
	input := []byte("type: circle\nconfig: {radius: 5}\n")
	assert.NoError(t, yaml.Load(input, &got, withShapes()))
	assert.DeepEqual(t, shape(&circle{Radius: 5}), got)

	var node yaml.Node
	assert.NoError(t, yaml.Load(input, &node))
	got = nil
	assert.NoError(t, node.Load(&got, withShapes()))
	assert.DeepEqual(t, shape(&circle{Radius: 5}), got)
}

func TestCustomType_AliasesAndMerges(t *testing.T) {
	const input = `
base: &base {type: circle, config: &config {radius: 1, label: base}}
list:
- *base
- type: circle
  config: *config
- type: circle
  config: {<<: *config, radius: 2}
- {<<: *base, config: {radius: 3}}
`
	var got struct {
		Base shape
		List []shape
	}
	assert.NoError(t, yaml.Load([]byte(input), &got, withShapes()))
	assert.DeepEqual(t, []shape{
		&circle{1, "base"},
		&circle{1, "base"},
		&circle{2, "base"},
		&circle{Radius: 3},
	}, got.List)
}

func TestCustomType_OptionIsReusable(t *testing.T) {
	opt := withShapes()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var got []shape
			in := fmt.Sprintf("[{type: circle, config: {radius: %d}}]", i)
			if err := yaml.Load([]byte(in), &got, opt); err != nil {
				t.Error(err)
				return
			}
			if r := got[0].(*circle).Radius; r != i {
				t.Errorf("got radius %d, want %d", r, i)
			}
			if _, err := yaml.Dump(got, opt); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
}

func TestCustomType_LoadErrors(t *testing.T) {
	var got []shape
	err := yaml.Load([]byte(`
- {type: circle, config: {radius: x}}
- {type: hexagon}
- {type: named, config: {name: x}}
- [not, a, mapping]
- {type: circle, config: {radius: 7}}
`), &got, withShapes())
	var loadErrs *yaml.LoadErrors
	if !errors.As(err, &loadErrs) {
		t.Fatalf("got %T (%v), want *yaml.LoadErrors", err, err)
	}
	assert.Equal(t, 4, len(loadErrs.Errors))
	for i, want := range []string{
		"cannot construct !!str",
		`unknown shape "hexagon"`,
		"(TextUnmarshaler)",
		"cannot construct !!seq",
	} {
		assert.Equal(t, i+2, loadErrs.Errors[i].Mark.Line)
		if msg := loadErrs.Errors[i].Error(); !strings.Contains(msg, want) {
			t.Errorf("error %d is %q, want it to contain %q", i, msg, want)
		}
	}
	// The remaining elements are still constructed.
	assert.DeepEqual(t, shape(&circle{Radius: 7}), got[len(got)-1])
}

func TestCustomType_LoadErrorCause(t *testing.T) {
	cause := errors.New("cause")
	var got struct{ A circle }
	err := yaml.Load([]byte("a: {}"), &got, withUnmarshaler(
		reflect.TypeOf(circle{}), func(any, *yaml.Node) error { return cause }))
	if !errors.Is(err, cause) {
		t.Fatalf("got %v, want it to wrap the cause", err)
	}
}

type config struct {
	A, B string
	Sub  *config
}

// withDefaults fills in the keys missing from each config.
func withDefaults(t *testing.T, defaults string, calls *int) yaml.Option {
	t.Helper()
	var doc yaml.Node
	assert.NoError(t, yaml.Load([]byte(defaults), &doc))
	return withUnmarshaler(reflect.TypeOf(config{}),
		func(_ any, n *yaml.Node) error {
			*calls++
			merged := *n
			merged.Content = append([]*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!merge", Value: "<<"},
				{Kind: yaml.AliasNode, Alias: doc.Content[0], Value: "defaults"},
			}, n.Content...)
			return &yaml.SubstituteError{Node: &merged, Once: true}
		})
}

func TestCustomType_SubstituteOnce(t *testing.T) {
	calls := 0
	opt := withDefaults(t, "{a: default a, b: default b}", &calls)
	var got []config
	assert.NoError(t, yaml.Load([]byte(`
- {}
- {a: x, sub: {b: y}}
`), &got, opt))
	assert.DeepEqual(t, []config{
		{A: "default a", B: "default b"},
		{A: "x", B: "default b", Sub: &config{A: "default a", B: "y"}},
	}, got)
	assert.Equal(t, 3, calls)
}

// Once applies while a value is constructed, not for the life of the loader.
func TestCustomType_SubstituteOnceForEachLoad(t *testing.T) {
	calls := 0
	opt := withDefaults(t, "{a: default a}", &calls)
	loader, err := yaml.NewLoader(strings.NewReader("{b: x}\n---\n{b: y}\n"), opt)
	assert.NoError(t, err)
	var got config
	for _, b := range []string{"x", "y"} {
		got = config{}
		assert.NoError(t, loader.Load(&got))
		assert.DeepEqual(t, config{A: "default a", B: b}, got)
	}
	assert.Equal(t, 2, calls)
}

// Pointers to distinct zero-size values may be equal.
func TestCustomType_SubstituteOnceZeroSize(t *testing.T) {
	type empty struct{}
	calls := 0
	var got []*empty
	assert.NoError(t, yaml.Load([]byte("[{}, {}, {}]"), &got,
		withUnmarshaler(reflect.TypeOf(empty{}),
			func(any, *yaml.Node) error {
				calls++
				return &yaml.SubstituteError{Once: true}
			})))
	assert.Equal(t, 3, calls)
}

func TestCustomType_SubstituteNodeKinds(t *testing.T) {
	var doc yaml.Node
	assert.NoError(t, yaml.Load([]byte("{side: 9}"), &doc))
	null := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	for _, tc := range []struct {
		name string
		node *yaml.Node
		want int
	}{
		{"current", nil, 1},
		{"mapping", doc.Content[0], 9},
		{"document", &doc, 9},
		{"alias of document", &yaml.Node{Kind: yaml.AliasNode, Alias: &doc}, 9},
		{"alias", &yaml.Node{Kind: yaml.AliasNode, Alias: doc.Content[0]}, 9},
		{"null", null, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The substituted node must also reach the type's own method.
			var got struct{ S square }
			assert.NoError(t, yaml.Load([]byte("s: {side: 1}"), &got,
				withUnmarshaler(reflect.TypeOf(square{}),
					func(any, *yaml.Node) error {
						return fmt.Errorf("wrapped: %w",
							&yaml.SubstituteError{Node: tc.node, Once: true})
					})))
			assert.Equal(t, tc.want, got.S.side)
		})
	}
}

func TestCustomType_InvalidSubstitute(t *testing.T) {
	load := func(typ reflect.Type, out any, fn yaml.CustomUnmarshaler) error {
		return yaml.Load([]byte("[{}]"), out, withUnmarshaler(typ, fn))
	}
	dereference := &yaml.SubstituteError{Dereference: true}
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{
			"neither Once nor Dereference",
			load(reflect.TypeOf(circle{}), new([]circle), func(any, *yaml.Node) error {
				return &yaml.SubstituteError{}
			}), "SubstituteError needs Once or Dereference",
		},
		{
			"not an interface",
			load(reflect.TypeOf(circle{}), new([]circle), func(any, *yaml.Node) error {
				return dereference
			}), "Dereference needs an interface",
		},
		{
			"nil interface",
			load(shapeType, new([]shape), func(any, *yaml.Node) error {
				return dereference
			}), "Dereference needs an interface",
		},
		{
			"nil pointer",
			load(shapeType, new([]shape), func(out any, _ *yaml.Node) error {
				*out.(*shape) = (*circle)(nil)
				return dereference
			}), "Dereference needs an interface",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err == nil || !strings.Contains(tc.err.Error(), tc.want) {
				t.Fatalf("got error %v, want it to contain %q", tc.err, tc.want)
			}
		})
	}
	assert.Equal(t, "substitute YAML node: node=false dereference=true once=false",
		dereference.Error())
}

func TestCustomType_NullIsNotCustomized(t *testing.T) {
	fail := errors.New("called for null")
	got := struct {
		S shape
		C *circle
	}{&circle{}, &circle{}}
	circleType := reflect.TypeOf(circle{})
	assert.NoError(t, yaml.Load([]byte("{s: null, c: ~}"), &got,
		withUnmarshaler(shapeType, func(any, *yaml.Node) error { return fail }),
		withUnmarshaler(circleType, func(any, *yaml.Node) error { return fail })))
	assert.IsNil(t, got.S)
	assert.IsNil(t, got.C)

	out, err := yaml.Dump([]any{&got.S, got},
		withMarshaler(shapeType, func(any) (any, error) { return nil, fail }),
		withMarshaler(circleType, func(any) (any, error) { return nil, fail }))
	assert.NoError(t, err)
	assert.Equal(t, "- null\n- s: null\n  c: null\n", string(out))
}

func TestCustomType_InlineStruct(t *testing.T) {
	type outer struct {
		Name   string
		Config config `yaml:",inline"`
	}

	const input = "{name: foo, b: x}"
	load := func(opts ...yaml.Option) (got outer) {
		assert.NoError(t, yaml.Load([]byte(input), &got, opts...))
		return got
	}
	calls := 0
	opt := withDefaults(t, "{a: default a}", &calls)
	custom := outer{"foo", config{A: "default a", B: "x"}}
	plain := outer{"foo", config{B: "x"}}

	// Metadata of the same struct must not leak between sets of options.
	assert.DeepEqual(t, plain, load())
	assert.DeepEqual(t, custom, load(opt))
	assert.DeepEqual(t, plain, load())
	assert.Equal(t, 1, calls)

	// Dumping still flattens the inlined struct.
	out, err := yaml.Dump(custom, opt)
	assert.NoError(t, err)
	assert.Equal(t, "name: foo\na: default a\nb: x\nsub: null\n", string(out))
}

// Merged fields must reach every inlined struct that declares them.
func TestCustomType_MergeIntoInlineStructs(t *testing.T) {
	type First struct{ A string }
	type Second struct{ B string }
	type outer struct {
		First  `yaml:",inline"`
		Second `yaml:",inline"`
	}
	calls := 0
	once := func(any, *yaml.Node) error {
		calls++
		return &yaml.SubstituteError{Once: true}
	}
	var got struct{ V outer }
	assert.NoError(t, yaml.Load([]byte("base: &b {a: x, b: y}\nv: {<<: *b}"), &got,
		withUnmarshaler(reflect.TypeOf(First{}), once),
		withUnmarshaler(reflect.TypeOf(Second{}), once)))
	assert.DeepEqual(t, outer{First{"x"}, Second{"y"}}, got.V)
	assert.Equal(t, 2, calls)
}

func TestCustomType_MarshalerPrecedence(t *testing.T) {
	// square has a MarshalYAML method on its pointer.
	s := square{3}
	ps := &s
	opt := withMarshaler(reflect.TypeOf(square{}),
		func(v any) (any, error) { return fmt.Sprintf("square %d", v.(square).side), nil })
	out, err := yaml.Dump([]any{s, ps, &ps, map[string]*square{"k": ps}}, opt)
	assert.NoError(t, err)
	assert.Equal(t, "- square 3\n- square 3\n- square 3\n- k: square 3\n", string(out))
}

func TestCustomType_MarshalerReturnsSameType(t *testing.T) {
	double := func(v any) circle {
		c := v.(circle)
		c.Radius *= 2
		return c
	}
	for name, fn := range map[string]yaml.CustomMarshaler{
		"value":   func(v any) (any, error) { return double(v), nil },
		"pointer": func(v any) (any, error) { c := double(v); return &c, nil },
	} {
		t.Run(name, func(t *testing.T) {
			out, err := yaml.Dump([]circle{{Radius: 1}, {Radius: 2}},
				withMarshaler(reflect.TypeOf(circle{}), fn))
			assert.NoError(t, err)
			assert.Equal(t, "- radius: 2\n- radius: 4\n", string(out))
		})
	}
}

func TestCustomType_MarshalerResults(t *testing.T) {
	circleType := reflect.TypeOf(circle{})
	out, err := yaml.Dump([]circle{{}}, withMarshaler(circleType,
		func(any) (any, error) { return nil, nil }))
	assert.NoError(t, err)
	assert.Equal(t, "- null\n", string(out))

	cause := errors.New("cause")
	var buf bytes.Buffer
	dumper, err := yaml.NewDumper(&buf, withMarshaler(circleType,
		func(any) (any, error) { return nil, cause }))
	assert.NoError(t, err)
	err = dumper.Dump(circle{})
	var dumpErr *yaml.DumpError
	if !errors.As(err, &dumpErr) || !errors.Is(err, cause) {
		t.Fatalf("got %T (%v), want a *yaml.DumpError wrapping the cause", err, err)
	}
	assert.Equal(t, yaml.RepresenterStage, dumpErr.Stage)
}

func TestCustomType_InvalidRegistration(t *testing.T) {
	marshaler := func(v any) (any, error) { return v, nil }
	unmarshaler := func(any, *yaml.Node) error { return nil }
	circleType := reflect.TypeOf(circle{})
	for _, tc := range []struct {
		name string
		opt  yaml.Option
		want string
	}{
		{"marshal nil type", withMarshaler(nil, marshaler), "must not be nil"},
		{"unmarshal nil type", withUnmarshaler(nil, unmarshaler), "must not be nil"},
		{"marshal pointer", withMarshaler(reflect.PointerTo(circleType), marshaler), "instead of the pointer type"},
		{"unmarshal pointer", withUnmarshaler(reflect.PointerTo(circleType), unmarshaler), "instead of the pointer type"},
		{"node", withUnmarshaler(reflect.TypeOf(yaml.Node{}), unmarshaler), "not supported"},
		{"nil marshaler", withMarshaler(circleType, nil), "no function for"},
		{"nil unmarshaler", withUnmarshaler(circleType, nil), "no function for"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := yaml.NewLoader(strings.NewReader(""), tc.opt)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestCustomType_CombinedPlugins(t *testing.T) {
	set := func(label string) yaml.CustomUnmarshaler {
		return func(out any, _ *yaml.Node) error {
			out.(*circle).Label = label
			return nil
		}
	}
	circleType := reflect.TypeOf(circle{})
	var got struct {
		C circle
		S shape
	}
	// Types from every plugin apply, and the last function for a type wins.
	assert.NoError(t, yaml.Load(
		[]byte("{c: {}, s: {type: square, config: {side: 1}}}"), &got,
		withUnmarshaler(circleType, set("first")),
		withShapes(),
		yaml.WithPlugin(
			customtype.New(customtype.WithUnmarshaler(circleType, set("last"))),
			loaderlimits.New()),
		// A marshaler for the type does not replace its unmarshaler.
		withMarshaler(circleType, func(v any) (any, error) { return v, nil }),
		yaml.WithV4Defaults()))
	assert.Equal(t, "last", got.C.Label)
	assert.DeepEqual(t, shape(&square{1}), got.S)
}

// upperPlugin is an independent implementation of the plugin interface.
type upperPlugin struct{}

func (upperPlugin) CustomTypes() []yaml.CustomType {
	return []yaml.CustomType{{
		Type: reflect.TypeOf(""),
		Marshal: func(v any) (any, error) {
			return strings.ToLower(v.(string)), nil
		},
		Unmarshal: func(out any, n *yaml.Node) error {
			*out.(*string) = strings.ToUpper(n.Value)
			return nil
		},
	}}
}

func TestCustomType_ThirdPartyPlugin(t *testing.T) {
	opt := yaml.WithPlugin(upperPlugin{})
	var got []string
	assert.NoError(t, yaml.Load([]byte("[foo, bar]"), &got, opt))
	assert.DeepEqual(t, []string{"FOO", "BAR"}, got)
	out, err := yaml.Dump(got, opt)
	assert.NoError(t, err)
	assert.Equal(t, "- foo\n- bar\n", string(out))
}

// The shape stored by the unmarshaler is kept if there is nothing to load.
func TestCustomType_SubstituteNullInContainers(t *testing.T) {
	const items = "{type: circle}, {type: circle, config: null}, {type: circle, config: {radius: 1}}"
	want := []shape{&circle{}, &circle{}, &circle{Radius: 1}}

	var list []shape
	assert.NoError(t, yaml.Load([]byte("["+items+"]"), &list, withShapes()))
	assert.DeepEqual(t, want, list)

	var array [3]shape
	assert.NoError(t, yaml.Load([]byte("["+items+"]"), &array, withShapes()))
	assert.DeepEqual(t, want, array[:])

	var byName map[string]shape
	assert.NoError(t, yaml.Load(
		[]byte("{a: {type: circle}, b: {type: circle, config: null}}"), &byName, withShapes()))
	assert.DeepEqual(t, map[string]shape{"a": &circle{}, "b": &circle{}}, byName)

	null := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	for _, node := range []*yaml.Node{null, {}, {Kind: yaml.AliasNode, Alias: null}} {
		var circles []circle
		assert.NoError(t, yaml.Load([]byte("[{}, {}]"), &circles, withUnmarshaler(
			reflect.TypeOf(circle{}), func(any, *yaml.Node) error {
				return &yaml.SubstituteError{Node: node, Once: true}
			})))
		assert.Equal(t, 2, len(circles))
	}
}

// Struct field names are not values of type string.
func TestCustomType_StringWithStructs(t *testing.T) {
	type fields struct {
		Name string
		Rest map[string]any `yaml:",inline"`
	}
	opt := yaml.WithPlugin(upperPlugin{})
	for _, input := range []string{
		"{name: foo, other: 1}",
		"{<<: {name: foo}, other: 1}",
	} {
		var got fields
		assert.NoError(t, yaml.Load([]byte(input), &got, opt))
		assert.DeepEqual(t, fields{"FOO", map[string]any{"other": 1}}, got)
	}
	out, err := yaml.Dump(fields{"FOO", map[string]any{"Other": 1}}, opt)
	assert.NoError(t, err)
	assert.Equal(t, "name: foo\nOther: 1\n", string(out))
}

// nilMarshaler has a method which accepts a nil receiver.
type nilMarshaler struct{}

func (n *nilMarshaler) MarshalYAML() (any, error) {
	return map[bool]string{true: "nil", false: "not nil"}[n == nil], nil
}

func TestCustomType_OtherTypesAreUnaffected(t *testing.T) {
	in := []any{(*nilMarshaler)(nil), &nilMarshaler{}, (*circle)(nil), nil}
	want, err := yaml.Dump(in)
	assert.NoError(t, err)
	got, err := yaml.Dump(in, withShapes(), withMarshaler(reflect.TypeOf(circle{}),
		func(v any) (any, error) { return v, nil }))
	assert.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}

func TestCustomType_InlineStructKnownFields(t *testing.T) {
	type inner struct{ X string }
	type outer struct {
		N      string
		Inner  *inner `yaml:",inline"`
		Nested struct{ Y string }
	}
	type withRest struct {
		Inner inner          `yaml:",inline"`
		Rest  map[string]any `yaml:",inline"`
	}
	opts := yaml.Options(yaml.WithKnownFields(), withUnmarshaler(reflect.TypeOf(inner{}),
		func(any, *yaml.Node) error { return &yaml.SubstituteError{Once: true} }))

	var got outer
	assert.NoError(t, yaml.Load([]byte("{n: a, x: b, nested: {y: c}}"), &got, opts))
	assert.Equal(t, "a", got.N)
	assert.Equal(t, "b", got.Inner.X)

	// Unknown fields are reported once, at any level.
	for _, input := range []string{"{n: a, z: b}", "{nested: {z: b}}"} {
		err := yaml.Load([]byte(input), &got, opts)
		var errs *yaml.LoadErrors
		assert.ErrorAs(t, err, &errs)
		assert.Equal(t, 1, len(errs.Errors))
		assert.ErrorMatches(t, "field z not found", err)
	}

	var rest withRest
	assert.NoError(t, yaml.Load([]byte("{x: b, z: c}"), &rest, opts))
	assert.DeepEqual(t, withRest{inner{"b"}, map[string]any{"z": "c"}}, rest)
	_, err := yaml.Dump(rest, opts)
	assert.NoError(t, err)
}

func TestCustomType_AllDocuments(t *testing.T) {
	want := []shape{&circle{Radius: 1}, &square{2}, nil}
	opts := yaml.Options(withShapes(), yaml.WithAllDocuments())
	out, err := yaml.Dump(want, opts)
	assert.NoError(t, err)
	assert.Equal(t, "type: circle\nconfig:\n  radius: 1\n---\n"+
		"type: square\nconfig:\n  side: 2\n---\nnull\n", string(out))
	var got []shape
	assert.NoError(t, yaml.Load(out, &got, opts))
	assert.DeepEqual(t, want, got)
}

// Functions which never reach a plain value fail, instead of overflowing the
// stack.
func TestCustomType_EndlessRecursion(t *testing.T) {
	_, err := yaml.Dump([]shape{&circle{}}, withMarshaler(shapeType,
		func(v any) (any, error) {
			return struct{ Config shape }{v.(shape)}, nil
		}))
	assert.ErrorMatches(t, "custom marshaler for yaml_test.shape: nested too deeply", err)

	anyType := reflect.TypeOf((*any)(nil)).Elem()
	var got any
	err = yaml.Load([]byte("a"), &got, withUnmarshaler(anyType,
		func(out any, _ *yaml.Node) error {
			*out.(*any) = new(any)
			return &yaml.SubstituteError{Dereference: true, Once: true}
		}))
	assert.ErrorMatches(t, "custom unmarshaler for interface {}: nested too deeply", err)
}

func TestCustomType_NilInInterface(t *testing.T) {
	out, err := yaml.Dump([]shape{(*circle)(nil)}, withMarshaler(shapeType,
		func(v any) (any, error) { return v.(*circle).Radius, nil }))
	assert.NoError(t, err)
	assert.Equal(t, "- null\n", string(out))
}

func TestCustomType_MalformedSubstitute(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"typed nil", (*yaml.SubstituteError)(nil), "nil SubstituteError"},
		{"alias", &yaml.SubstituteError{
			Node: &yaml.Node{Kind: yaml.AliasNode}, Once: true,
		}, "invalid node"},
		{"mapping", &yaml.SubstituteError{
			Node: &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{}}}, Once: true,
		}, "invalid node"},
		{"document", &yaml.SubstituteError{
			Node: &yaml.Node{Kind: yaml.DocumentNode}, Once: true,
		}, "invalid node"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []circle
			err := yaml.Load([]byte("[{}]"), &got, withUnmarshaler(reflect.TypeOf(circle{}),
				func(any, *yaml.Node) error { return tc.err }))
			assert.ErrorMatches(t, tc.want, err)
		})
	}
}

// Combining options must not change the plugins or options they came from.
func TestCustomType_OptionsAreIndependent(t *testing.T) {
	label := func(label string) yaml.Option {
		return withMarshaler(reflect.TypeOf(circle{}),
			func(any) (any, error) { return label, nil })
	}
	a, b, c := label("a"), label("b"), label("c")
	for _, tc := range []struct {
		opt  yaml.Option
		want string
	}{
		{yaml.Options(a, b, c), "c\n"},
		{yaml.Options(c, b, a), "a\n"},
		{a, "a\n"},
		{b, "b\n"},
		{yaml.Options(b, withShapes()), "b\n"},
	} {
		out, err := yaml.Dump(circle{}, tc.opt)
		assert.NoError(t, err)
		assert.Equal(t, tc.want, string(out))
	}
}

// Metadata must be correct whichever way a struct was first used.
func TestCustomType_NestedInlineMetadata(t *testing.T) {
	type Leaf struct{ X string }
	type Middle struct {
		Leaf `yaml:",inline"`
		Y    string
	}
	type outer struct {
		Middle `yaml:",inline"`
		Z      string
	}
	custom := withUnmarshaler(reflect.TypeOf(Leaf{}), func(out any, _ *yaml.Node) error {
		out.(*Leaf).X = "custom"
		return nil
	})
	unrelated := withUnmarshaler(reflect.TypeOf(circle{}), func(any, *yaml.Node) error { return nil })
	for _, tc := range []struct {
		opt  yaml.Option
		want string
	}{
		{custom, "custom"},
		{unrelated, "x"},
		{custom, "custom"},
		{yaml.WithV4Defaults(), "x"},
		{custom, "custom"},
	} {
		var got outer
		assert.NoError(t, yaml.Load([]byte("{x: x, y: y, z: z}"), &got, tc.opt))
		assert.DeepEqual(t, outer{Middle{Leaf{tc.want}, "y"}, "z"}, got)
	}
}

func TestCustomType_UnhashableKey(t *testing.T) {
	type key struct{ V any }
	opt := withUnmarshaler(reflect.TypeOf(key{}), func(out any, n *yaml.Node) error {
		out.(*key).V = []string{n.Value}
		return nil
	})
	var got map[key]int
	assert.ErrorMatches(t, "L1.C1: cannot use .* as a map key", yaml.Load([]byte("a: 1"), &got, opt))
}

func TestCustomType_SubstituteErrorPosition(t *testing.T) {
	var got []circle
	err := yaml.Load([]byte("- {}\n- {}\n"), &got, withUnmarshaler(reflect.TypeOf(circle{}),
		func(any, *yaml.Node) error {
			return &yaml.SubstituteError{
				Node: &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x"}, Once: true,
			}
		}))
	var errs *yaml.LoadErrors
	assert.ErrorAs(t, err, &errs)
	assert.Equal(t, 2, errs.Errors[1].Mark.Line)
}
