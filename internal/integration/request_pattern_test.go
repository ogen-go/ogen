package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_formatted_string_enum"
)

// TestRequestPattern ensures that the matched route is visible to outer
// middlewares, like otelhttp, after the request is handled.
func TestRequestPattern(t *testing.T) {
	a := require.New(t)

	srv, err := api.NewServer(&formattedStringEnumHandler{})
	a.NoError(err)

	var pattern string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.ServeHTTP(w, r)
		pattern = r.Pattern
	}))
	defer s.Close()

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	a.NoError(err)

	_, err = client.PostEnums(context.Background(), &api.Enums{
		UUID: api.UUIDEnum6ba7b8109dad11d180b400c04fd430c8,
	}, api.PostEnumsParams{
		ID:  api.UUIDEnum0b8e3c4e7f0a4a8e9a2b3c1d2e4f5a6b,
		MAC: api.MACEnum112233445566,
		Num: api.Int32Enum1,
	})
	a.NoError(err)
	a.Equal("/enums/{id}", pattern)
}
