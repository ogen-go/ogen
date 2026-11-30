package gen

import (
	"strconv"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/xmaps"
)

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
