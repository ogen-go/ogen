package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ogen-go/ogen/internal/naming"
	"github.com/ogen-go/ogen/jsonschema"
)

func (t *Type) EncodeFn() string {
	if t.Is(KindArray) && t.Item.EncodeFn() != "" {
		return t.Item.EncodeFn() + arraySuffix
	}
	switch t.Primitive {
	case ByteSlice:
		return "Bytes"
	case Int, Int8, Int16, Int32, Int64,
		Uint, Uint8, Uint16, Uint32, Uint64,
		Float32, Float64,
		String, Bool:
		return naming.Capitalize(t.Primitive.String())
	case UUID, Time, MAC, IP, Duration, URL, Decimal:
		return naming.AfterDot(t.Primitive.String())
	case StdUUID:
		// Generic helpers, see conv.UUIDOfToString and conv.ToUUIDOf.
		return "UUIDOf"
	default:
		return ""
	}
}

func (t *Type) IsBase64Stream() bool {
	if t == nil || !t.IsStream() {
		return false
	}
	s := t.Schema
	if s == nil || s.Type != jsonschema.String {
		return false
	}
	switch s.Format {
	case "base64", "byte":
		return true
	default:
		return false
	}
}

func (t Type) uriFormat() string {
	if s := t.Schema; s != nil && t.Primitive != String {
		// Format is ignored for string types, like enums of formatted strings.
		switch f := s.Format; f {
		case "time", "date":
			return naming.Capitalize(f)
		case "date-time":
			return "DateTime"
		case "http-date":
			return "HTTPDate"
		case "mac":
			return "MAC"
		case "int8",
			"int16",
			"int32",
			"int64",
			"uint",
			"uint8",
			"uint16",
			"uint32",
			"uint64",
			"decimal":
			if s.Type != jsonschema.String {
				break
			}
			return "String" + naming.Capitalize(f)
		case "unix", "unix-seconds", "unixtime":
			return "UnixSeconds"
		case "unix-nano":
			return "UnixNano"
		case "unix-micro":
			return "UnixMicro"
		case "unix-milli":
			return "UnixMilli"
		}
	}
	return t.EncodeFn()
}

// externalType determines the most appropriate external encoding interface to use.
func (t Type) externalType(e, prefer ExternalEncoding) ExternalEncoding {
	switch {
	case e.Has(ExternalNative):
		return ExternalNative
	case e.Has(ExternalBinary) && t.Schema.Type == jsonschema.String &&
		(t.Schema.Format == "byte" || t.Schema.Format == "base64"):
		return ExternalBinary
	case e.Has(prefer):
		return prefer
	case e.Has(ExternalJSON):
		return ExternalJSON
	case e.Has(ExternalText):
		return ExternalText
	default:
		return 0
	}
}

func (t Type) ToString() string {
	if t.IsExternal() {
		external := t.externalType(t.External.Encode, ExternalText)
		var prefix string
		if t.Schema.Type == jsonschema.String && external != ExternalText && external != ExternalBinary {
			prefix = "String"
		}
		return prefix + external.String() + "ToString"
	}
	encodeFn := t.uriFormat()
	if encodeFn == "" {
		panic(fmt.Sprintf("unexpected %+v", t))
	}
	return encodeFn + "ToString"
}

func (t Type) FromString() string {
	if t.IsExternal() {
		external := t.externalType(t.External.Decode, ExternalText)
		var prefix string
		if t.Schema.Type == jsonschema.String && external != ExternalText && external != ExternalBinary {
			prefix = "String"
		}
		return "To" + prefix + external.String() + "[" + t.Primitive.String() + "]"
	}
	encodeFn := t.uriFormat()
	if encodeFn == "" {
		panic(fmt.Sprintf("unexpected %+v", t))
	}
	if t.isStdUUID() {
		// Type argument of a generic decoder can't be inferred.
		return "To" + encodeFn + "[" + StdUUID.String() + "]"
	}
	return "To" + encodeFn
}

// isStdUUID reports whether t or its array item is the standard library uuid.UUID.
func (t Type) isStdUUID() bool {
	if t.Is(KindArray) && t.Item != nil {
		return t.Item.isStdUUID()
	}
	return t.Primitive == StdUUID
}

func (t *Type) IsInteger() bool {
	switch t.Primitive {
	case Int, Int8, Int16, Int32, Int64,
		Uint, Uint8, Uint16, Uint32, Uint64:
		return true
	default:
		return false
	}
}

func (t *Type) IsFloat() bool {
	switch t.Primitive {
	case Float32, Float64:
		return true
	default:
		return false
	}
}

func (t *Type) IsDecimal() bool {
	return t.Primitive == Decimal
}

// IsMAC reports whether t is a MAC address, including aliases and generic wrappers.
func (t *Type) IsMAC() bool {
	switch t.Kind {
	case KindAlias:
		return t.AliasTo.IsMAC()
	case KindGeneric:
		return t.GenericOf.IsMAC()
	case KindPrimitive:
		return t.Primitive == MAC
	default:
		return false
	}
}

func (t *Type) IsStringifiedFloat() bool {
	s := t.Schema
	return t.IsFloat() &&
		s != nil &&
		s.Type == jsonschema.String &&
		(s.Format == "float32" || s.Format == "float64")
}

func (t *Type) IsNull() bool {
	return t.Primitive == Null
}

func (t *Type) IsArray() bool     { return t.Is(KindArray) }
func (t *Type) IsMap() bool       { return t.Is(KindMap) }
func (t *Type) IsPrimitive() bool { return t.Is(KindPrimitive) }
func (t *Type) IsString() bool    { return t.Is(KindPrimitive) && t.Primitive == String }
func (t *Type) IsStruct() bool    { return t.Is(KindStruct) }
func (t *Type) IsPointer() bool   { return t.Is(KindPointer) }
func (t *Type) IsEnum() bool      { return t.Is(KindEnum) }
func (t *Type) IsGeneric() bool   { return t.Is(KindGeneric) }
func (t *Type) IsAlias() bool     { return t.Is(KindAlias) }
func (t *Type) IsInterface() bool { return t.Is(KindInterface) }
func (t *Type) IsSum() bool       { return t.Is(KindSum) }
func (t *Type) IsAny() bool       { return t.Is(KindAny) }
func (t *Type) IsStream() bool    { return t.Is(KindStream) }
func (t *Type) IsSSEStream() bool { return t.SSEStream() != nil }
func (t *Type) IsNumeric() bool   { return t.IsInteger() || t.IsFloat() || t.IsDecimal() }
func (t *Type) IsExternal() bool  { return t.Schema != nil && t.Schema.XOgenType != "" }

// SSEStream returns the SSE stream type of t, unwrapping the pointer.
//
// Returns nil if t is not an SSE stream.
func (t *Type) SSEStream() *Type {
	switch {
	case t == nil:
		return nil
	case t.SSE != nil:
		return t
	case t.IsPointer():
		return t.PointerTo.SSEStream()
	default:
		return nil
	}
}

// SetSSESide sets the sides of the SSE stream to generate.
//
// Both sides are generated independently: the client reads the stream, the
// server writes it.
func (t *Type) SetSSESide(client, server bool) {
	if s := t.SSEStream(); s != nil {
		s.SSE.Client = client
		s.SSE.Server = server
	}
}

// AcceptsJSONString reports whether t can be decoded as a JSON string token.
func (t *Type) AcceptsJSONString() bool {
	if t == nil {
		return false
	}
	switch {
	case t.IsAny():
		return true
	case t.JSON().Type() == "String":
		return true
	case t.IsAlias():
		return t.AliasTo.AcceptsJSONString()
	case t.IsGeneric():
		return t.GenericOf.AcceptsJSONString()
	case t.IsSum():
		for _, s := range t.SumOf {
			if s.AcceptsJSONString() {
				return true
			}
		}
	}
	return false
}

// IsJSONString reports whether t is always encoded as a JSON string token.
//
// Unlike [Type.AcceptsJSONString], it is false for types that may be encoded
// as any other JSON value, like `any`.
func (t *Type) IsJSONString() bool {
	if t == nil {
		return false
	}
	switch {
	case t.IsAny():
		return false
	case t.JSON().Type() == "String":
		return true
	case t.IsAlias():
		return t.AliasTo.IsJSONString()
	case t.IsGeneric():
		return t.GenericOf.IsJSONString()
	case t.IsPointer():
		return t.PointerTo.IsJSONString()
	case t.IsSum():
		if len(t.SumOf) == 0 {
			return false
		}
		for _, s := range t.SumOf {
			if !s.IsJSONString() {
				return false
			}
		}
		return true
	}
	return false
}

// HasGeneratedReservedField reports whether a generated sum type has a
// reserved field name.
func (t *Type) HasGeneratedReservedField() bool {
	if t == nil || !t.IsSum() {
		return false
	}
	for _, s := range t.SumOf {
		if s.Name == "TypeValue" {
			return true
		}
	}
	return false
}

func (t *Type) MustField(name string) *Field {
	if t.IsAlias() {
		return t.AliasTo.MustField(name)
	}

	if !t.Is(KindStruct) {
		panic(unreachable(t))
	}

	for _, f := range t.Fields {
		if f.Name == name {
			return f
		}
	}

	panic(fmt.Sprintf("field with name %q not found", name))
}

func (t *Type) SetFieldType(name string, newT *Type) {
	if !t.Is(KindStruct) {
		panic(unreachable(t))
	}

	for _, f := range t.Fields {
		if f.Name == name {
			f.Type = newT
			return
		}
	}

	panic(fmt.Sprintf("field with name %q not found", name))
}

// TypeDiscriminatorCase is a helper struct for describing type discriminator case.
type TypeDiscriminatorCase struct {
	// JXTypes is jx.Type values list.
	JXTypes string
	// Type is the type to be used for this case.
	Type *Type
	// IntType is the type to be used for this case when the type discriminator should distinguish
	// between integer and float types.
	IntType *Type
}

func (t *Type) TypeDiscriminator() (r []TypeDiscriminatorCase) {
	if !t.Is(KindSum) || !t.SumSpec.TypeDiscriminator {
		panic(unreachable(t))
	}

	var (
		numberType *Type
		intType    *Type
	)
	for _, v := range t.SumOf {
		typ := v.JSON().Type()
		if typ != "Number" {
			if typ == "" {
				typ = v.JSON().SumTypes()
			} else {
				typ = "jx." + typ
			}
			r = append(r, TypeDiscriminatorCase{
				JXTypes: typ,
				Type:    v,
			})
			continue
		}
		if s := v.Schema; s != nil && s.Type == jsonschema.Integer {
			intType = v
			continue
		}
		numberType = v
	}

	if intType != nil || numberType != nil {
		cse := TypeDiscriminatorCase{
			JXTypes: "jx.Number",
			Type:    numberType,
			IntType: intType,
		}
		if numberType == nil {
			cse.Type = intType
			cse.IntType = nil
		}
		r = append(r, cse)
	}
	slices.SortStableFunc(r, func(a, b TypeDiscriminatorCase) int {
		return strings.Compare(a.JXTypes, b.JXTypes)
	})
	return r
}

// DoPassByPointer returns true if type should be passed by pointer.
func (t *Type) DoPassByPointer() bool {
	switch t.Kind {
	case KindStruct:
		return true
	case KindAlias:
		return t.AliasTo.DoPassByPointer()
	default:
		return false
	}
}

// ReadOnlyReceiver returns the receiver type for read-only methods.
func (t *Type) ReadOnlyReceiver() string {
	if t.DoPassByPointer() {
		return "*" + t.Name
	}
	return t.Name
}
