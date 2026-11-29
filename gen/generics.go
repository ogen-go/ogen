package gen

import (
	"github.com/go-faster/errors"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/naming"
)

// checkStructRecursions breaks recursive cycles by boxing recursive fields
// of s into pointers.
//
// It must be called in two passes over all struct types: first with
// final=false, which only boxes optional and nullable fields, then with
// final=true, which also boxes required fields that are still recursive.
// Otherwise a required field may be boxed before the nullable field that
// breaks the same cycle.
//
// Generic types created to box fields are saved to types.
func checkStructRecursions(s *ir.Type, final bool, types *tstorage) error {
	for _, field := range s.Fields {
		if field.Spec == nil {
			continue
		}

		// Apply the same transformations as type generation, so that
		// nullable unions like anyOf: [X, {type: 'null'}] are seen as nullable.
		schema := transformSchema(field.Spec.Schema)
		v := ir.GenericVariant{
			Nullable: schema != nil && schema.Nullable,
			Optional: !field.Spec.Required,
		}
		if !final && !v.Any() {
			continue
		}

		boxedT, err := func(t *ir.Type) (*ir.Type, error) {
			if s.RecursiveTo(t) {
				if t.IsGeneric() {
					t = t.GenericOf
				}

				switch {
				case v.OnlyOptional():
					return ir.Pointer(t, ir.NilOptional), nil
				case v.OnlyNullable():
					return ir.Pointer(t, ir.NilNull), nil
				case v.NullableOptional():
					return boxRecursiveNullableOptional(t, types)
				default:
					// Break the Go value cycle without making the property optional or nullable.
					return ir.Pointer(t, ir.NilInvalid), nil
				}
			}
			return t, nil
		}(field.Type)
		if err != nil {
			return errors.Wrapf(err, "wrap field %q with generic type", field.Name)
		}

		field.Type = boxedT
	}

	return nil
}

// boxRecursiveNullableOptional boxes optional nullable recursive field of type t.
//
// The result is a pointer to an optional generic, where nil pointer is null.
func boxRecursiveNullableOptional(t *ir.Type, types *tstorage) (*ir.Type, error) {
	opt, err := boxType(t, ir.GenericVariant{
		Optional: true,
	})
	if err != nil {
		return nil, err
	}
	if !opt.IsGeneric() {
		return ir.Pointer(opt, ir.NilNull), nil
	}

	if existing, ok := types.types[opt.Name]; ok && existing.IsGeneric() {
		switch of := existing.GenericOf; {
		case of == t:
			// Reuse the same optional type.
			return ir.Pointer(existing, ir.NilNull), nil
		case of.IsPointer() && of.PointerTo == t && of.NilSemantic == ir.NilNull:
			// Optional pointer, nil pointer is already null.
			return existing, nil
		default:
			return nil, errors.Errorf("generic type name conflict: %q", opt.Name)
		}
	}
	if err := types.saveType(opt); err != nil {
		return nil, err
	}
	return ir.Pointer(opt, ir.NilNull), nil
}

func boxType(t *ir.Type, v ir.GenericVariant) (*ir.Type, error) {
	dealiased := t
	if dealiased.IsAlias() {
		dealiased = dealiased.AliasTo
	}

	// Do not wrap if
	//  * type is Any
	//  * type is Stream
	//  * type is not nullable and not optional
	if dealiased.IsAny() || dealiased.IsStream() || !v.Any() {
		return t, nil
	}
	// Do not wrap if type is Null primitive and generic is nullable only.
	if dealiased.IsNull() {
		if v.OnlyNullable() {
			return t, nil
		}
		v.Nullable = false
	}

	if dealiased.IsArray() || dealiased.Primitive == ir.ByteSlice {
		// Using special case for array nil value if possible.
		switch {
		case v.OnlyOptional():
			t.NilSemantic = ir.NilOptional
		case v.OnlyNullable():
			t.NilSemantic = ir.NilNull
		default:
			postfix, err := genericPostfix(t)
			if err != nil {
				return nil, errors.Wrap(err, "postfix")
			}
			return ir.Generic(postfix, t, v), nil
		}
		dealiased.NilSemantic = t.NilSemantic

		return t, nil
	}

	if t.CanGeneric() {
		postfix, err := genericPostfix(t)
		if err != nil {
			return nil, errors.Wrap(err, "postfix")
		}
		return ir.Generic(postfix, t, v), nil
	}

	switch {
	case v.OnlyOptional():
		return t.Pointer(ir.NilOptional), nil
	case v.OnlyNullable():
		return t.Pointer(ir.NilNull), nil
	default:
		postfix, err := genericPostfix(t)
		if err != nil {
			return nil, errors.Wrap(err, "postfix")
		}
		return ir.Generic(postfix,
			t.Pointer(ir.NilNull), ir.GenericVariant{Optional: true},
		), nil
	}
}

func genericPostfix(t *ir.Type) (string, error) {
	name := naming.AfterDot(t.NamePostfix())
	return pascal(name)
}
