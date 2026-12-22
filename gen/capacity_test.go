package gen

import (
	"os"
	"testing"

	"github.com/ogen-go/ogen"
	"github.com/ogen-go/ogen/gen/ir"
)

func BenchmarkTelegramAPI(b *testing.B) {
	data, err := os.ReadFile("../_testdata/examples/telegram_bot_api.json")
	if err != nil {
		b.Fatal(err)
	}
	spec, err := ogen.Parse(data)
	if err != nil {
		b.Fatal(err)
	}
	generate := func(b *testing.B) *Generator {
		g, err := NewGenerator(spec, Options{Parser: ParseOptions{InferSchemaType: true}})
		if err != nil {
			b.Fatal(err)
		}
		return g
	}
	b.Run("NewGenerator", func(b *testing.B) {
		for b.Loop() {
			generate(b)
		}
	})
	b.Run("JSONFields", func(b *testing.B) {
		var objects []ir.JSON
		for _, t := range generate(b).tstorage.types {
			if len(t.Fields) > 0 {
				objects = append(objects, t.JSON())
			}
		}
		if len(objects) == 0 {
			b.Fatal("no objects generated")
		}
		for b.Loop() {
			for _, obj := range objects {
				obj.Fields()
			}
		}
	})
}
