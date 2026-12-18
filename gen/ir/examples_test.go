package ir

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/jsonschema"
)

func TestExamplesJSONNull(t *testing.T) {
	schema := &jsonschema.Schema{
		Type:     jsonschema.Object,
		Nullable: true,
		Examples: []jsonschema.Example{jsonschema.Example(" \nnull\t"), jsonschema.Example(`{}`)},
	}
	base := &Type{Kind: KindStruct, Schema: schema}
	nullablePointer := Pointer(base, NilNull)
	optionalPointer := Pointer(base, NilOptional)
	nullable := Generic("Object", base, GenericVariant{Nullable: true})
	optionalNullable := Generic("Object", nullablePointer, GenericVariant{Optional: true})
	optional := Generic("Object", base, GenericVariant{Optional: true})
	alias := Alias("Object", base)
	fieldSum := &Type{Kind: KindSum, Schema: schema, SumSpec: SumSpec{Discriminator: "type"}}
	nullSum := &Type{
		Kind:    KindSum,
		Schema:  schema,
		SumSpec: SumSpec{TypeDiscriminator: true},
		SumOf:   []*Type{base, Primitive(Null, nil)},
	}

	tests := []struct {
		name string
		typ  *Type
		want []string
	}{
		{"base", base, []string{`{}`}},
		{"nullable", nullable, []string{" \nnull\t"}},
		{"optional nullable", optionalNullable, []string{" \nnull\t"}},
		{"optional", optional, nil},
		{"nullable pointer", nullablePointer, []string{" \nnull\t"}},
		{"optional pointer", optionalPointer, nil},
		{"alias", alias, nil},
		{"field discriminator", fieldSum, []string{`{}`}},
		{"null sum", nullSum, []string{" \nnull\t", `{}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.typ.Examples())
		})
	}
}

func TestExamplesNullablePrimitive(t *testing.T) {
	schema := &jsonschema.Schema{
		Type:     jsonschema.String,
		Nullable: true,
		Examples: []jsonschema.Example{jsonschema.Example(`null`), jsonschema.Example(`"value"`)},
	}
	base := Primitive(String, schema)
	nullable := Generic("String", base, GenericVariant{Nullable: true})

	require.Equal(t, []string{`"value"`}, base.Examples())
	require.Equal(t, []string{`null`}, nullable.Examples())
}
