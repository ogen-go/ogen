package jsonschema

import (
	"encoding/json"

	"github.com/go-faster/errors"
	"github.com/go-faster/jx"
	"github.com/go-faster/yaml"
)

type (
	// RawValue is a raw JSON value.
	RawValue json.RawMessage
	// Default is a default value.
	Default = RawValue
	// Example is an example value.
	Example = RawValue
)

// MarshalYAML implements yaml.Marshaler.
func (n RawValue) MarshalYAML() (any, error) {
	return convertJSONToRawYAML(json.RawMessage(n))
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (n *RawValue) UnmarshalYAML(node *yaml.Node) error {
	raw, err := convertYAMLtoRawJSON(node)
	if err != nil {
		return err
	}
	*n = RawValue(raw)
	return nil
}

// MarshalJSON implements json.Marshaler.
func (n RawValue) MarshalJSON() ([]byte, error) {
	return json.RawMessage(n).MarshalJSON()
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *RawValue) UnmarshalJSON(b []byte) error {
	*n = append((*n)[:0], b...)
	return nil
}

func convertJSONToRawYAML(raw json.RawMessage) (_ *yaml.Node, rerr error) {
	defer func() {
		if rerr != nil {
			rerr = errors.Wrap(rerr, "convert JSON to YAML")
		}
	}()
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		return nil, err
	}
	if node.Kind == yaml.DocumentNode {
		return node.Content[0], nil
	}
	return &node, nil
}

func convertYAMLtoRawJSON(node *yaml.Node) (_ json.RawMessage, rerr error) {
	defer func() {
		if rerr != nil {
			rerr = errors.Wrap(rerr, "convert YAML to JSON")
		}
	}()
	// Convert the node directly instead of re-encoding it: tags are already
	// resolved by YAML 1.2 rules, while YAML 1.1 decoders treat values
	// like "ON" or "yes" as booleans.
	var e jx.Encoder
	if err := writeYAMLNode(&e, node, 0); err != nil {
		return nil, err
	}
	return e.Bytes(), nil
}

// maxYAMLDepth limits nesting to protect from alias bombs.
const maxYAMLDepth = 1000

func writeYAMLNode(e *jx.Encoder, node *yaml.Node, depth int) error {
	if depth > maxYAMLDepth {
		return errors.New("value is too deep")
	}
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) == 0 {
			e.Null()
			return nil
		}
		return writeYAMLNode(e, node.Content[0], depth+1)
	case yaml.AliasNode:
		if node.Alias == nil {
			return errors.New("unresolved alias")
		}
		return writeYAMLNode(e, node.Alias, depth+1)
	case yaml.SequenceNode:
		var rerr error
		e.Arr(func(e *jx.Encoder) {
			for _, item := range node.Content {
				if err := writeYAMLNode(e, item, depth+1); err != nil {
					rerr = err
					return
				}
			}
		})
		return rerr
	case yaml.MappingNode:
		fields, err := yamlMappingFields(node, depth)
		if err != nil {
			return err
		}
		var rerr error
		e.Obj(func(e *jx.Encoder) {
			for _, f := range fields {
				e.FieldStart(f.key)
				if err := writeYAMLNode(e, f.value, depth+1); err != nil {
					rerr = err
					return
				}
			}
		})
		return rerr
	case yaml.ScalarNode:
		return writeYAMLScalar(e, node)
	default:
		return errors.Errorf("unexpected node kind %v", node.Kind)
	}
}

type yamlField struct {
	key   string
	value *yaml.Node
}

// yamlMappingFields returns fields of the mapping, expanding merge keys.
//
// Explicit keys take precedence over merged ones.
func yamlMappingFields(node *yaml.Node, depth int) ([]yamlField, error) {
	if len(node.Content)%2 != 0 {
		return nil, errors.New("invalid mapping")
	}
	var (
		fields []yamlField
		index  = map[string]int{}
		merged = map[string]bool{}
	)
	set := func(key string, value *yaml.Node, merge bool) {
		i, ok := index[key]
		switch {
		case !ok:
			index[key] = len(fields)
			merged[key] = merge
			fields = append(fields, yamlField{key: key, value: value})
		case !merge && merged[key]:
			// Explicit key overrides merged one.
			fields[i].value = value
			merged[key] = false
		}
		// Otherwise keep the existing value: explicit keys and earlier
		// merged mappings take precedence.
	}

	var mergeNode func(n *yaml.Node, depth int) error
	mergeNode = func(n *yaml.Node, depth int) error {
		if depth > maxYAMLDepth {
			return errors.New("value is too deep")
		}
		switch n.Kind {
		case yaml.AliasNode:
			if n.Alias == nil {
				return errors.New("unresolved alias")
			}
			return mergeNode(n.Alias, depth+1)
		case yaml.MappingNode:
			sub, err := yamlMappingFields(n, depth+1)
			if err != nil {
				return err
			}
			for _, f := range sub {
				set(f.key, f.value, true)
			}
			return nil
		case yaml.SequenceNode:
			for _, item := range n.Content {
				if err := mergeNode(item, depth+1); err != nil {
					return err
				}
			}
			return nil
		default:
			return errors.New("merge value must be a mapping")
		}
	}

	for i := 0; i < len(node.Content); i += 2 {
		k, v := node.Content[i], node.Content[i+1]
		if k.Kind == yaml.AliasNode && k.Alias != nil {
			k = k.Alias
		}
		if k.Kind != yaml.ScalarNode {
			return nil, errors.Errorf("unsupported mapping key kind %v", k.Kind)
		}
		if k.ShortTag() == "!!merge" {
			if err := mergeNode(v, depth); err != nil {
				return nil, err
			}
			continue
		}
		set(k.Value, v, false)
	}
	return fields, nil
}

func writeYAMLScalar(e *jx.Encoder, node *yaml.Node) error {
	switch tag := node.ShortTag(); tag {
	case "!!null":
		e.Null()
	case "!!bool":
		var v bool
		if err := node.Decode(&v); err != nil {
			return err
		}
		e.Bool(v)
	case "!!int", "!!float":
		if isJSONNumber(node.Value) {
			// Keep the exact representation.
			e.RawStr(node.Value)
			return nil
		}
		// Other YAML forms, like 0x1F or 1e3 without leading digit.
		var v any
		if err := node.Decode(&v); err != nil {
			return err
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		e.Raw(raw)
	default:
		// Strings, timestamps, binary and custom tags.
		e.Str(node.Value)
	}
	return nil
}

func isJSONNumber(s string) bool {
	if s == "" {
		return false
	}
	d := jx.DecodeStr(s)
	if _, err := d.Num(); err != nil {
		return false
	}
	// Ensure there is nothing after the number.
	return d.Next() == jx.Invalid
}
