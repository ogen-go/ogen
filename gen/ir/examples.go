package ir

import (
	"slices"
	"strings"

	"github.com/go-faster/jx"
	"github.com/ogen-go/ogen/jsonschema"
)

func (t *Type) Examples() (r []string) {
	schema := t.exampleSchema()
	if schema == nil {
		return nil
	}

	dedup := make(map[string]struct{}, len(schema.Examples))
	for _, example := range schema.Examples {
		if !jx.Valid(example) {
			continue
		}
		k := string(example)
		if k == "null" && !t.acceptsJSONNull() {
			continue
		}
		if _, ok := dedup[k]; ok {
			continue
		}
		dedup[k] = struct{}{}
		// Rewrite CRLF to LF.
		r = append(r, strings.ReplaceAll(k, "\r\n", "\n"))
	}
	slices.Sort(r)
	return r
}

func (t *Type) exampleSchema() *jsonschema.Schema {
	if t == nil {
		return nil
	}
	switch t.Kind {
	case KindGeneric:
		return t.GenericOf.exampleSchema()
	case KindPointer:
		return t.PointerTo.exampleSchema()
	case KindAlias:
		return t.AliasTo.exampleSchema()
	default:
		return t.Schema
	}
}

func (t *Type) acceptsJSONNull() bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KindGeneric:
		return t.GenericVariant.Nullable
	case KindPointer:
		return t.NilSemantic.Null() || t.NilSemantic.Optional()
	case KindArray:
		return t.NilSemantic.Null()
	case KindAlias:
		return t.AliasTo.acceptsJSONNull()
	case KindPrimitive:
		return t.Primitive == Null
	case KindSum:
		if t.Schema != nil && t.Schema.Nullable {
			return true
		}
		for _, variant := range t.SumOf {
			if variant.acceptsJSONNull() {
				return true
			}
		}
	}
	return false
}
