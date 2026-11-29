package jsonschema

import (
	"fmt"
	"testing"

	"github.com/go-faster/yaml"
	"github.com/stretchr/testify/require"
)

func Test_convertYAMLtoRawJSON(t *testing.T) {
	mustNode := func(s string) *yaml.Node {
		var n yaml.Node
		if err := yaml.Unmarshal([]byte(s), &n); err != nil {
			t.Fatal(err)
			return nil
		}
		return &n
	}
	tests := []struct {
		node    *yaml.Node
		want    string
		wantErr bool
	}{
		{mustNode(`1`), `1`, false},
		{mustNode(`"foo"`), `"foo"`, false},
		{mustNode(`foo: bar`), `{"foo": "bar"}`, false},
		{mustNode(`foo: [1, 2, 3]`), `{"foo": [1, 2, 3]}`, false},
		{mustNode(`10: foo`), `{"10": "foo"}`, false},
		{&yaml.Node{
			Kind: yaml.MappingNode,
			Tag:  "!!map",
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!int", Value: "10"},
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "foo"},
			},
		}, `{"10": "foo"}`, false},
		// YAML 1.2: only true and false are booleans.
		{mustNode(`[ON, OFF, yes, no, y, n, true, False]`), `["ON", "OFF", "yes", "no", "y", "n", true, false]`, false},
		{mustNode(`[null, ~, ""]`), `[null, null, ""]`, false},
		{mustNode(`[1.5, -2, 12345678901234567890123, 1e10, 0x1F, 0o17]`), `[1.5, -2, 12345678901234567890123, 1e10, 31, 15]`, false},
		{mustNode(`[2001-12-14, "1", !custom foo]`), `["2001-12-14", "1", "foo"]`, false},
		{mustNode("a: &a {x: 1, y: 2}\nb: *a"), `{"a": {"x": 1, "y": 2}, "b": {"x": 1, "y": 2}}`, false},
		{mustNode("base: &b {x: 1, y: 2}\nother: &o {y: 3, z: 4}\nv: {<<: [*b, *o], x: 0}"),
			`{"base": {"x": 1, "y": 2}, "other": {"y": 3, "z": 4}, "v": {"x": 0, "y": 2, "z": 4}}`, false},
		{mustNode(`[.inf]`), ``, true},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test%d", i+1), func(t *testing.T) {
			a := require.New(t)

			got, err := convertYAMLtoRawJSON(tt.node)
			if tt.wantErr {
				a.Error(err)
				return
			}
			a.NoError(err)
			a.JSONEq(tt.want, string(got))
		})
	}
}
