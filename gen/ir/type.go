package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ogen-go/ogen/internal/naming"
	"github.com/ogen-go/ogen/jsonschema"
	"github.com/ogen-go/ogen/ogenregex"
	"github.com/ogen-go/ogen/openapi"
)

type Kind string

const (
	KindPrimitive Kind = "primitive"
	KindArray     Kind = "array"
	KindMap       Kind = "map"
	KindAlias     Kind = "alias"
	KindConst     Kind = "const"
	KindEnum      Kind = "enum"
	KindStruct    Kind = "struct"
	KindPointer   Kind = "pointer"
	KindInterface Kind = "interface"
	KindGeneric   Kind = "generic"
	KindSum       Kind = "sum"
	KindAny       Kind = "any"
	KindStream    Kind = "stream"
)

type SumSpecMap struct {
	Key               string
	Type              *Type
	DiscriminatorType *Type
	Name              string
}

// UniqueFieldVariant represents a variant that has a specific unique field.
type UniqueFieldVariant struct {
	VariantName string // e.g., "SystemEvent"
	VariantType string // e.g., "SystemEventEvent"
	FieldType   string // jx.Type constant, e.g., "jx.String"
	Nullable    bool   // true if field is nullable (accepts both base type and jx.Null)

	// ArrayElementType is the jx.Type of array elements for array element discrimination.
	// Only set when FieldType is "jx.Array" and element type can distinguish variants.
	// e.g., "jx.String" for array[string], "jx.Number" for array[integer], "jx.Object" for array[object]
	ArrayElementType string

	// ArrayElementTypeID is the full type ID for array elements (e.g., "string", "integer", "object").
	// Used for more detailed discrimination like distinguishing integer vs number.
	ArrayElementTypeID string
}

// SumSpec for KindSum.
type SumSpec struct {
	// TypeName is the name of the generated type of sum variant selector.
	//
	// Defaults to sum type name with "Type" suffix.
	TypeName string

	Unique []*Field
	// DefaultMapping is name of default mapping.
	//
	// Used for variant which has no unique fields.
	DefaultMapping string

	// Discriminator is field name of sum type discriminator.
	Discriminator string
	// Mapping is discriminator value -> variant mapping.
	Mapping []SumSpecMap

	// TypeDiscriminator denotes to distinguish variants by type.
	TypeDiscriminator bool

	// UniqueFieldTypes maps field JSON names to their expected jx.Type for type-based discrimination.
	// Key: field JSON name, Value: jx.Type constant name (e.g., "jx.String", "jx.Number")
	// Only populated for fields that require runtime type checking.
	UniqueFieldTypes map[string]string

	// UniqueFields maps field names to variants that have that field as unique.
	// Used for generating field-based discrimination in oneOf/anyOf.
	// Key: field JSON name, Value: list of variants with that unique field
	UniqueFields map[string][]UniqueFieldVariant

	// ValueDiscriminators maps field names to value-based discriminators.
	// Used when variants have the same field name and JSON type but different enum values.
	// Key: field JSON name, Value: ValueDiscriminator with enum value mappings
	ValueDiscriminators map[string]ValueDiscriminator
}

// ValueDiscriminator represents a field that discriminates variants by enum value.
type ValueDiscriminator struct {
	// FieldName is the JSON field name used for discrimination
	FieldName string
	// ValueToVariant maps enum values to variant type constants
	// Key: enum value (e.g., "active"), Value: variant type constant (e.g., "ActiveStatusResponse")
	ValueToVariant map[string]string
}

type ResolvedSumSpecMap struct {
	Name              string
	Key               string
	DiscriminatorType *Type
}

type PickedMappingEntries []*ResolvedSumSpecMap

func (e PickedMappingEntries) JoinConstNames() string {
	names := make([]string, len(e))
	for i, entry := range e {
		names[i] = entry.Name
	}
	return strings.Join(names, ", ")
}

// PickMappingEntriesFor returns all mapping entries for given type they exists.
func (s SumSpec) PickMappingEntriesFor(t, sumOf *Type) PickedMappingEntries {
	type tmpEntry struct {
		isSingleEntry bool
		typ           *Type
		sumOf         *Type
		sumSpec       *SumSpec
		sumSpecMap    *SumSpecMap
	}
	buildEntry := func(e *tmpEntry) *ResolvedSumSpecMap {
		var name []string
		var value string
		var discriminatorType = e.typ
		switch {
		case e.sumSpecMap == nil || e.sumSpecMap.Key == e.sumOf.Go():
			name = []string{e.sumOf.Name, e.typ.Name}
			value = e.sumOf.Go()
		case e.isSingleEntry:
			name = []string{e.sumOf.Name, e.typ.Name}
			value = e.sumSpecMap.Key
		default:
			name = []string{e.sumSpecMap.Name, e.typ.Name}
			value = e.sumSpecMap.Key
		}

		if e.sumSpecMap != nil && e.sumSpecMap.DiscriminatorType != nil {
			discriminatorType = e.sumSpecMap.DiscriminatorType
		}

		return &ResolvedSumSpecMap{
			Name:              strings.Join(name, ""),
			Key:               value,
			DiscriminatorType: discriminatorType,
		}
	}

	defaultEntries := []*ResolvedSumSpecMap{buildEntry(&tmpEntry{
		isSingleEntry: true,
		typ:           t,
		sumOf:         sumOf,
		sumSpec:       &s,
		sumSpecMap:    nil,
	})}
	if s.Discriminator == "" {
		return defaultEntries
	}

	var tmpEntries []*tmpEntry
	for _, m := range s.Mapping {
		if m.Type == sumOf {
			tmpEntries = append(tmpEntries, &tmpEntry{
				typ:        t,
				sumOf:      sumOf,
				sumSpec:    &s,
				sumSpecMap: &m,
			})
		}
	}

	switch len(tmpEntries) {
	case 0:
		return defaultEntries
	case 1:
		tmpEntries[0].isSingleEntry = true
	}

	entries := make([]*ResolvedSumSpecMap, len(tmpEntries))
	for i, e := range tmpEntries {
		entries[i] = buildEntry(e)
	}
	return entries
}

// Deprecated: use PickMappingEntriesFor instead.
//
// PickMappingEntryFor returns the first mapping entry for given type if exists.
func (s SumSpec) PickMappingEntryFor(t *Type) *SumSpecMap {
	if s.Discriminator == "" {
		return nil
	}

	for _, m := range s.Mapping {
		if m.Type == t {
			return &m
		}
	}
	return nil
}

// SSEMetadata marks type as a Server-Sent Events stream and carries its type data.
type SSEMetadata struct {
	Shape openapi.SSEEventShape
	// EventType is the full event type returned on event.
	EventType *Type
	// DataType is the SSE data field type for data-only stream schemas.
	DataType *Type
	// Client denotes that the stream reader should be generated.
	//
	// Set by the generator before writing the source, see [Type.SetSSESide].
	Client bool
	// Server denotes that the stream writer should be generated.
	//
	// Set by the generator before writing the source, see [Type.SetSSESide].
	Server bool
}

type Type struct {
	Doc                 string              // ogen documentation
	Kind                Kind                // kind
	Name                string              // only for struct, alias, interface, enum, stream, generic, map, sum
	Primitive           PrimitiveType       // only for primitive, enum
	AliasTo             *Type               // only for alias
	AliasEmbed          bool                // only for alias: generate as struct embedding AliasTo
	PointerTo           *Type               // only for pointer
	SumOf               []*Type             // only for sum
	SumSpec             SumSpec             // only for sum
	Item                *Type               // only for array, map
	EnumVariants        []*EnumVariant      // only for enum
	Fields              []*Field            // only for struct
	Implements          map[*Type]struct{}  // only for struct, alias, enum
	Implementations     map[*Type]struct{}  // only for interface
	InterfaceMethods    map[string]string   // only for interface, keyed by method name
	DeclaredMethods     map[string]struct{} // only for concrete types that already implement interface methods in dedicated templates
	Schema              *jsonschema.Schema  // for all kinds except pointer, interface. Can be nil.
	NilSemantic         NilSemantic         // only for pointer
	GenericOf           *Type               // only for generic
	GenericVariant      GenericVariant      // only for generic
	MapPattern          ogenregex.Regexp    // only for map
	DenyAdditionalProps bool                // only for map and struct
	AllowedProps        map[string]struct{} // only for map and struct
	External            ExternalType        // only for custom type
	Validators          Validators
	Tuple               bool         // only for struct
	SSE                 *SSEMetadata // only for SSE stream types
	// Features contains a set of features the type must implement.
	// Available features: 'json', 'uri'.
	//
	// If some of these features are set, generator
	// generates additional encoding methods if needed.
	Features []string
}

// GoDoc returns type godoc.
func (t Type) GoDoc() []string {
	s := t.Schema
	if s == nil {
		return nil
	}

	doc := s.Description
	if doc == "" {
		doc = s.Summary
	}

	var notice string
	if s.Deprecated {
		notice = "Deprecated: schema marks this type as deprecated."
	}
	return prettyDoc(doc, notice)
}

// Default returns default value of this type, if it is set.
func (t Type) Default() Default {
	schema := t.Schema
	if schema == nil {
		return Default{}
	}
	return Default{
		Value: schema.Default,
		Set:   schema.DefaultSet,
	}
}

func (t Type) String() string {
	var b strings.Builder
	b.WriteString(string(t.Kind))
	b.WriteRune('(')
	b.WriteString(t.Go())
	b.WriteRune(')')
	if s := t.Schema; s != nil {
		if ref := s.Ref.String(); ref != "" {
			b.WriteRune('(')
			b.WriteString(ref)
			b.WriteRune(')')
		}
	}
	return b.String()
}

func (t *Type) Pointer(sem NilSemantic) *Type {
	return Pointer(t, sem)
}

// Format denotes whether custom formatting for Type is required while encoding
// or decoding.
//
// TODO(ernado): can we use t.JSON here?
func (t *Type) Format() bool {
	if t == nil {
		return false
	}
	return t.Primitive == Time || t.IsExternal()
}

func (t *Type) Is(vs ...Kind) bool {
	return slices.Contains(vs, t.Kind)
}

// Go returns valid Go type for this Type.
func (t *Type) Go() string {
	switch t.Kind {
	case KindPrimitive:
		return t.Primitive.String()
	case KindAny:
		if t.HasFeature("uri") {
			return "any"
		}
		return "jx.Raw"
	case KindArray:
		return "[]" + t.Item.Go()
	case KindPointer:
		return "*" + t.PointerTo.Go()
	case KindStream:
		if t.SSE != nil {
			return t.Name + "Client"
		}
		return t.Name
	case KindStruct, KindMap, KindAlias, KindInterface, KindGeneric, KindEnum, KindSum:
		return t.Name
	default:
		panic(fmt.Sprintf("unexpected kind: %s", t.Kind))
	}
}

// NamePostfix returns name postfix for optional wrapper.
func (t *Type) NamePostfix() string {
	switch t.Kind {
	case KindPrimitive:
		if t.Primitive == Null {
			return "Null"
		}
		if t.IsExternal() && t.Schema.XOgenName != "" {
			// If type is external and has XOgenName, use it as name postfix.
			// This is to be able to work around name conflicts where multiple
			// packages have a type with the same name.
			return t.Schema.XOgenName
		}
		s := t.Schema
		typePrefix := func(f string) string {
			switch s.Type {
			case jsonschema.String:
				return "String" + naming.Capitalize(f)
			default:
				return f
			}
		}
		switch f := s.Format; f {
		case "uuid":
			return "UUID"
		case "date":
			return "Date"
		case "time":
			return "Time"
		case "date-time":
			return "DateTime"
		case "http-date":
			return "HTTPDate"
		case "duration":
			return "Duration"
		case "ip":
			return "IP"
		case "ipv4":
			return "IPv4"
		case "ipv6":
			return "IPv6"
		case "uri":
			return "URI"
		case "int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64",
			"float32", "float64":
			if s.Type != jsonschema.String {
				return t.Primitive.String()
			}
			return "String" + naming.Capitalize(f)
		case "unix", "unix-seconds", "unixtime":
			return typePrefix("UnixSeconds")
		case "unix-nano":
			return typePrefix("UnixNano")
		case "unix-micro":
			return typePrefix("UnixMicro")
		case "unix-milli":
			return typePrefix("UnixMilli")
		case "decimal":
			return typePrefix("Decimal")
		default:
			return t.Primitive.String()
		}
	case KindArray:
		return t.Item.NamePostfix() + arraySuffix
	case KindAny:
		return "Any"
	case KindPointer:
		return t.PointerTo.NamePostfix() + "Pointer"
	case KindStruct, KindMap, KindAlias, KindInterface, KindGeneric, KindEnum, KindSum, KindStream:
		return t.Name
	default:
		panic(fmt.Sprintf("unexpected kind: %s", t.Kind))
	}
}

// SumTypeName returns the name of the sum variant selector type.
func (t *Type) SumTypeName() string {
	if n := t.SumSpec.TypeName; n != "" {
		return n
	}
	return t.Name + "Type"
}
