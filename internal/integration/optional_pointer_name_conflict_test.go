package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_optional_pointer_name_conflict"
)

func TestOptionalPointerNameConflict(t *testing.T) {
	type decodeEncoder interface {
		Decode(d *jx.Decoder) error
		Encode(e *jx.Encoder)
	}
	check := func(input string, got, want decodeEncoder) func(t *testing.T) {
		return func(t *testing.T) {
			require.NoError(t, got.Decode(jx.DecodeStr(input)))
			require.Equal(t, want, got)

			var e jx.Encoder
			got.Encode(&e)
			require.JSONEq(t, input, e.String())
		}
	}

	for _, tt := range []struct {
		input string
		obj   api.OptObj
	}{
		{`{}`, api.OptObj{}},
		{`{"obj":null}`, api.NewOptObj(nil)},
		{`{"obj":{}}`, api.NewOptObj(&api.Obj{})},
	} {
		t.Run("Nullable"+tt.input, check(tt.input, new(api.Nullable), &api.Nullable{Obj: tt.obj}))
		t.Run("NotNullable"+tt.input, check(tt.input, new(api.NotNullable), &api.NotNullable{Obj: tt.obj}))
	}

	node := api.NewOptNode(api.Node{Name: api.NewOptString("a")})
	t.Run("Node", check(`{"next":{"next":null,"name":"a"}}`, new(api.Node), &api.Node{Next: &node}))
	t.Run("Holder", check(`{"node":{"next":null,"name":"a"}}`, new(api.Holder), &api.Holder{Node: node}))
}
