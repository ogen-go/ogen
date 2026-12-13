package ir

import (
	"slices"
	"strings"

	"github.com/go-faster/jx"

	"github.com/ogen-go/ogen/jsonschema"
)

func (t *Type) Examples() (r []string) {
	schema := t.Schema
	inherited := schema == nil
	if inherited {
		schema = t.exampleSchema()
	}
	if schema == nil {
		return nil
	}

	dedup := make(map[string]struct{}, len(schema.Examples))
	for _, example := range schema.Examples {
		if !jx.Valid(example) {
			continue
		}
		k := string(example)
		isNull := strings.TrimSpace(k) == "null"
		if isNull && !t.acceptsJSONNull() || inherited && !isNull {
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
	if t.Schema != nil {
		return t.Schema
	}
	switch t.Kind {
	case KindGeneric:
		return t.GenericOf.exampleSchema()
	case KindPointer:
		return t.PointerTo.exampleSchema()
	case KindAlias:
		return t.AliasTo.exampleSchema()
	}
	return nil
}

func (t *Type) acceptsJSONNull() bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KindGeneric:
		return t.GenericVariant.Nullable ||
			t.GenericOf.IsPointer() && t.GenericOf.NilSemantic.Null() ||
			t.GenericOf.IsNull()
	case KindPointer:
		return t.NilSemantic.Null()
	case KindArray:
		return t.NilSemantic.Null()
	case KindAlias:
		return t.AliasTo.acceptsJSONNull()
	case KindPrimitive:
		return t.Primitive == Null
	case KindSum:
		if !t.SumSpec.TypeDiscriminator {
			return false
		}
		for _, variant := range t.SumOf {
			if variant.IsNull() {
				return true
			}
		}
	}
	return false
}
