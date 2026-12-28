package gen

import (
	"embed"
	stdjson "encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"unicode/utf8"

	"github.com/go-faster/errors"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/naming"
)

// OperationElem is variable name for generating per-operation functions.
type OperationElem struct {
	// Operation is the operation.
	Operation *ir.Operation
	// Config is the template configuration.
	Config TemplateConfig
}

// TypeElem is variable name for generating per-type functions.
type TypeElem struct {
	// Type is the type.
	Type *ir.Type
	// Config is the template configuration.
	Config TemplateConfig
}

// SecurityElem is variable helper for security generation.
type SecurityElem struct {
	// Security is the security scheme.
	Security *ir.Security
	// Config is the template configuration.
	Config TemplateConfig
}

// RouterElem is variable helper for router generation.
type RouterElem struct {
	// ParameterIndex is index of parameter of this route part.
	ParameterIndex int
	Route          *RouteNode
}

// DefaultElem is variable helper for setting default values.
type DefaultElem struct {
	// Type is type of this DefaultElem.
	Type *ir.Type
	// Var is decoding/encoding variable Go name (obj) or selector (obj.Field).
	Var string
	// Default is default value to set.
	Default ir.Default
	// Depth is the recursion depth, used to derive unique local variable names
	// when rendering nested array/struct/map default literals.
	Depth int
}

// LocalVar returns a unique local accumulator variable name for this depth.
func (d DefaultElem) LocalVar() string {
	return fmt.Sprintf("defaultVal%d", d.Depth)
}

// NextDepth returns the depth for a nested DefaultElem.
func (d DefaultElem) NextDepth() int {
	return d.Depth + 1
}

// DefaultStructField pairs a struct field with the value present for it in an
// object default.
type DefaultStructField struct {
	Field *ir.Field
	Value any
}

// DefaultMapEntry is a single key/value of a map default, in sorted-key order.
type DefaultMapEntry struct {
	Key   string
	Value any
}

func defaultSlice(d ir.Default) []any {
	if !d.Set {
		return nil
	}
	s, _ := d.Value.([]any)
	return s
}

func defaultStructFields(t *ir.Type, d ir.Default) []DefaultStructField {
	if !d.Set {
		return nil
	}
	m, _ := d.Value.(map[string]any)
	var out []DefaultStructField
	for _, f := range t.Fields {
		if f.Spec == nil {
			continue
		}
		if v, ok := m[f.Spec.Name]; ok {
			out = append(out, DefaultStructField{Field: f, Value: v})
		}
	}
	return out
}

func defaultMapEntries(d ir.Default) []DefaultMapEntry {
	if !d.Set {
		return nil
	}
	m, _ := d.Value.(map[string]any)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]DefaultMapEntry, 0, len(keys))
	for _, k := range keys {
		out = append(out, DefaultMapEntry{Key: k, Value: m[k]})
	}
	return out
}

func defaultJSON(v any) (string, error) {
	b, err := stdjson.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Elem is variable helper for recursive array or object encoding or decoding.
type Elem struct {
	// Sub whether this Elem has parent Elem.
	Sub bool
	// Type is type of this Elem.
	Type *ir.Type
	// Var is decoding/encoding variable Go name (obj) or selector (obj.Field).
	Var string
	// Tag contains info about field tags, if any.
	Tag ir.Tag
	// First whether this field is first.
	First bool
}

// NextVar returns name of variable for decoding recursive call.
//
// Needed to make variable names unique.
func (e Elem) NextVar() string {
	if !e.Sub {
		// No recursion, returning default name.
		return "elem"
	}
	return e.Var + "Elem"
}

type ResponseElem struct {
	Response *ir.Response
	Ptr      bool
}

// templateFunctions returns functions which used in templates.
func templateFunctions() template.FuncMap {
	return template.FuncMap{
		"errorf": func(format string, args ...any) (any, error) {
			return nil, errors.Errorf(format, args...)
		},
		"pascalSpecial": pascalSpecial,
		"camelSpecial":  camelSpecial,
		"capitalize":    naming.Capitalize,
		"upper":         strings.ToUpper,

		// Helpers for recursive encoding and decoding.
		"elem": func(t *ir.Type, v string) Elem {
			return Elem{
				Type: t,
				Var:  v,
			}
		},
		"pointer_elem": func(parent Elem) Elem {
			return Elem{
				Type: parent.Type.PointerTo,
				Sub:  true,
				Var:  parent.NextVar(),
			}
		},
		// Recursive array element (e.g. array of arrays).
		"sub_array_elem": func(parent Elem, t *ir.Type) Elem {
			return Elem{
				Type: t,
				Sub:  true,
				Var:  parent.NextVar(),
			}
		},
		// Initial array element.
		"array_elem": func(t *ir.Type) Elem {
			return Elem{
				Type: t,
				Sub:  true,
				Var:  "elem",
			}
		},
		"map_elem": func(t *ir.Type) Elem {
			return Elem{
				Type: t,
				Sub:  true,
				Var:  "elem",
			}
		},
		// Field of structure.
		"field_elem": func(f *ir.Field) Elem {
			return Elem{
				Type: f.Type,
				Var:  fmt.Sprintf("s.%s", f.Name),
				Tag:  f.Tag,
			}
		},
		"first_field_elem": func(f *ir.Field) Elem {
			return Elem{
				Type:  f.Type,
				Var:   fmt.Sprintf("s.%s", f.Name),
				Tag:   f.Tag,
				First: true,
			}
		},
		"response_elem": func(r *ir.Response, ptr bool) ResponseElem {
			return ResponseElem{
				Response: r,
				Ptr:      ptr,
			}
		},
		"router_elem": func(child *RouteNode, currentIdx int) RouterElem {
			if child.IsParam() {
				currentIdx++
			}
			return RouterElem{
				ParameterIndex: currentIdx,
				Route:          child,
			}
		},
		"default_elem": func(t *ir.Type, v string, value ir.Default) DefaultElem {
			return DefaultElem{
				Type:    t,
				Var:     v,
				Default: value,
			}
		},
		"sub_default_elem": func(t *ir.Type, v string, val any, depth int) DefaultElem {
			return DefaultElem{
				Type: t,
				Var:  v,
				Default: ir.Default{
					Value: val,
					Set:   true,
				},
				Depth: depth,
			}
		},
		"default_slice":         defaultSlice,
		"default_struct_fields": defaultStructFields,
		"default_map_entries":   defaultMapEntries,
		"default_json":          defaultJSON,
		"op_elem": func(op *ir.Operation, cfg TemplateConfig) OperationElem {
			return OperationElem{
				Operation: op,
				Config:    cfg,
			}
		},
		"type_elem": func(t *ir.Type, cfg TemplateConfig) TypeElem {
			return TypeElem{
				Type:   t,
				Config: cfg,
			}
		},
		"security_elem": func(s *ir.Security, cfg TemplateConfig) SecurityElem {
			return SecurityElem{
				Security: s,
				Config:   cfg,
			}
		},
		"ir_media": func(e ir.Encoding, t *ir.Type) ir.Media {
			return ir.Media{
				Encoding: e,
				Type:     t,
			}
		},
		"print_go": ir.PrintGoValue,
		// We use any to prevent template type matching errors
		// for type aliases (e.g. for quoting ir.ContentType).
		"contentsHaveParams": ir.ContentsHaveParams,
		"matchContentType": func(t ir.ContentType, contents map[ir.ContentType]ir.Media) string {
			return ir.MatchContentTypeExpr("ct", "ctParams", t, contents)
		},
		"quote": func(v any) string {
			// Fast path for string.
			if s, ok := v.(string); ok {
				return strconv.Quote(s)
			}
			return fmt.Sprintf("%q", v)
		},
		// raw_string renders a (possibly multi-line) string as a Go raw string literal.
		"raw_string": func(s string) string {
			// Raw string literals discard carriage returns.
			if strings.ContainsRune(s, '\r') || !utf8.ValidString(s) {
				return strconv.Quote(s)
			}
			parts := strings.Split(s, "`")
			for i := range parts {
				parts[i] = "`" + parts[i] + "`"
			}
			return strings.Join(parts, " + \"`\" + ")
		},
		"backquote": func(v any) string {
			// Fast path for string.
			if s, ok := v.(string); ok && strconv.CanBackquote(s) {
				return "`" + s + "`"
			}
			return fmt.Sprintf("%#q", v)
		},
		"times": func(n int) []struct{} {
			return make([]struct{}, n)
		},
		"add": func(a, b int) int {
			return a + b
		},
		"div": func(a, b int) int {
			return a / b
		},
		"mod": func(a, b int) int {
			return a % b
		},
		"isObjectParam":                    isObjectParam,
		"paramObjectFields":                paramObjectFields,
		"uniqueResponseTypes":              uniqueResponseTypes,
		"sumFieldMatches":                  sumFieldMatches,
		"dedupeVariantsByType":             dedupeVariantsByType,
		"needsArrayElementDiscrimination":  needsArrayElementDiscrimination,
		"dedupeVariantsByArrayElementType": dedupeVariantsByArrayElementType,
	}
}

//go:embed _template/*
var templates embed.FS

var _templates struct {
	sync.Once
	val *template.Template
}

// vendoredTemplates parses and returns vendored code generation templates.
func vendoredTemplates() *template.Template {
	_templates.Do(func() {
		tmpl := template.New("templates").Funcs(templateFunctions())
		tmpl = template.Must(tmpl.ParseFS(templates,
			"_template/*.tmpl",
			"_template/*/*.tmpl",
		))
		_templates.val = tmpl
	})
	return _templates.val
}

func isObjectParam(p *ir.Parameter) bool {
	if p.Spec != nil && p.Spec.Content != nil {
		// "content" encoding.
		return false
	}
	typ := p.Type
	if typ.IsGeneric() {
		typ = typ.GenericOf
	}

	return typ.IsStruct()
}

func paramObjectFields(typ *ir.Type) string {
	if typ.IsGeneric() {
		typ = typ.GenericOf
	}

	if !typ.IsStruct() {
		return "nil"
	}

	fields := make([]string, 0, len(typ.Fields))
	for _, f := range typ.Fields {
		if f.Spec == nil {
			continue
		}

		req := "false"
		if f.Spec.Required {
			req = "true"
		}

		fields = append(fields, "{Name:\""+f.Spec.Name+"\",Required:"+req+"}")
	}

	return "[]uri.QueryParameterObjectField{" + strings.Join(fields, ",") + "}"
}

// uniqueResponseTypes deduplicates response types by Type.Name to avoid duplicate case statements
// in type switches. When multiple responses share the same type (e.g., multiple patterns using the
// same schema), we only need one case statement.
func uniqueResponseTypes(responses []ir.ResponseInfo) []ir.ResponseInfo {
	seen := make(map[string]bool)
	var unique []ir.ResponseInfo

	for _, resp := range responses {
		if resp.RawResponse {
			// Raw responses are handled separately in the template
			continue
		}
		typeName := resp.Type.Name
		if !seen[typeName] {
			seen[typeName] = true
			unique = append(unique, resp)
		}
	}

	return unique
}

type sumMatch struct {
	VariantType string
	Required    []int
}

type sumMatches struct {
	Variants      []sumMatch
	Required      map[string]int
	ArrayFallback bool
}

// sumFieldMatches assigns one presence flag per required JSON key, including
// keys shared by multiple variants that cannot discriminate on their own.
func sumFieldMatches(sum *ir.Type) sumMatches {
	m := sumMatches{Required: make(map[string]int)}
	for _, variant := range sum.SumOf {
		if variant.Name == sum.SumSpec.DefaultMapping {
			continue
		}
		v := sumMatch{VariantType: variant.Name + sum.Name}
		for _, f := range variant.JSON().Fields() {
			if f.Spec == nil || !f.Spec.Required {
				continue
			}
			key := f.Tag.JSON
			if _, ok := m.Required[key]; !ok {
				m.Required[key] = len(m.Required)
			}
			v.Required = append(v.Required, m.Required[key])
		}
		m.Variants = append(m.Variants, v)
	}
	for _, variants := range sum.SumSpec.UniqueFields {
		if needsArrayElementDiscrimination(variants) {
			m.ArrayFallback = true
			break
		}
	}
	return m
}

// dedupeVariantsByType deduplicates variants by their FieldType to avoid duplicate type checks.
// When multiple variants have the same field type (or no type discrimination), keep only unique entries.
func dedupeVariantsByType(variants []ir.UniqueFieldVariant) []ir.UniqueFieldVariant {
	if len(variants) == 0 {
		return variants
	}

	seen := make(map[string]bool)
	result := make([]ir.UniqueFieldVariant, 0, len(variants))

	for _, v := range variants {
		// If FieldType is empty (no type discrimination), include all variants
		if v.FieldType == "" || !seen[v.FieldType] {
			if v.FieldType != "" {
				seen[v.FieldType] = true
			}
			result = append(result, v)
		}
	}

	return result
}

// needsArrayElementDiscrimination checks if all variants have the same jx.Array FieldType
// but different ArrayElementTypes, requiring element-level discrimination.
func needsArrayElementDiscrimination(variants []ir.UniqueFieldVariant) bool {
	if len(variants) < 2 {
		return false
	}

	// All variants must be arrays
	for _, v := range variants {
		if v.FieldType != jxTypeArray {
			return false
		}
	}

	// Count unique element types
	uniqueElemTypes := make(map[string]bool)
	for _, v := range variants {
		if v.ArrayElementType != "" {
			uniqueElemTypes[v.ArrayElementType] = true
		}
	}

	return len(uniqueElemTypes) > 1
}

// dedupeVariantsByArrayElementType deduplicates array variants by their ArrayElementType.
// Used when all variants are arrays that need element-level discrimination.
func dedupeVariantsByArrayElementType(variants []ir.UniqueFieldVariant) []ir.UniqueFieldVariant {
	if len(variants) == 0 {
		return variants
	}

	seen := make(map[string]bool)
	result := make([]ir.UniqueFieldVariant, 0, len(variants))

	for _, v := range variants {
		// If ArrayElementType is empty, include the variant
		if v.ArrayElementType == "" || !seen[v.ArrayElementType] {
			if v.ArrayElementType != "" {
				seen[v.ArrayElementType] = true
			}
			result = append(result, v)
		}
	}

	return result
}
