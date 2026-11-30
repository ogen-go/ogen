package integration

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/sample_api"
)

func TestOptStdJSON(t *testing.T) {
	type wrapper struct {
		Opt    api.OptString    `json:"opt"`
		OptNil api.OptNilString `json:"opt_nil"`
	}
	for _, tt := range []struct {
		name  string
		value wrapper
		json  string
	}{
		{"Unset", wrapper{}, `{"opt":null,"opt_nil":null}`},
		{"Set", wrapper{
			Opt:    api.NewOptString("foo"),
			OptNil: api.NewOptNilString("bar"),
		}, `{"opt":"foo","opt_nil":"bar"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.value)
			require.NoError(t, err)
			require.JSONEq(t, tt.json, string(data))

			var got wrapper
			require.NoError(t, json.Unmarshal(data, &got))
			require.Equal(t, tt.value.Opt, got.Opt)
			require.Equal(t, tt.value.OptNil.Value, got.OptNil.Value)
		})
	}
	t.Run("Null", func(t *testing.T) {
		var got wrapper
		require.NoError(t, json.Unmarshal([]byte(`{"opt_nil":null}`), &got))
		require.True(t, got.OptNil.IsNull())
	})
}
