package gen

import (
	"strconv"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/xmaps"
)

// resolveNames resolves conflicts of names declared by templates
// with type names.
func resolveNames(types map[string]*ir.Type) {
	resolveSumTypeNames(types)
	resolveEnumVariantNames(types)
}

// resolveSumTypeNames selects names of sum variant selector types.
//
// The selector type is declared by the sum type template and is not stored
// in the type storage, so it may conflict with a schema type, e.g. sum type
// "Foo" with component "FooType".
func resolveSumTypeNames(types map[string]*ir.Type) {
	names := xmaps.SortedKeys(types)

	used := make(map[string]struct{}, len(types))
	for _, name := range names {
		used[name] = struct{}{}
	}
	for _, name := range names {
		t := types[name]
		if !t.IsSum() {
			continue
		}
		typeName := t.Name + "Type"
		for i := 2; ; i++ {
			if _, ok := used[typeName]; !ok {
				break
			}
			typeName = t.Name + "Type" + strconv.Itoa(i)
		}
		if typeName != t.Name+"Type" {
			t.SumSpec.TypeName = typeName
		}
		used[typeName] = struct{}{}
	}
}

// resolveEnumVariantNames renames enum constants that conflict with type
// names, e.g. constant "DeviceTypeAp" of enum "DeviceType" with value "ap"
// and type of component "device_type_ap".
func resolveEnumVariantNames(types map[string]*ir.Type) {
	names := xmaps.SortedKeys(types)

	typeNames := make(map[string]struct{}, len(types))
	for _, name := range names {
		typeNames[name] = struct{}{}
		if t := types[name]; t.IsSum() {
			typeNames[t.SumTypeName()] = struct{}{}
		}
	}
	used := make(map[string]struct{}, len(typeNames))
	for name := range typeNames {
		used[name] = struct{}{}
	}
	for _, name := range names {
		if t := types[name]; t.IsEnum() {
			for _, v := range t.EnumVariants {
				used[v.Name] = struct{}{}
			}
		}
	}

	for _, name := range names {
		t := types[name]
		if !t.IsEnum() {
			continue
		}
		for _, v := range t.EnumVariants {
			if _, ok := typeNames[v.Name]; !ok {
				continue
			}
			variantName := v.Name + "Value"
			for i := 2; ; i++ {
				if _, ok := used[variantName]; !ok {
					break
				}
				variantName = v.Name + "Value" + strconv.Itoa(i)
			}
			v.Name = variantName
			used[variantName] = struct{}{}
		}
	}
}
