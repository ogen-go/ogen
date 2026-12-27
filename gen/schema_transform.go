package gen

import (
	"cmp"
	"slices"

	"github.com/ogen-go/ogen/jsonschema"
)

func transformSchema(schema *jsonschema.Schema) *jsonschema.Schema {
	if schema == nil {
		return nil
	}
	schema = transformSingleOneOf(schema)
	schema = transformNullableUnionType(schema)
	return schema
}

// transformSingleOneOf detects and handles single oneOf patterns.
//
// single oneOf pattern is:
//
//	oneOf:
//	  - <schema>
//
// if such pattern is detected, this function will return the inner schema.
func transformSingleOneOf(schema *jsonschema.Schema) *jsonschema.Schema {
	if schema.Discriminator == nil && len(schema.OneOf) == 1 {
		return schema.OneOf[0]
	}
	return schema
}

// transformNullableUnionType detects and handles nullable oneOf/anyOf patterns.
//
// nullable oneOf pattern is:
//
//	oneOf:
//	  - type: "null"
//	  - <schema>
//
// or
//
//	anyOf:
//	  - type: "null"
//	  - <schema>
//
// if such pattern is detected, this function will return a Nulllable version of the inner schema.
func transformNullableUnionType(schema *jsonschema.Schema) *jsonschema.Schema {
	if schema == nil {
		return nil
	}

	var schemas []*jsonschema.Schema

	switch {
	case len(schema.AnyOf) == 2:
		schemas = schema.AnyOf
	case len(schema.OneOf) == 2:
		schemas = schema.OneOf
	default:
		return schema
	}

	var nullSchema, nonNullSchema *jsonschema.Schema
	for _, s := range schemas {
		if s != nil {
			if s.Type == jsonschema.Null {
				nullSchema = s
			} else {
				nonNullSchema = s
			}
		}
	}

	// If we didn't find exactly one null and one non-null variant, don't handle
	if nullSchema == nil || nonNullSchema == nil {
		return schema
	}

	// Return nullable version of the underlined schema.
	// Make a shallow copy to avoid mutating the original schema.
	nullableSchema := *nonNullSchema
	nullableSchema.Nullable = true
	return &nullableSchema
}

// transformAnnotatedEnum returns an equivalent enum schema for oneOf/anyOf of const variants of the same primitive type.
func transformAnnotatedEnum(schema *jsonschema.Schema) *jsonschema.Schema {
	if schema == nil ||
		schema.Discriminator != nil ||
		schema.ConstSet ||
		len(schema.Enum) > 0 ||
		len(schema.AllOf) > 0 {
		return schema
	}

	var variants []*jsonschema.Schema
	switch {
	case len(schema.AnyOf) == 0:
		variants = schema.OneOf
	case len(schema.OneOf) == 0:
		variants = schema.AnyOf
	}

	enum := *schema
	enum.OneOf, enum.AnyOf = nil, nil
	for _, variant := range variants {
		if variant == nil {
			return schema
		}
		if isNullVariant(variant) {
			enum.Nullable = true
			continue
		}
		if !isConstVariant(variant) || slices.Contains(enum.Enum, variant.Const) {
			return schema
		}

		variantType := cmp.Or(variant.Type, schema.Type)
		variantFormat := cmp.Or(variant.Format, schema.Format)
		if len(enum.Enum) == 0 {
			enum.Type, enum.Format = variantType, variantFormat
		}
		if enum.Type != variantType || enum.Format != variantFormat {
			return schema
		}

		enum.Nullable = enum.Nullable || variant.Nullable
		enum.Enum = append(enum.Enum, variant.Const)
		enum.EnumDescriptions = append(enum.EnumDescriptions, variant.Description)
	}

	if len(enum.Enum) < 2 || (schema.Type != jsonschema.Empty && schema.Type != enum.Type) {
		return schema
	}

	switch enum.Type {
	case jsonschema.String, jsonschema.Integer, jsonschema.Number, jsonschema.Boolean:
		return &enum
	default:
		return schema
	}
}

func isNullVariant(s *jsonschema.Schema) bool {
	return s.Type == jsonschema.Null || (s.ConstSet && s.Const == nil)
}

// isConstVariant reports whether const is the only constraint of the schema, besides type and format.
func isConstVariant(s *jsonschema.Schema) bool {
	switch s.Const.(type) {
	case string, int64, float64, bool:
	default:
		return false
	}

	rest := *s
	rest.ConstSet = false
	rest.Format = ""
	return len(s.AllOf) == 0 && !hasSiblingConstraints(&rest)
}
