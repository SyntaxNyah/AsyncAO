package uikit

import (
	"fmt"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
)

const (
	maxActionParams  = 16
	maxRowFields     = 64
	maxElementAttrs  = 32
	maxElementProps  = 32
	maxElementEvents = 16
)

// ValueKind identifies the value a binding returns.
type ValueKind uint8

const (
	ValueInvalid ValueKind = iota
	ValueText
	ValueInt
	ValueBool
	ValueAsset
)

// Value is one bound value. It is comparable so frames can compare it without allocation.
type Value struct {
	Kind ValueKind
	Text string
	Int  int64
	Bool bool
}

// Text returns a string binding value.
func String(text string) Value { return Value{Kind: ValueText, Text: text} }

// Int returns an integer binding value.
func Int(value int64) Value { return Value{Kind: ValueInt, Int: value} }

// Bool returns a boolean binding value.
func Bool(value bool) Value { return Value{Kind: ValueBool, Bool: value} }

// Asset returns an image URL binding value, with Misc as its default asset type.
func Asset(url string, assetType ...assets.AssetType) Value {
	kind := assets.AssetTypeMisc
	if len(assetType) > 0 {
		kind = assetType[0]
	}
	return Value{Kind: ValueAsset, Text: url, Int: int64(kind)}
}

// Field identifies one field in a RowSource.
type Field int32

// RowSource is a Go list a repeat walks. It is called on the game thread only.
type RowSource interface {
	Len() int
	Version() uint64
	Value(row int, field Field) Value
}

type bindingKind uint8

const (
	bindingInvalid bindingKind = iota
	bindingTextPointer
	bindingBoolPointer
	bindingIntPointer
	bindingTextFunc
	bindingList
	bindingAction
	bindingElement
)

// Binding registers one name for the screen compiler. Construct one with TextValue,
// BoolValue, IntValue, TextFunc, List, Action or Element.
type Binding struct {
	name     string
	kind     bindingKind
	text     *string
	boolean  *bool
	integer  *int
	textFunc func() string
	rows     RowSource
	fields   []string
	action   func(args []Value)
	params   int
	element  GoElementSpec
}

// Bindings is the immutable name registry used by CompileScreen and ScreenInstance.
type Bindings struct {
	list   []Binding
	byName map[string]int
	fields []map[string]Field
}

// NewBindings combines feature binding lists and rejects duplicate or invalid names.
func NewBindings(lists ...[]Binding) (*Bindings, error) {
	b := &Bindings{byName: make(map[string]int)}
	for _, list := range lists {
		for _, binding := range list {
			if binding.name == "" {
				return nil, fmt.Errorf("uikit: empty binding name")
			}
			if _, exists := b.byName[binding.name]; exists {
				return nil, fmt.Errorf("uikit: duplicate binding %q", binding.name)
			}
			if err := validateBinding(binding); err != nil {
				return nil, err
			}
			index := len(b.list)
			b.byName[binding.name] = index
			b.list = append(b.list, binding)
			fields := make(map[string]Field, len(binding.fields))
			for fieldIndex, name := range binding.fields {
				if name == "" {
					return nil, fmt.Errorf("uikit: binding %q has an empty field name", binding.name)
				}
				if _, exists := fields[name]; exists {
					return nil, fmt.Errorf("uikit: binding %q has duplicate field %q", binding.name, name)
				}
				fields[name] = Field(fieldIndex)
			}
			b.fields = append(b.fields, fields)
		}
	}
	return b, nil
}

func validateBinding(binding Binding) error {
	switch binding.kind {
	case bindingTextPointer:
		if binding.text == nil {
			return fmt.Errorf("uikit: binding %q has a nil text pointer", binding.name)
		}
	case bindingBoolPointer:
		if binding.boolean == nil {
			return fmt.Errorf("uikit: binding %q has a nil bool pointer", binding.name)
		}
	case bindingIntPointer:
		if binding.integer == nil {
			return fmt.Errorf("uikit: binding %q has a nil int pointer", binding.name)
		}
	case bindingTextFunc:
		if binding.textFunc == nil {
			return fmt.Errorf("uikit: binding %q has a nil getter", binding.name)
		}
	case bindingList:
		if binding.rows == nil {
			return fmt.Errorf("uikit: binding %q has a nil row source", binding.name)
		}
		if len(binding.fields) > maxRowFields {
			return fmt.Errorf("uikit: binding %q exceeds maxRowFields", binding.name)
		}
	case bindingAction:
		if binding.action == nil || binding.params < 0 || binding.params > maxActionParams {
			return fmt.Errorf("uikit: action %q has an invalid function or parameter count", binding.name)
		}
	case bindingElement:
		if err := validateElementSpec(binding.element); err != nil {
			return err
		}
	default:
		return fmt.Errorf("uikit: binding %q has no value", binding.name)
	}
	return nil
}

func validateElementSpec(spec GoElementSpec) error {
	if spec.Tag == "" || spec.New == nil {
		return fmt.Errorf("uikit: element binding has an incomplete spec")
	}
	if len(spec.Attrs) > maxElementAttrs || len(spec.Props) > maxElementProps || len(spec.Events) > maxElementEvents {
		return fmt.Errorf("uikit: element %q exceeds its declaration caps", spec.Tag)
	}
	attrs := make(map[string]bool, len(spec.Attrs))
	for _, attr := range spec.Attrs {
		if attr.Name == "" || attrs[attr.Name] || attr.Kind > ValueAsset {
			return fmt.Errorf("uikit: element %q has an invalid or duplicate attribute", spec.Tag)
		}
		attrs[attr.Name] = true
	}
	props := make(map[string]bool, len(spec.Props))
	for _, prop := range spec.Props {
		if prop.Name == "" || props[prop.Name] {
			return fmt.Errorf("uikit: element %q has an invalid or duplicate property", spec.Tag)
		}
		props[prop.Name] = true
	}
	events := make(map[string]bool, len(spec.Events))
	for _, event := range spec.Events {
		if event == "" || events[event] {
			return fmt.Errorf("uikit: element %q has an invalid or duplicate event", spec.Tag)
		}
		events[event] = true
	}
	return nil
}

// TextValue binds name to a string pointer.
func TextValue(name string, pointer *string) Binding {
	return Binding{name: name, kind: bindingTextPointer, text: pointer}
}

// BoolValue binds name to a bool pointer.
func BoolValue(name string, pointer *bool) Binding {
	return Binding{name: name, kind: bindingBoolPointer, boolean: pointer}
}

// IntValue binds name to an int pointer.
func IntValue(name string, pointer *int) Binding {
	return Binding{name: name, kind: bindingIntPointer, integer: pointer}
}

// TextFunc binds name to a string getter.
func TextFunc(name string, get func() string) Binding {
	return Binding{name: name, kind: bindingTextFunc, textFunc: get}
}

// List binds name to a row source and declares its field order.
func List(name string, source RowSource, fields ...string) Binding {
	return Binding{name: name, kind: bindingList, rows: source, fields: fields}
}

// Action binds name to a feature action with a fixed parameter count.
func Action(name string, fn func(args []Value), params int) Binding {
	return Binding{name: name, kind: bindingAction, action: fn, params: params}
}

// Element registers a Go-drawn element specification.
func Element(spec GoElementSpec) Binding {
	return Binding{name: spec.Tag, kind: bindingElement, element: spec}
}

func (b *Bindings) value(index int) Value {
	if b == nil || index < 0 || index >= len(b.list) {
		return Value{}
	}
	binding := &b.list[index]
	switch binding.kind {
	case bindingTextPointer:
		return String(*binding.text)
	case bindingBoolPointer:
		return Bool(*binding.boolean)
	case bindingIntPointer:
		return Int(int64(*binding.integer))
	case bindingTextFunc:
		return String(binding.textFunc())
	default:
		return Value{}
	}
}
