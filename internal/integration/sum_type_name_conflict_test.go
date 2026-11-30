package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_sum_type_name_conflict"
)

func TestSumTypeNameConflict(t *testing.T) {
	for _, tt := range []struct {
		input string
		typ   api.FooType2
	}{
		{`{"type":"A","x":"foo"}`, api.AFoo},
		{`{"type":"B","y":1}`, api.BFoo},
	} {
		t.Run(tt.input, func(t *testing.T) {
			var v api.Foo
			require.NoError(t, v.Decode(jx.DecodeStr(tt.input)))
			require.Equal(t, tt.typ, v.Type)

			var e jx.Encoder
			v.Encode(&e)
			require.JSONEq(t, tt.input, e.String())
		})
	}
}
