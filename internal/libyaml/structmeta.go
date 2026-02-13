// Copyright 2011-2019 Canonical Ltd
// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Struct metadata extraction for YAML marshaling/unmarshaling.
//
// This file analyzes Go struct types to build mappings between YAML keys and
// struct fields. It parses struct tags like `yaml:"name,omitempty,flow,inline"`
// and caches the results for efficient repeated access.
//
// Used by:
//   - Constructor: maps YAML keys to struct fields when unmarshaling
//   - Representer: maps struct fields to YAML keys when marshaling
//
// Key types:
//   - structInfo: cached metadata about a struct type
//   - fieldInfo: metadata about a single struct field
//   - getStructInfo(): analyzes a struct type and returns cached metadata

package libyaml

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// structInfo holds cached information about a struct's YAML-relevant fields.
type structInfo struct {
	FieldsMap  map[string]fieldInfo
	FieldsList []fieldInfo

	// InlineMap is the number of the field in the struct that
	// contains an ,inline map, or -1 if there's none.
	InlineMap int

	// InlineConstructors holds indexes to inlined fields that
	// contain constructor values.
	InlineConstructors [][]int

	// InlineTypes holds the types of the inlined structs, at any depth.
	InlineTypes []reflect.Type
}

// fieldInfo holds information about a single struct field.
type fieldInfo struct {
	Key       string
	Num       int
	OmitEmpty bool
	// Custom is set for the fields of an inlined struct which is constructed by
	// a custom unmarshaler. Only Key is valid for them.
	Custom bool
	Flow   bool
	// Id holds the unique field identifier, so we can cheaply
	// check for field duplicates without maintaining an extra map.
	Id int

	// Inline holds the field index if the field is part of an inlined struct.
	Inline []int
}

// structMap caches struct reflection information.
// fieldMapMutex protects access to structMap.
// constructorType holds the [reflect.Type] for the constructor interface.
var (
	structMap       = make(map[reflect.Type]*structInfo)
	fieldMapMutex   sync.RWMutex
	constructorType reflect.Type
)

// constructor interface is defined here to detect types that implement
// UnmarshalYAML during struct reflection.
type constructor interface {
	UnmarshalYAML(value *Node) error
}

// init initializes the constructorType variable with the [reflect.Type] of constructor interface.
func init() {
	var v constructor
	constructorType = reflect.ValueOf(&v).Elem().Type()
}

// v3NodeHook returns the node parameter of a known v3 hook, or nil.
// Detection needs no dependency on either legacy package.
func v3NodeHook(t reflect.Type) reflect.Type {
	method, found := t.MethodByName("UnmarshalYAML")
	if !found {
		return nil
	}
	mtype := method.Type
	if mtype.NumIn() != 2 || mtype.NumOut() != 1 ||
		mtype.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
		return nil
	}
	paramType := mtype.In(1)
	if paramType.Kind() != reflect.Pointer {
		return nil
	}
	elemType := paramType.Elem()
	if elemType.Kind() != reflect.Struct || elemType.Name() != "Node" ||
		!isYAMLNodePkg(elemType.PkgPath()) {
		return nil
	}
	return paramType
}

func isYAMLNodePkg(pkg string) bool {
	switch pkg {
	case "gopkg.in/yaml.v3", "go.yaml.in/yaml/v3":
		return true
	}
	return false
}

// getStructInfo returns cached information about a struct type's fields.
// It parses struct tags and builds a map of field names to field info.
func getStructInfo(st reflect.Type) (*structInfo, error) {
	return (*structInfoCache)(nil).get(st, nil)
}

// structInfoCache holds struct metadata which depends on a set of custom
// unmarshalers, since inlined types with one are not flattened.
// A nil cache uses the shared metadata, which ignores custom unmarshalers.
type structInfoCache struct {
	custom  map[reflect.Type]CustomUnmarshaler
	structs map[reflect.Type]*structInfo
}

// newStructInfoCache returns a cache for the given custom unmarshalers, or nil
// if there are none.
func newStructInfoCache(custom map[reflect.Type]CustomUnmarshaler) *structInfoCache {
	if len(custom) == 0 {
		return nil
	}
	return &structInfoCache{custom: custom}
}

// load returns the cached metadata for st, or nil.
func (s *structInfoCache) load(st reflect.Type) *structInfo {
	if s != nil {
		if sinfo := s.structs[st]; sinfo != nil {
			return sinfo
		}
	}
	fieldMapMutex.RLock()
	sinfo := structMap[st]
	fieldMapMutex.RUnlock()
	if sinfo == nil || s.appliesTo(sinfo) {
		return nil
	}
	return sinfo
}

// store caches the metadata for st. It is shared unless it depends on the
// custom unmarshalers.
func (s *structInfoCache) store(st reflect.Type, sinfo *structInfo) {
	if s.appliesTo(sinfo) {
		if s.structs == nil {
			s.structs = make(map[reflect.Type]*structInfo)
		}
		s.structs[st] = sinfo
		return
	}
	fieldMapMutex.Lock()
	defer fieldMapMutex.Unlock()
	structMap[st] = sinfo
}

// appliesTo reports whether sinfo depends on the custom unmarshalers.
func (s *structInfoCache) appliesTo(sinfo *structInfo) bool {
	if s != nil {
		for _, t := range sinfo.InlineTypes {
			if s.custom[t] != nil {
				return true
			}
		}
	}
	return false
}

func (s *structInfoCache) hasCustom(t reflect.Type) bool {
	return s != nil && s.custom[t] != nil
}

// get returns the metadata for st, computing it on a cache miss.
// inProgress holds the enclosing types, to detect recursive inlining.
func (s *structInfoCache) get(st reflect.Type, inProgress map[reflect.Type]bool) (*structInfo, error) {
	if sinfo := s.load(st); sinfo != nil {
		return sinfo, nil
	}
	if inProgress[st] {
		return nil, fmt.Errorf("cannot inline recursive type %s", st)
	}
	if inProgress == nil {
		inProgress = make(map[reflect.Type]bool)
	}
	inProgress[st] = true
	defer delete(inProgress, st)

	n := st.NumField()
	fieldsMap := make(map[string]fieldInfo)
	fieldsList := make([]fieldInfo, 0, n)
	inlineMap := -1
	inlineConstructors := [][]int(nil)
	inlineTypes := []reflect.Type(nil)
	for i := 0; i != n; i++ {
		field := st.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue // Private field
		}

		info := fieldInfo{Num: i}

		tag := field.Tag.Get("yaml")
		if tag == "" && !strings.Contains(string(field.Tag), ":") {
			tag = string(field.Tag)
		}
		if tag == "-" {
			continue
		}

		inline := false
		fields := strings.Split(tag, ",")
		if len(fields) > 1 {
			for _, flag := range fields[1:] {
				switch flag {
				case "omitempty":
					info.OmitEmpty = true
				case "flow":
					info.Flow = true
				case "inline":
					inline = true
				default:
					return nil, fmt.Errorf("unsupported flag %q in tag %q of type %s", flag, tag, st)
				}
			}
			tag = fields[0]
		}

		if inline {
			switch field.Type.Kind() {
			case reflect.Map:
				if inlineMap >= 0 {
					return nil, errors.New("multiple ,inline maps in struct " + st.String())
				}
				if field.Type.Key() != reflect.TypeOf("") {
					return nil, errors.New("option ,inline needs a map with string keys in struct " + st.String())
				}
				inlineMap = info.Num
			case reflect.Struct, reflect.Pointer:
				ftype := field.Type
				for ftype.Kind() == reflect.Pointer {
					ftype = ftype.Elem()
				}
				if ftype.Kind() != reflect.Struct {
					return nil, errors.New("option ,inline may only be used on a struct or map field")
				}
				// Retain v3 hooks here so construction reports a migration error.
				inlineTypes = append(inlineTypes, ftype)
				if s.hasCustom(ftype) {
					sinfo, err := s.get(ftype, inProgress)
					if err != nil {
						return nil, err
					}
					for key := range sinfo.FieldsMap {
						if _, found := fieldsMap[key]; found {
							return nil, errors.New("duplicated key '" + key + "' in struct " + st.String())
						}
						fieldsMap[key] = fieldInfo{Key: key, Custom: true}
					}
					inlineConstructors = append(inlineConstructors, []int{i})
				} else if reflect.PointerTo(ftype).Implements(constructorType) || v3NodeHook(reflect.PointerTo(ftype)) != nil {
					inlineConstructors = append(inlineConstructors, []int{i})
				} else {
					sinfo, err := s.get(ftype, inProgress)
					if err != nil {
						return nil, err
					}
					for _, index := range sinfo.InlineConstructors {
						inlineConstructors = append(inlineConstructors, append([]int{i}, index...))
					}
					inlineTypes = append(inlineTypes, sinfo.InlineTypes...)
					for key, finfo := range sinfo.FieldsMap {
						if !finfo.Custom {
							continue
						}
						if _, found := fieldsMap[key]; found {
							return nil, errors.New("duplicated key '" + key + "' in struct " + st.String())
						}
						fieldsMap[key] = finfo
					}
					for _, finfo := range sinfo.FieldsList {
						if _, found := fieldsMap[finfo.Key]; found {
							msg := "duplicated key '" + finfo.Key + "' in struct " + st.String()
							return nil, errors.New(msg)
						}
						if finfo.Inline == nil {
							finfo.Inline = []int{i, finfo.Num}
						} else {
							finfo.Inline = append([]int{i}, finfo.Inline...)
						}
						finfo.Id = len(fieldsList)
						fieldsMap[finfo.Key] = finfo
						fieldsList = append(fieldsList, finfo)
					}
				}
			default:
				return nil, errors.New("option ,inline may only be used on a struct or map field")
			}
			continue
		}

		if tag != "" {
			info.Key = tag
		} else {
			info.Key = strings.ToLower(field.Name)
		}

		if _, found := fieldsMap[info.Key]; found {
			msg := "duplicated key '" + info.Key + "' in struct " + st.String()
			return nil, errors.New(msg)
		}

		info.Id = len(fieldsList)
		fieldsList = append(fieldsList, info)
		fieldsMap[info.Key] = info
	}

	sinfo := &structInfo{
		FieldsMap:          fieldsMap,
		FieldsList:         fieldsList,
		InlineMap:          inlineMap,
		InlineConstructors: inlineConstructors,
		InlineTypes:        inlineTypes,
	}

	s.store(st, sinfo)
	return sinfo, nil
}
