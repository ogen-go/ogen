package gen

import (
	"maps"
	"sort"
	"strings"

	"github.com/go-faster/errors"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/jsonschema"
	"github.com/ogen-go/ogen/openapi"
)

type schemaKey struct {
	jsonschema.Ref
	ir.Encoding
}

// tstorage is a type storage.
type tstorage struct {
	refs map[schemaKey]*ir.Type // Key: ref

	// types map contains public types.
	// Public type is any type that has a name:
	//  * Struct
	//  * Alias
	//  * Generic
	//  * Interface
	//  * etc
	//
	// Example:
	// ...
	// requestBody:
	//   content:
	//     application/json:
	//       schema:
	//         type: string <- this type will not present
	//                         in the map because
	//                         the type is anonymous.
	//
	types      map[string]*ir.Type              // Key: type name
	responses  map[jsonschema.Ref]*ir.Response  // Key: ref
	parameters map[jsonschema.Ref]*ir.Parameter // Key: ref
	headers    map[string][]*ir.Parameter       // Key: header name

	// wtypes stores references to wrapped types:
	//  * [T]StatusCode
	//  * [T]Headers
	//  * [T]StatusCodeWithHeaders
	wtypes map[[3]jsonschema.Ref]*ir.Type // Key: parent ref + ref + headers ref (interned)
}

func newTStorage() *tstorage {
	return &tstorage{
		refs:       map[schemaKey]*ir.Type{},
		types:      map[string]*ir.Type{},
		responses:  map[jsonschema.Ref]*ir.Response{},
		parameters: map[jsonschema.Ref]*ir.Parameter{},
		headers:    map[string][]*ir.Parameter{},
		wtypes:     map[[3]jsonschema.Ref]*ir.Type{},
	}
}

func (s *tstorage) saveType(t *ir.Type) error {
	if !t.Is(ir.KindInterface, ir.KindStruct, ir.KindMap, ir.KindEnum, ir.KindAlias, ir.KindGeneric, ir.KindSum, ir.KindStream) {
		panic(unreachable(t))
	}

	if confT, ok := s.types[t.Name]; ok {
		if t.IsGeneric() && t.GenericOf.External == confT.GenericOf.External {
			// HACK:
			// Currently generator can overwrite same generic type
			// multiple times during IR generation.
			//
			// We need to keep the set of features and methods consistent
			// during this overwrites...
			//
			// Maybe we should instantiate generic types only once when needed
			// and reuse them?
			for _, feature := range confT.Features {
				t.AddFeature(feature)
			}
			for iface := range confT.Implements {
				t.Implement(iface)
			}
		} else {
			return errors.Errorf("schema name conflict: %q", t.Name)
		}
	}

	s.types[t.Name] = t
	return nil
}

func (s *tstorage) saveRef(ref jsonschema.Ref, e ir.Encoding, t *ir.Type) error {
	key := schemaKey{ref, e}
	if _, ok := s.refs[key]; ok {
		return errors.Errorf("reference conflict: %q", key)
	}
	if _, ok := s.types[t.Name]; ok {
		return errors.Errorf("reference %q type name conflict: %q", key, t.Name)
	}

	s.refs[key] = t
	s.types[t.Name] = t
	return nil
}

func (s *tstorage) saveResponse(ref jsonschema.Ref, r *ir.Response) error {
	if _, ok := s.responses[ref]; ok {
		return errors.Errorf("reference conflict: %q", ref)
	}

	s.responses[ref] = r
	return nil
}

func headersRef(headers map[string]*ir.Parameter) jsonschema.Ref {
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	return jsonschema.Ref{Ptr: strings.Join(names, ",")}
}

func (s *tstorage) saveWType(parent, ref jsonschema.Ref, headers map[string]*ir.Parameter, t *ir.Type) error {
	key := [3]jsonschema.Ref{parent, ref, headersRef(headers)}
	if _, ok := s.wtypes[key]; ok {
		return errors.Errorf("reference conflict: %q", ref)
	}
	if _, ok := s.types[t.Name]; ok {
		return errors.Errorf("reference %q type name conflict: %q", ref, t.Name)
	}

	s.wtypes[key] = t
	s.types[t.Name] = t
	return nil
}

func (s *tstorage) saveParameter(ref jsonschema.Ref, p *ir.Parameter) error {
	if _, ok := s.parameters[ref]; ok {
		return errors.Errorf("reference conflict: %q", ref)
	}

	s.parameters[ref] = p
	return nil
}

func (s *tstorage) lookupHeader(name string, header *openapi.Header) *ir.Parameter {
	for _, p := range s.headers[name] {
		if (&responseComparator{}).compareHeader(p.Spec, header) {
			return p
		}
	}
	return nil
}

func (s *tstorage) saveHeader(name string, p *ir.Parameter) {
	s.headers[name] = append(s.headers[name], p)
}

func sameBase(t, tt *ir.Type) bool {
	if t.GenericOf != nil {
		t = t.GenericOf
	}

	if tt.GenericOf != nil {
		tt = tt.GenericOf
	}

	// Struct without fields is wrapped as a pointer. The struct may be empty
	// or incomplete, see fixIncompleteOptionals.
	if t.IsPointer() {
		t = t.PointerTo
	}

	if tt.IsPointer() {
		tt = tt.PointerTo
	}

	if t.Kind == ir.KindAlias && tt.Kind == ir.KindAlias && t.Name == tt.Name {
		return true
	}

	if t.Kind == ir.KindPrimitive && tt.Kind == ir.KindPrimitive && t.Primitive == tt.Primitive {
		return true
	}

	if t.Kind == tt.Kind && t.Schema != nil && tt.Schema != nil && t.Schema.Type == tt.Schema.Type && t.Name == tt.Name {
		return true
	}

	return false
}

func (s *tstorage) merge(other *tstorage) error {
	// Check for merge conflicts.
	for ref, t := range other.refs {
		if _, ok := s.refs[ref]; ok {
			return errors.Errorf("reference conflict: %q", ref)
		}
		if _, ok := s.types[t.Name]; ok {
			return errors.Errorf("reference type %q name conflict: %q", ref, t.Name)
		}
	}

	for name, t := range other.types {
		if confT, ok := s.types[name]; ok {
			if t.IsGeneric() && sameBase(t, confT) {
				for _, feature := range confT.Features {
					t.AddFeature(feature)
				}
				for iface := range confT.Implements {
					t.Implement(iface)
				}
			} else {
				return errors.Errorf("anonymous type name conflict: %q", name)
			}
		}
	}

	for ref := range other.responses {
		if _, ok := s.responses[ref]; ok {
			return errors.Errorf("response reference conflict: %q", ref)
		}
	}

	for ref := range other.wtypes {
		if _, ok := s.wtypes[ref]; ok {
			return errors.Errorf("wrapped type reference conflict: %q/%s", ref[1], ref[2].Ptr)
		}
	}

	for ref := range other.parameters {
		if _, ok := s.parameters[ref]; ok {
			return errors.Errorf("parameter reference conflict: %q", ref)
		}
	}

	// Merge types.
	for ref, t := range other.refs {
		s.refs[ref] = t
		s.types[t.Name] = t
	}

	maps.Copy(s.types, other.types)
	maps.Copy(s.responses, other.responses)
	maps.Copy(s.wtypes, other.wtypes)
	maps.Copy(s.parameters, other.parameters)
	for name, headers := range other.headers {
		s.headers[name] = append(s.headers[name], headers...)
	}

	return nil
}
