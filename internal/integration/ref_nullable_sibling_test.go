package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_ref_nullable_sibling"
)

func requiredPayload(extra string) string {
	base := `"requiredNullable":{"id":1},"arrRequiredNullableFirst":["a"],"arrRequiredPlainAfter":["b"]`
	if extra == "" {
		return "{" + base + "}"
	}
	return "{" + extra + "," + base + "}"
}

func TestRefNullableSibling(t *testing.T) {
	t.Run("OptionalNull", func(t *testing.T) {
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(requiredPayload(`"optionalNullable":null`))))
		require.True(t, v.OptionalNullable.IsSet())
		require.True(t, v.OptionalNullable.IsNull())
	})

	t.Run("PlainRejectsNull", func(t *testing.T) {
		var v api.Payload
		require.Error(t, v.Decode(jx.DecodeStr(requiredPayload(`"plain":null`))))
	})

	t.Run("RequiredNullable", func(t *testing.T) {
		var omitted api.Payload
		require.Error(t, omitted.Decode(jx.DecodeStr(`{"arrRequiredNullableFirst":["a"],"arrRequiredPlainAfter":["b"]}`)))

		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(`{"requiredNullable":null,"arrRequiredNullableFirst":["a"],"arrRequiredPlainAfter":["b"]}`)))
		require.True(t, v.RequiredNullable.IsNull())
	})

	t.Run("AllOfWorkaroundRemainsOptNil", func(t *testing.T) {
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(requiredPayload(`"allOfNullable":null`))))
		require.True(t, v.AllOfNullable.IsSet())
		require.True(t, v.AllOfNullable.IsNull())

		e := jx.Encoder{}
		v.Encode(&e)
		var decoded api.Payload
		require.NoError(t, decoded.Decode(jx.DecodeStr(e.String())))
		require.True(t, decoded.AllOfNullable.IsNull())
	})

	t.Run("RoundTrip", func(t *testing.T) {
		input := requiredPayload(`"optionalNullable":{"id":2},"plain":{"id":3}`)
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(input)))
		require.Equal(t, 2, v.OptionalNullable.Value.ID)
		require.Equal(t, 3, v.Plain.Value.ID)

		e := jx.Encoder{}
		v.Encode(&e)
		var decoded api.Payload
		require.NoError(t, decoded.Decode(jx.DecodeStr(e.String())))
		require.Equal(t, v.OptionalNullable, decoded.OptionalNullable)
		require.Equal(t, v.RequiredNullable, decoded.RequiredNullable)
		require.Equal(t, v.Plain, decoded.Plain)

		nullInput := requiredPayload(`"optionalNullable":null`)
		require.NoError(t, v.Decode(jx.DecodeStr(nullInput)))
		e.Reset()
		v.Encode(&e)
		decoded = api.Payload{}
		require.NoError(t, decoded.Decode(jx.DecodeStr(e.String())))
		require.True(t, decoded.OptionalNullable.IsNull())
	})

	t.Run("ArrayItemsAndAdditionalProperties", func(t *testing.T) {
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(requiredPayload(`"items":[null,{"id":4}],"extra":{"k":null}`))))
		require.Len(t, v.Items, 2)
		require.True(t, v.Items[0].IsNull())
		require.Equal(t, 4, v.Items[1].Value.ID)
		extra, ok := v.Extra.Get()
		require.True(t, ok)
		require.True(t, extra["k"].IsNull())

		var plainItems api.Payload
		require.Error(t, plainItems.Decode(jx.DecodeStr(requiredPayload(`"itemsPlain":[null]`))))

		var plainExtra api.Payload
		require.Error(t, plainExtra.Decode(jx.DecodeStr(requiredPayload(`"extraPlain":{"k":null}`))))
	})

	t.Run("EnumAndRecursion", func(t *testing.T) {
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(requiredPayload(`"colorNullable":null,"colorPlain":"red","node":{"name":"root","next":null}`))))
		require.True(t, v.ColorNullable.IsNull())
		require.Equal(t, api.ColorRed, v.ColorPlain.Value)
		node, ok := v.Node.Get()
		require.True(t, ok)
		require.Nil(t, node.Next)

		var plainColor api.Payload
		require.Error(t, plainColor.Decode(jx.DecodeStr(requiredPayload(`"colorPlain":null`))))
	})

	t.Run("ReferencedArrayAndBytesOrders", func(t *testing.T) {
		var v api.Payload
		require.NoError(t, v.Decode(jx.DecodeStr(requiredPayload(
			`"arrNullableFirst":null,"arrNullableLast":null,"bytesNullableFirst":null,"bytesNullableLast":null`,
		))))
		require.True(t, v.ArrNullableFirst.IsNull())
		require.True(t, v.ArrNullableLast.IsNull())
		require.True(t, v.BytesNullableFirst.IsNull())
		require.True(t, v.BytesNullableLast.IsNull())

		var requiredNull api.Payload
		require.NoError(t, requiredNull.Decode(jx.DecodeStr(
			`{"requiredNullable":{"id":1},"arrRequiredNullableFirst":null,"arrRequiredPlainAfter":["b"]}`,
		)))
		require.Nil(t, requiredNull.ArrRequiredNullableFirst)
	})
}

func TestRefNullableSiblingParams(t *testing.T) {
	var params api.EchoParams
	require.IsType(t, api.OptNilModelB{}, params.Q)
	require.IsType(t, api.OptModelB{}, params.QPlain)
	require.IsType(t, api.OptNilModelB{}, params.XModel)
	require.IsType(t, api.OptModelB{}, params.XModelPlain)
}
