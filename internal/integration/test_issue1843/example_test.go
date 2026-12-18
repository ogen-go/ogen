package api

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/json"
)

func TestNullExampleRoundTrip(t *testing.T) {
	t.Run("object", func(t *testing.T) {
		var value OptGetExampleOKMeta
		require.NoError(t, value.Decode(jx.DecodeStr("null")))
		require.True(t, value.Set)
		require.Nil(t, value.Value)

		var e jx.Encoder
		value.Encode(&e)
		require.Equal(t, "null", string(e.Bytes()))
	})
	t.Run("date-time", func(t *testing.T) {
		var value OptNilDateTime
		require.NoError(t, value.Decode(jx.DecodeStr("null"), json.DecodeDateTime))
		require.True(t, value.Set)
		require.True(t, value.Null)

		var e jx.Encoder
		value.Encode(&e, json.EncodeDateTime)
		require.Equal(t, "null", string(e.Bytes()))
	})
}
