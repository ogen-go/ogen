package openapi

import (
	"github.com/ogen-go/ogen/jsonschema"
	"github.com/ogen-go/ogen/location"
	"github.com/ogen-go/ogen/paramloc"
)

// ParameterLocation defines where OpenAPI parameter is located.
type ParameterLocation = paramloc.Location

const (
	// LocationQuery is "query" parameter location.
	LocationQuery = paramloc.Query
	// LocationHeader is "header" parameter location.
	LocationHeader = paramloc.Header
	// LocationPath is "path" parameter location.
	LocationPath = paramloc.Path
	// LocationCookie is "cookie" parameter location.
	LocationCookie = paramloc.Cookie
)

// Parameter is an OpenAPI Operation Parameter.
type Parameter struct {
	Ref Ref

	Name          string
	Description   string
	Deprecated    bool
	Schema        *jsonschema.Schema
	Content       *ParameterContent
	In            ParameterLocation
	Style         ParameterStyle
	Explode       bool
	Required      bool
	AllowReserved bool

	// XOgenName is the custom Go field name specified by x-ogen-name extension.
	XOgenName string

	location.Pointer `json:"-" yaml:"-"`
}

// ParameterContent describes OpenAPI Parameter content field.
//
// Parameter "content" field described as a map, and it MUST only contain one entry.
type ParameterContent struct {
	Name  string
	Media *MediaType
}

// ParameterStyle is an OpenAPI Parameter style.
type ParameterStyle string

// String implements fmt.Stringer.
func (s ParameterStyle) String() string { return string(s) }

// https://swagger.io/docs/specification/serialization/
const (
	PathStyleSimple ParameterStyle = "simple"
	PathStyleLabel  ParameterStyle = "label"
	PathStyleMatrix ParameterStyle = "matrix"

	QueryStyleForm           ParameterStyle = "form"
	QueryStyleSpaceDelimited ParameterStyle = "spaceDelimited"
	QueryStylePipeDelimited  ParameterStyle = "pipeDelimited"
	QueryStyleDeepObject     ParameterStyle = "deepObject"

	HeaderStyleSimple ParameterStyle = "simple"

	CookieStyleForm ParameterStyle = "form"
)
