package jsonschema

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/yaml"
	"github.com/stretchr/testify/require"
)

func TestRawSchemaExclusiveBounds(t *testing.T) {
	type bounds struct {
		Min, Max         string
		ExclMin, ExclMax bool
	}
	for _, tt := range []struct {
		name  string
		input string
		want  bounds
	}{
		{"Draft4", `{"minimum": 1, "exclusiveMinimum": true, "maximum": 5}`, bounds{"1", "5", true, false}},
		{"Number", `{"exclusiveMinimum": 0, "exclusiveMaximum": 10.5}`, bounds{"0", "10.5", true, true}},
		{"InclusiveStricter", `{"minimum": 5, "exclusiveMinimum": 1, "maximum": 2, "exclusiveMaximum": 3}`, bounds{"5", "2", false, false}},
		{"ExclusiveStricter", `{"minimum": 1, "exclusiveMinimum": 5, "maximum": 3, "exclusiveMaximum": 2}`, bounds{"5", "2", true, true}},
		{"Equal", `{"minimum": 1, "exclusiveMinimum": 1}`, bounds{"1", "", true, false}},
		{"Negative", `{"exclusiveMinimum": -1e3}`, bounds{"-1e3", "", true, false}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			check := func(t *testing.T, s RawSchema) {
				got := bounds{
					Min:     string(s.Minimum),
					Max:     string(s.Maximum),
					ExclMin: s.ExclusiveMinimum,
					ExclMax: s.ExclusiveMaximum,
				}
				require.Equal(t, tt.want, got)
			}
			t.Run("JSON", func(t *testing.T) {
				var s RawSchema
				require.NoError(t, json.Unmarshal([]byte(tt.input), &s))
				check(t, s)
			})
			t.Run("YAML", func(t *testing.T) {
				var s RawSchema
				require.NoError(t, yaml.Unmarshal([]byte(tt.input), &s))
				check(t, s)
			})
		})
	}
}
