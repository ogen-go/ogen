package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_unique_items_complex"
)

func TestUniqueItemsComplex(t *testing.T) {
	for _, tt := range []struct {
		name   string
		unique string
		dup    string
	}{
		{
			"Structs",
			`{"structs": [
				{"name": "a", "tags": ["x"], "labels": {"k": ["1"]}, "children": {"c": {"values": [1]}}, "bytes": "AQ=="},
				{"name": "a", "tags": ["x"], "labels": {"k": ["1"]}, "children": {"c": {"values": [2]}}, "bytes": "AQ=="}
			]}`,
			`{"structs": [
				{"name": "a", "tags": ["x"], "labels": {"k": ["1"]}, "children": {"c": {"values": [1]}}, "bytes": "AQ=="},
				{"name": "a", "tags": ["x"], "labels": {"k": ["1"]}, "children": {"c": {"values": [1]}}, "bytes": "AQ=="}
			]}`,
		},
		{
			"Maps",
			`{"maps": [{"a": 1}, {"a": 2}, {"b": 1}]}`,
			`{"maps": [{"a": 1, "b": 2}, {"b": 2, "a": 1}]}`,
		},
		{
			"Sums",
			`{"sums": ["a", {"values": [1]}, {"values": [2]}]}`,
			`{"sums": ["a", {"values": [1]}, {"values": [1]}]}`,
		},
		{
			"Aliases",
			`{"aliases": [["a"], ["a", "b"], ["b", "a"]]}`,
			`{"aliases": [["a", "b"], ["a"], ["a", "b"]]}`,
		},
		{
			"Arrays",
			`{"arrays": [[1], [1, 2], []]}`,
			`{"arrays": [[1, 2], [1, 2]]}`,
		},
		{
			"Anys",
			`{"anys": [1, "1", {"a": 1}]}`,
			`{"anys": [{"a": 1}, {"a": 1}]}`,
		},
		{
			"Nodes",
			`{"nodes": [{"value": "a", "next": {"value": "b"}}, {"value": "a", "next": {"value": "c"}}]}`,
			`{"nodes": [{"value": "a", "next": {"value": "b"}}, {"value": "a", "next": {"value": "b"}}]}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			decode := func(t *testing.T, input string) api.Payload {
				t.Helper()
				var p api.Payload
				require.NoError(t, p.Decode(jx.DecodeStr(input)))
				return p
			}

			unique := decode(t, tt.unique)
			require.NoError(t, unique.Validate())

			dup := decode(t, tt.dup)
			require.ErrorContains(t, dup.Validate(), "duplicate item")
		})
	}
}
