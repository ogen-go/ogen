package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_recursive_nullable_allof"
)

func TestRecursiveNullableAllOf(t *testing.T) {
	for _, tt := range []struct {
		name   string
		input  string
		output string
		check  func(t *testing.T, v api.Error)
	}{
		// Nil pointer is null, so omitted field is encoded as null.
		{"Omitted", `{"code":"a"}`, `{"code":"a","cause":null}`, func(t *testing.T, v api.Error) {
			require.Nil(t, v.Cause)
		}},
		{"Null", `{"code":"a","cause":null}`, "", func(t *testing.T, v api.Error) {
			require.Nil(t, v.Cause)
		}},
		{"Nested", `{"code":"a","cause":{"code":"b","cause":null}}`, "", func(t *testing.T, v api.Error) {
			require.NotNil(t, v.Cause)
			cause, ok := v.Cause.Get()
			require.True(t, ok)
			require.Equal(t, "b", cause.Code.Value)
			require.Nil(t, cause.Cause)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var v api.Error
			require.NoError(t, v.Decode(jx.DecodeStr(tt.input)))
			tt.check(t, v)

			want := tt.output
			if want == "" {
				want = tt.input
			}
			e := jx.Encoder{}
			v.Encode(&e)
			require.JSONEq(t, want, e.String())
		})
	}
}
