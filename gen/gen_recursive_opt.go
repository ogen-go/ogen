package gen

import (
	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/xmaps"
)

// fixIncompleteOptionals reconciles optional types of recursive structs.
//
// While a recursive struct is generated, it has no fields yet, so it cannot
// be generic and an optional nullable field of that type is boxed as an
// optional pointer, OptT{Value *T}. An optional field of the complete struct
// is boxed as OptT{Value T}. Both types have the same name, so one overwrites
// another in the type storage.
//
// Prefer the optional type of the complete struct and use a pointer to it
// for the fields boxed during recursion, nil pointer is null.
func fixIncompleteOptionals(types *tstorage) {
	// incomplete returns T, if g is OptT{Value *T} where T is non-empty now.
	incomplete := func(g *ir.Type) (*ir.Type, bool) {
		if !g.IsGeneric() || !g.GenericVariant.OnlyOptional() {
			return nil, false
		}
		p := g.GenericOf
		if !p.IsPointer() || p.NilSemantic != ir.NilNull || !p.PointerTo.CanGeneric() {
			return nil, false
		}
		return p.PointerTo, true
	}
	sameType := func(a, b *ir.Type) bool {
		return a == b || (a.Kind == b.Kind && a.Name == b.Name)
	}

	var fields []*ir.Field
	for _, key := range xmaps.SortedKeys(types.types) {
		if t := types.types[key]; t.IsStruct() {
			fields = append(fields, t.Fields...)
		}
	}

	// Replace stored optional pointer with optional of complete struct.
	for _, f := range fields {
		g := f.Type
		if !g.IsGeneric() || !g.GenericVariant.OnlyOptional() || g.GenericOf.IsPointer() {
			continue
		}
		stored, ok := types.types[g.Name]
		if !ok || stored == g {
			continue
		}
		if t, ok := incomplete(stored); ok && sameType(t, g.GenericOf) {
			for _, feature := range stored.Features {
				g.AddFeature(feature)
			}
			for iface := range stored.Implements {
				g.Implement(iface)
			}
			types.types[g.Name] = g
		}
	}

	// Use pointer to optional of complete struct.
	for _, f := range fields {
		t, ok := incomplete(f.Type)
		if !ok {
			continue
		}
		stored, ok := types.types[f.Type.Name]
		if !ok || stored == f.Type || !stored.IsGeneric() || !sameType(stored.GenericOf, t) {
			continue
		}
		f.Type = ir.Pointer(stored, ir.NilNull)
	}
}
