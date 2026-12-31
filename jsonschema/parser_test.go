package jsonschema

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/go-faster/errors"
	"github.com/go-faster/yaml"
	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/jsonpointer"
	"github.com/ogen-go/ogen/location"
)

type components map[string]*RawSchema

func (c components) ResolveReference(ref string) (*RawSchema, error) {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return nil, errors.Errorf("invalid schema reference %q", ref)
	}

	name := strings.TrimPrefix(ref, prefix)
	s, ok := c[name]
	if !ok {
		return nil, errors.New("schema not found")
	}

	return s, nil
}

func testCtx() *jsonpointer.ResolveCtx {
	return jsonpointer.NewResolveCtx(&url.URL{Path: "/root.json"}, jsonpointer.DefaultDepthLimit)
}

func TestSchemaSimple(t *testing.T) {
	parser := NewParser(Settings{})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name:   "id",
				Schema: &RawSchema{Type: "integer"},
			},
			{
				Name:   "name",
				Schema: &RawSchema{Type: "string"},
			},
		},
		Required: []string{"id", "name"},
	}, testCtx())
	require.NoError(t, err)

	expect := &Schema{
		Type:     Object,
		Required: []string{"id", "name"},
		Properties: []Property{
			{
				Name:     "id",
				Schema:   &Schema{Type: Integer},
				Required: true,
			},
			{
				Name:     "name",
				Schema:   &Schema{Type: String},
				Required: true,
			},
		},
	}

	require.Equal(t, expect, out)
}

func TestSchemaRecursive(t *testing.T) {
	components := components{
		"Pet": {
			Type: "object",
			Properties: []RawProperty{
				{
					Name:   "id",
					Schema: &RawSchema{Type: "integer"},
				},
				{
					Name:   "name",
					Schema: &RawSchema{Type: "string"},
				},
				{
					Name: "friends",
					Schema: &RawSchema{
						Type: "array",
						Items: &RawItems{
							Item: &RawSchema{
								Ref: "#/components/schemas/Pet",
							},
						},
					},
				},
			},
			Required: []string{"id", "name", "friends"},
		},
	}

	pet := &Schema{
		Type:     Object,
		Required: []string{"id", "name", "friends"},
		Ref:      Ref{Loc: "/root.json", Ptr: "#/components/schemas/Pet"},
	}
	pet.Properties = []Property{
		{
			Name:     "id",
			Schema:   &Schema{Type: Integer},
			Required: true,
		},
		{
			Name:     "name",
			Schema:   &Schema{Type: String},
			Required: true,
		},
		{
			Name: "friends",
			Schema: &Schema{
				Type: Array,
				Item: pet,
			},
			Required: true,
		},
	}

	expectRefcache := map[jsonpointer.RefKey]*Schema{
		{Loc: "/root.json", Ptr: "#/components/schemas/Pet"}: {
			Type:     Object,
			Ref:      Ref{Loc: "/root.json", Ptr: "#/components/schemas/Pet"},
			Required: []string{"id", "name", "friends"},
			Properties: []Property{
				{
					Name:     "id",
					Schema:   &Schema{Type: Integer},
					Required: true,
				},
				{
					Name:     "name",
					Schema:   &Schema{Type: String},
					Required: true,
				},
				{
					Name: "friends",
					Schema: &Schema{
						Type: Array,
						Item: pet,
					},
					Required: true,
				},
			},
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Ref: "#/components/schemas/Pet",
	}, testCtx())
	require.NoError(t, err)
	require.Equal(t, expectRefcache, parser.refcache)
	require.Equal(t, pet, out)
}

func TestSchemaInfiniteRecursion(t *testing.T) {
	testCases := []RawSchema{
		{
			Type: "object",
			Ref:  "#/components/schemas/Type",
		},
	}

	for _, cse := range testCases {
		components := components{
			"Type": &cse,
		}
		parser := NewParser(Settings{
			Resolver: components,
		})
		_, err := parser.Parse(&RawSchema{
			Ref: "#/components/schemas/Type",
		}, testCtx())
		require.Error(t, err)
	}
}

func TestSchemaRefToRef(t *testing.T) {
	// This regression test checks ref-to-ref handling.
	//
	// Such schema caused a false-positive infinite recursion error before.
	components := components{
		"first": {
			Ref: "#/components/schemas/second",
		},
		"second": {
			Ref: "#/components/schemas/third",
		},
		"third": {
			Ref: "#/components/schemas/actual",
		},
		"actual": {
			Type: "integer",
		},
		"referer": {
			Type: "object",
			Properties: RawProperties{
				{"Ref1", &RawSchema{Ref: "#/components/schemas/first"}},
				{"Ref2", &RawSchema{Ref: "#/components/schemas/first"}},
				{"Ref3", &RawSchema{Ref: "#/components/schemas/second"}},
			},
		},
	}
	parser := NewParser(Settings{
		Resolver: components,
	})
	_, err := parser.Parse(&RawSchema{
		Ref: "#/components/schemas/referer",
	}, testCtx())
	require.NoError(t, err)
}

func TestSchemaSideEffects(t *testing.T) {
	expectSide := []*Schema{
		{
			Type:     Object,
			Required: []string{"name", "id", "age"},
			Properties: []Property{
				{
					Name:     "name",
					Schema:   &Schema{Type: String},
					Required: true,
				},
				{
					Name:     "age",
					Schema:   &Schema{Type: Integer},
					Required: true,
				},
				{
					Name:     "id",
					Schema:   &Schema{Type: Integer},
					Required: true,
				},
			},
		},
	}

	expect := &Schema{
		Type:     Object,
		Required: []string{"id", "name", "owner"},
		Properties: []Property{
			{
				Name:     "name",
				Schema:   &Schema{Type: String},
				Required: true,
			},
			{
				Name:     "owner",
				Schema:   expectSide[0],
				Required: true,
			},
		},
	}

	parser := NewParser(Settings{})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name:   "name",
				Schema: &RawSchema{Type: "string"},
			},
			{
				Name: "owner",
				Schema: &RawSchema{
					Type: "object",
					Properties: []RawProperty{
						{
							Name:   "name",
							Schema: &RawSchema{Type: "string"},
						},
						{
							Name:   "age",
							Schema: &RawSchema{Type: "integer"},
						},
						{
							Name:   "id",
							Schema: &RawSchema{Type: "integer"},
						},
					},
					Required: []string{"name", "id", "age"},
				},
			},
		},
		Required: []string{"id", "name", "owner"},
	}, testCtx())

	require.NoError(t, err)
	require.Equal(t, expect, out)
}

func TestSchemaRefNullableSibling(t *testing.T) {
	components := components{
		"ModelB": {
			Type: "object",
			Properties: []RawProperty{
				{
					Name:   "id",
					Schema: &RawSchema{Type: "integer"},
				},
			},
			Required: []string{"id"},
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name: "propA",
				Schema: &RawSchema{
					Ref:      "#/components/schemas/ModelB",
					Nullable: true,
				},
			},
			{
				Name: "propB",
				Schema: &RawSchema{
					Ref: "#/components/schemas/ModelB",
				},
			},
		},
	}, testCtx())
	require.NoError(t, err)

	cached, ok := parser.refcache[jsonpointer.RefKey{Loc: "/root.json", Ptr: "#/components/schemas/ModelB"}]
	require.True(t, ok)
	require.False(t, cached.Nullable, "cached component must stay non-nullable")

	propA := out.Properties[0].Schema
	propB := out.Properties[1].Schema
	require.True(t, propA.Nullable, "$ref with nullable: true sibling must be nullable")
	require.False(t, propB.Nullable, "plain $ref to the same component must stay non-nullable")
	require.NotSame(t, cached, propA, "nullable sibling must copy the cached schema")
	require.Same(t, cached, propB, "plain $ref must reuse the cached schema")
}

func TestSchemaRefAlreadyNullableComponent(t *testing.T) {
	components := components{
		"NullableStr": {
			Type:     "string",
			Nullable: true,
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name: "value",
				Schema: &RawSchema{
					Ref: "#/components/schemas/NullableStr",
				},
			},
		},
	}, testCtx())
	require.NoError(t, err)

	cached, ok := parser.refcache[jsonpointer.RefKey{Loc: "/root.json", Ptr: "#/components/schemas/NullableStr"}]
	require.True(t, ok)
	require.True(t, cached.Nullable)
	require.True(t, out.Properties[0].Schema.Nullable, "plain $ref to a nullable component must stay nullable")
	require.Same(t, cached, out.Properties[0].Schema)
}

func TestSchemaRefNullableSiblingDefault(t *testing.T) {
	components := components{
		"Str": {
			Type: "string",
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name: "first",
				Schema: &RawSchema{
					Ref:      "#/components/schemas/Str",
					Nullable: true,
					Default:  Default(`"hello"`),
				},
			},
			{
				Name: "second",
				Schema: &RawSchema{
					Ref: "#/components/schemas/Str",
				},
			},
		},
	}, testCtx())
	require.NoError(t, err)

	cached, ok := parser.refcache[jsonpointer.RefKey{Loc: "/root.json", Ptr: "#/components/schemas/Str"}]
	require.True(t, ok)
	require.False(t, cached.Nullable, "cached component must stay non-nullable")
	require.False(t, cached.DefaultSet, "cached component must not inherit the sibling default")

	first := out.Properties[0].Schema
	require.NotSame(t, cached, first, "nullable+default siblings must share a single shallow copy")
	require.True(t, first.Nullable)
	require.True(t, first.DefaultSet)
	require.Equal(t, "hello", first.Default)

	second := out.Properties[1].Schema
	require.Same(t, cached, second)
	require.False(t, second.Nullable)
	require.False(t, second.DefaultSet)
}

func TestSchemaRefNullableSiblingEnum(t *testing.T) {
	components := components{
		"Color": {
			Type: "string",
			Enum: Enum{[]byte(`"red"`), []byte(`"green"`)},
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name: "nullableColor",
				Schema: &RawSchema{
					Ref:      "#/components/schemas/Color",
					Nullable: true,
				},
			},
			{
				Name: "plainColor",
				Schema: &RawSchema{
					Ref: "#/components/schemas/Color",
				},
			},
		},
	}, testCtx())
	require.NoError(t, err)

	cached, ok := parser.refcache[jsonpointer.RefKey{Loc: "/root.json", Ptr: "#/components/schemas/Color"}]
	require.True(t, ok)
	require.False(t, cached.Nullable, "cached enum component must stay non-nullable")

	nullableColor := out.Properties[0].Schema
	plainColor := out.Properties[1].Schema
	require.True(t, nullableColor.Nullable)
	require.NotSame(t, cached, nullableColor)
	require.Equal(t, cached.Enum, nullableColor.Enum)
	require.False(t, plainColor.Nullable)
	require.Same(t, cached, plainColor)
}

func TestSchemaReferencedArray(t *testing.T) {
	components := components{
		"Pets": {
			Type: "array",
			Items: &RawItems{
				Item: &RawSchema{
					Type: "string",
				},
			},
		},
	}

	pets := &Schema{
		Type: Array,
		Ref:  Ref{Loc: "/root.json", Ptr: "#/components/schemas/Pets"},
		Item: &Schema{Type: String},
	}

	expectRefcache := map[jsonpointer.RefKey]*Schema{
		{Loc: "/root.json", Ptr: "#/components/schemas/Pets"}: pets,
	}

	expect := &Schema{
		Type:     Object,
		Required: []string{"pets"},
		Properties: []Property{
			{
				Name:     "pets",
				Schema:   pets,
				Required: true,
			},
		},
	}

	parser := NewParser(Settings{
		Resolver: components,
	})

	out, err := parser.Parse(&RawSchema{
		Type: "object",
		Properties: []RawProperty{
			{
				Name: "pets",
				Schema: &RawSchema{
					Ref: "#/components/schemas/Pets",
				},
			},
		},
		Required: []string{"pets"},
	}, testCtx())

	require.NoError(t, err)
	require.Equal(t, expectRefcache, parser.refcache)
	require.Equal(t, expect, out)
}

func TestSchemaExtensions(t *testing.T) {
	tests := []struct {
		raw       string
		expect    *Schema
		expectErr bool
	}{
		{
			`{"type": "string", "x-ogen-name": "Foo"}`,
			&Schema{
				Type:      String,
				XOgenName: "Foo",
			},
			false,
		},
		// Unexported type name.
		{`{"type": "string", "x-ogen-name": "foo"}`, nil, true},
		// Invalid type.
		{`{"type": "string", "x-ogen-name": {}}`, nil, true},
		{
			`{"type": "string", "x-ogen-time-format": "2006-01-02T15:04:05.999999999Z07:00"}`,
			&Schema{
				Type:            String,
				XOgenTimeFormat: "2006-01-02T15:04:05.999999999Z07:00",
			},
			false,
		},
		{
			`{"type": "string", "x-ogen-type": "github.com/google/uuid.UUID"}`,
			&Schema{
				Type:      String,
				XOgenType: "github.com/google/uuid.UUID",
			},
			false,
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test%d", i+1), func(t *testing.T) {
			a := require.New(t)
			data := []byte(tt.raw)

			var raw RawSchema
			a.NoError(yaml.Unmarshal(data, &raw))

			const filename = "test.yaml"
			out, err := NewParser(Settings{
				File: location.NewFile(filename, filename, data),
			}).Parse(&raw, testCtx())
			if tt.expectErr {
				a.Error(err)
				return
			}
			a.NoError(err)
			// Zero locator to simplify comparison.
			out.Pointer = location.Pointer{}
			a.Equal(tt.expect, out)
		})
	}
}

func TestInvalidMultipleOf(t *testing.T) {
	values := []int{0, -1, -10}
	parser := NewParser(Settings{
		Resolver: components{},
	})
	for _, typ := range []string{
		"integer",
		"number",
	} {
		t.Run(typ, func(t *testing.T) {
			for _, v := range values {
				_, err := parser.Parse(&RawSchema{
					Type:       typ,
					MultipleOf: strconv.AppendInt(nil, int64(v), 10),
				}, testCtx())
				require.Errorf(t, err, "%d", v)
			}
		})
		_, err := parser.Parse(&RawSchema{
			Type:       typ,
			MultipleOf: []byte("true"),
		}, testCtx())
		require.Error(t, err)
	}
}

func TestSchema_MinMaxObjectProp(t *testing.T) {
	var minLength, maxLength uint64 = 1, 2

	parser := NewParser(Settings{})

	out, err := parser.Parse(&RawSchema{
		Type:      "object",
		MinLength: &minLength,
		MaxLength: &maxLength,
	}, testCtx())
	require.NoError(t, err)

	expect := &Schema{
		Type:      Object,
		MinLength: &minLength,
		MaxLength: &maxLength,
	}

	require.Equal(t, expect, out)
}

func TestSchemaConst(t *testing.T) {
	tests := []struct {
		name      string
		raw       *RawSchema
		expect    *Schema
		expectErr bool
	}{
		{
			name: "integer const",
			raw: &RawSchema{
				Type:  "integer",
				Const: []byte("400"),
			},
			expect: &Schema{
				Type:     Integer,
				Const:    int64(400),
				ConstSet: true,
			},
			expectErr: false,
		},
		{
			name: "string const",
			raw: &RawSchema{
				Type:  "string",
				Const: []byte(`"hello"`),
			},
			expect: &Schema{
				Type:     String,
				Const:    "hello",
				ConstSet: true,
			},
			expectErr: false,
		},
		{
			name: "boolean const",
			raw: &RawSchema{
				Type:  "boolean",
				Const: []byte("true"),
			},
			expect: &Schema{
				Type:     Boolean,
				Const:    true,
				ConstSet: true,
			},
			expectErr: false,
		},
		{
			name: "number const",
			raw: &RawSchema{
				Type:  "number",
				Const: []byte("3.14"),
			},
			expect: &Schema{
				Type:     Number,
				Const:    float64(3.14),
				ConstSet: true,
			},
			expectErr: false,
		},
		{
			name: "invalid const",
			raw: &RawSchema{
				Type:  "integer",
				Const: []byte("invalid"),
			},
			expect:    nil,
			expectErr: true,
		},
	}

	parser := NewParser(Settings{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := parser.Parse(tt.raw, testCtx())
			if tt.expectErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			// Zero locator to simplify comparison.
			out.Pointer = location.Pointer{}
			require.Equal(t, tt.expect, out)
		})
	}
}

func TestInferJSONType(t *testing.T) {
	tests := []struct {
		raw       string
		expect    string
		expectErr bool
	}{
		{`"foo"`, "string", false},
		{`10`, "number", false},
		{`3.14`, "number", false},
		{`true`, "boolean", false},
		{`false`, "boolean", false},
		{`null`, "", true},
		{`{}`, "", true},
		{`[]`, "", true},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test%d", i+1), func(t *testing.T) {
			typ, err := inferJSONType([]byte(tt.raw))
			if tt.expectErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expect, typ)
		})
	}
}

func TestSchemaInferTypes(t *testing.T) {
	tests := []struct {
		name   string
		raw    *RawSchema
		expect *Schema
	}{
		{
			name: "boolean default",
			raw:  &RawSchema{Default: []byte("true")},
			expect: &Schema{
				Type:       Boolean,
				Default:    true,
				DefaultSet: true,
			},
		},
		{
			name: "boolean enum",
			raw:  &RawSchema{Enum: Enum{[]byte("true"), []byte("false")}},
			expect: &Schema{
				Type: Boolean,
				Enum: []any{true, false},
			},
		},
		{
			name: "string default",
			raw:  &RawSchema{Default: []byte(`"foo"`)},
			expect: &Schema{
				Type:       String,
				Default:    "foo",
				DefaultSet: true,
			},
		},
		{
			name: "number default",
			raw:  &RawSchema{Default: []byte("10")},
			expect: &Schema{
				Type:       Number,
				Default:    int64(10),
				DefaultSet: true,
			},
		},
	}

	parser := NewParser(Settings{InferTypes: true})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := parser.Parse(tt.raw, testCtx())
			require.NoError(t, err)
			require.Equal(t, tt.expect, out)
		})
	}
}

func TestSchemaInferTypesComposed(t *testing.T) {
	// Default of composed schema may be of any subschema type, so type is
	// not inferred from it.
	raw := &RawSchema{
		AnyOf: []*RawSchema{
			{Type: "array", Items: &RawItems{Item: &RawSchema{Type: "string"}}},
			{Type: "null"},
		},
		Default: []byte(`["c"]`),
	}

	parser := NewParser(Settings{InferTypes: true})
	out, err := parser.Parse(raw, testCtx())
	require.NoError(t, err)
	require.Equal(t, SchemaType(""), out.Type)
	require.Len(t, out.AnyOf, 2)
	require.True(t, out.DefaultSet)
	require.Equal(t, []any{"c"}, out.Default)
}
