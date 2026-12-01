package ir

import "github.com/ogen-go/ogen/internal/naming"

// IsComparable reports whether values of t can be compared using Go == operator
// with the expected semantics.
//
// Pointers are not comparable: == compares addresses, not values.
func (t *Type) IsComparable() bool {
	return t.isComparable(map[*Type]bool{})
}

func (t *Type) isComparable(visited map[*Type]bool) bool {
	if t == nil {
		return true
	}
	if r, ok := visited[t]; ok {
		return r
	}
	// Assume comparable for recursive references: recursion is only possible
	// through non-comparable types (pointers, arrays, maps).
	visited[t] = true

	r := true
	switch t.Kind {
	case KindPrimitive:
		switch t.Primitive {
		case ByteSlice, MAC:
			r = false
		}
	case KindEnum, KindConst:
	case KindAlias:
		r = t.AliasTo.isComparable(visited)
	case KindGeneric:
		r = t.GenericOf.isComparable(visited)
	case KindStruct:
		for _, f := range t.Fields {
			if !f.Type.isComparable(visited) {
				r = false
				break
			}
		}
	case KindSum:
		for _, v := range t.SumOf {
			if !v.isComparable(visited) {
				r = false
				break
			}
		}
	default:
		// Arrays, maps, pointers, any, interfaces, streams.
		r = false
	}
	visited[t] = r
	return r
}

// NeedsUniqueValidator reports whether uniqueItems validation of array of t
// requires generated Equal and Hash code.
func (t *Type) NeedsUniqueValidator() bool {
	return t.IsStruct() || !t.IsComparable()
}

// EqualityName returns name used for generated equality helpers of t.
func (t *Type) EqualityName() string {
	if t.Name != "" {
		return t.Name
	}
	switch {
	case t.Is(KindPrimitive) && t.Primitive == ByteSlice:
		return "Bytes"
	case t.Is(KindArray):
		return t.Item.EqualityName() + arraySuffix
	case t.Is(KindPointer):
		return t.PointerTo.EqualityName() + "Pointer"
	default:
		return naming.Capitalize(t.NamePostfix())
	}
}

// HasEqualityMethods reports whether Equal and Hash methods are generated for t,
// if t is used in complex uniqueItems validation.
//
// Otherwise, standalone functions are generated.
func (t *Type) HasEqualityMethods() bool {
	return t.Name != "" && t.Is(KindStruct, KindMap, KindAlias, KindSum)
}
