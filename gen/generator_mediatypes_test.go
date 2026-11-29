package gen

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/ogen-go/ogen/gen/ir"
)

func TestGeneratorMediaTypes(t *testing.T) {
	g := &Generator{log: zaptest.NewLogger(t)}
	g.operations = []*ir.Operation{{
		Responses: &ir.Responses{
			StatusCode: map[int]*ir.Response{
				200: {Contents: map[ir.ContentType]ir.Media{
					"*":                {},
					"*/*":              {},
					"text/*":           {},
					"application/json": {},
					"application/x+y":  {},
					"application/x-y":  {},
				}},
			},
		},
	}}

	got, err := g.MediaTypes()
	require.NoError(t, err)

	names := map[ir.ContentType]string{}
	for _, mt := range got {
		names[mt.Value] = mt.Name
	}
	require.Equal(t, map[ir.ContentType]string{
		"*":                "Any",
		"*/*":              "Any2",
		"application/json": "ApplicationJSON",
		"application/x+y":  "ApplicationXY",
		"application/x-y":  "ApplicationXY2",
		"text/*":           "TextAny",
	}, names)
}
