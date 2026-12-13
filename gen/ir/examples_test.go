package ir

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/jsonschema"
)

func TestExamplesJSONNull(t *testing.T) {
	nullableObjectSchema := &jsonschema.Schema{
		Type:     jsonschema.Object,
		Nullable: true,
		Examples: []jsonschema.Example{jsonschema.Example(`null`)},
	}

	baseStruct := &Type{
		Kind:   KindStruct,
		Schema: nullableObjectSchema,
	}
	require.Empty(t, baseStruct.Examples())

	nullableStruct := Generic("Object", baseStruct, GenericVariant{Nullable: true})
	require.Equal(t, []string{"null"}, nullableStruct.Examples())

	optionalStruct := Generic("Object", baseStruct, GenericVariant{Optional: true})
	require.Empty(t, optionalStruct.Examples())

	nullablePrimitiveSchema := &jsonschema.Schema{
		Type:     jsonschema.String,
		Nullable: true,
		Examples: []jsonschema.Example{jsonschema.Example(`null`)},
	}
	basePrimitive := Primitive(String, nullablePrimitiveSchema)
	require.Empty(t, basePrimitive.Examples())

	nullablePrimitive := Generic("String", basePrimitive, GenericVariant{Nullable: true})
	require.Equal(t, []string{"null"}, nullablePrimitive.Examples())

	nullablePointer := Pointer(baseStruct, NilOptional)
	require.Equal(t, []string{"null"}, nullablePointer.Examples())
}
