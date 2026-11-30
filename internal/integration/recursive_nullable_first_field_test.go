package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_recursive_nullable_first_field"
)

func TestRecursiveNullableFirstField(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		value api.Holder
	}{
		{"Empty", `{}`, api.Holder{}},
		{"Null", `{"node":{"next":null,"name":"a"}}`, api.Holder{
			Node: api.NewOptNode(api.Node{Name: api.NewOptString("a")}),
		}},
		{"Nested", `{"node":{"next":{"next":null,"name":"b"},"name":"a"}}`, api.Holder{
			Node: api.NewOptNode(api.Node{
				Next: &api.OptNode{Value: api.Node{Name: api.NewOptString("b")}, Set: true},
				Name: api.NewOptString("a"),
			}),
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got api.Holder
			require.NoError(t, got.Decode(jx.DecodeStr(tt.input)))
			require.Equal(t, tt.value, got)

			var e jx.Encoder
			got.Encode(&e)
			require.JSONEq(t, tt.input, e.String())
		})
	}
}
