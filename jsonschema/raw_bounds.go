package jsonschema

import (
	"bytes"
	"encoding/json"
	"math/big"
	"slices"

	"github.com/go-faster/errors"
	"github.com/go-faster/yaml"
)

// RawBound is a value of exclusiveMinimum or exclusiveMaximum.
//
// It is a boolean in OpenAPI 3.0 (JSON Schema draft 4) and a number
// in OpenAPI 3.1 (JSON Schema 2020-12).
type RawBound struct {
	Bool bool
	// Num is set if the bound is a number.
	Num Num
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *RawBound) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && (data[0] == 't' || data[0] == 'f' || data[0] == 'n') {
		var v *bool
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*b = RawBound{Bool: v != nil && *v}
		return nil
	}
	var n Num
	if err := n.UnmarshalJSON(data); err != nil {
		return err
	}
	*b = RawBound{Num: n}
	return nil
}

// ApplyExclusiveBound merges numeric exclusive bound into limit.
//
// JSON Schema 2020-12 defines exclusiveMinimum and exclusiveMaximum as
// separate numeric limits, while the schema keeps them as a flag for
// minimum and maximum, like JSON Schema draft 4. The stricter limit wins.
func ApplyExclusiveBound(limit *Num, exclusive *bool, b RawBound, isMin bool) error {
	if b.Num == nil {
		*exclusive = *exclusive || b.Bool
		return nil
	}
	if *limit == nil {
		*limit = b.Num
		*exclusive = true
		return nil
	}
	cur, ok := new(big.Rat).SetString(string(*limit))
	if !ok {
		return errors.Errorf("invalid number %q", *limit)
	}
	val, ok := new(big.Rat).SetString(string(b.Num))
	if !ok {
		return errors.Errorf("invalid number %q", b.Num)
	}
	c := val.Cmp(cur)
	if !isMin {
		c = -c
	}
	if c >= 0 {
		// Exclusive bound is stricter or equal to inclusive one.
		*limit = b.Num
		*exclusive = true
	}
	return nil
}

// CollapseBoundsNode rewrites numeric exclusiveMinimum and exclusiveMaximum
// of a schema node to minimum and maximum with boolean exclusive flags.
//
// See ApplyExclusiveBound.
func CollapseBoundsNode(node *yaml.Node) (*yaml.Node, error) {
	if node.Kind != yaml.MappingNode {
		return node, nil
	}
	var copied *yaml.Node
	for _, bound := range [...]struct {
		exclusive, limit string
		isMin            bool
	}{
		{"exclusiveMinimum", "minimum", true},
		{"exclusiveMaximum", "maximum", false},
	} {
		cur := node
		if copied != nil {
			cur = copied
		}
		exclIdx, limitIdx := -1, -1
		for i := 0; i < len(cur.Content)-1; i += 2 {
			switch cur.Content[i].Value {
			case bound.exclusive:
				exclIdx = i + 1
			case bound.limit:
				limitIdx = i + 1
			}
		}
		if exclIdx < 0 {
			continue
		}
		val := cur.Content[exclIdx]
		if val.Kind == yaml.AliasNode && val.Alias != nil {
			val = val.Alias
		}
		if t := val.ShortTag(); val.Kind != yaml.ScalarNode || (t != "!!int" && t != "!!float") {
			// Boolean or invalid value, handled by the decoder.
			continue
		}

		raw, err := convertYAMLtoRawJSON(val)
		if err != nil {
			return nil, err
		}
		var (
			limit     Num
			exclusive bool
		)
		if limitIdx >= 0 {
			if err := cur.Content[limitIdx].Decode(&limit); err != nil {
				return nil, err
			}
		}
		if err := ApplyExclusiveBound(&limit, &exclusive, RawBound{Num: Num(raw)}, bound.isMin); err != nil {
			return nil, &yaml.UnmarshalError{Node: val, Err: err}
		}

		if copied == nil {
			c := *node
			c.Content = slices.Clone(node.Content)
			copied = &c
			cur = copied
		}
		cur.Content[exclIdx] = &yaml.Node{
			Kind:   yaml.ScalarNode,
			Tag:    "!!bool",
			Value:  "true",
			Line:   val.Line,
			Column: val.Column,
		}
		if !exclusive {
			// Inclusive limit is stricter, the exclusive one has no effect.
			cur.Content[exclIdx].Value = "false"
			continue
		}
		limitNode := &yaml.Node{
			Kind:   yaml.ScalarNode,
			Tag:    val.Tag,
			Value:  string(limit),
			Line:   val.Line,
			Column: val.Column,
		}
		if limitIdx >= 0 {
			cur.Content[limitIdx] = limitNode
		} else {
			cur.Content = append(cur.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: bound.limit, Line: val.Line, Column: val.Column},
				limitNode,
			)
		}
	}
	if copied == nil {
		return node, nil
	}
	return copied, nil
}
