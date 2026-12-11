// Package paramloc identifies where HTTP parameters are read from.
package paramloc

// Location is the location of an OpenAPI parameter.
type Location string

const (
	Query  Location = "query"
	Header Location = "header"
	Path   Location = "path"
	Cookie Location = "cookie"
)

// Query reports whether the parameter is in the query.
func (l Location) Query() bool { return l == Query }

// Header reports whether the parameter is in a header.
func (l Location) Header() bool { return l == Header }

// Path reports whether the parameter is in the path.
func (l Location) Path() bool { return l == Path }

// Cookie reports whether the parameter is in a cookie.
func (l Location) Cookie() bool { return l == Cookie }

// String implements fmt.Stringer.
func (l Location) String() string { return string(l) }
