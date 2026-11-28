package integration_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/http"
	api "github.com/ogen-go/ogen/internal/integration/test_http_responses_accept"
)

var (
	errNotAcceptable = errors.New("not acceptable")
)

type testHTTPResponsesAccept struct{}

func (t testHTTPResponsesAccept) MultipleContentTypesWithParameters(ctx context.Context, params api.MultipleContentTypesWithParametersParams) (api.MultipleContentTypesWithParametersRes, error) {
	switch {
	case params.Accept.MatchesContentType(api.MediaTypeApplicationOctetStream):
		return &api.MultipleContentTypesWithParametersOKApplicationOctetStream{
			Data: bytes.NewBufferString("byte content with parameter " + params.Q),
		}, nil
	case params.Accept.MatchesContentType(api.MediaTypeApplicationJSON):
		return &api.MultipleContentTypesWithParametersOKApplicationJSON{
			Data: "json data with parameter " + params.Q,
		}, nil
	default:
		return nil, errNotAcceptable
	}
}

func (t testHTTPResponsesAccept) MultipleContentTypesWithoutParameters(ctx context.Context, params api.MultipleContentTypesWithoutParametersParams) (api.MultipleContentTypesWithoutParametersRes, error) {
	switch {
	case params.Accept.MatchesContentType(api.MediaTypeApplicationOctetStream):
		return &api.MultipleContentTypesWithoutParametersOKApplicationOctetStream{
			Data: bytes.NewBufferString("byte content"),
		}, nil
	case params.Accept.MatchesContentType(api.MediaTypeApplicationJSON):
		return &api.MultipleContentTypesWithoutParametersOKApplicationJSON{
			Data: "json data",
		}, nil
	default:
		return nil, errNotAcceptable
	}
}

func (t testHTTPResponsesAccept) AcceptQueryParameter(ctx context.Context, params api.AcceptQueryParameterParams) (api.AcceptQueryParameterRes, error) {
	// Query parameter named "accept" takes the name, no Accept header parameter is generated.
	return &api.AcceptQueryParameterOKApplicationJSON{Version: params.Accept.Or("")}, nil
}

func (t testHTTPResponsesAccept) ExplicitAcceptHeader(ctx context.Context, params api.ExplicitAcceptHeaderParams) (api.ExplicitAcceptHeaderRes, error) {
	// Explicitly defined Accept header is kept as is.
	return &api.ExplicitAcceptHeaderOKApplicationJSON{Version: params.Accept.Or("")}, nil
}

func testResponsesAcceptInit(t *testing.T, h testHTTPResponsesAccept) (*require.Assertions, *api.Client) {
	a, client, _ := testResponsesAcceptServer(t, h)
	return a, client
}

func testResponsesAcceptServer(t *testing.T, h testHTTPResponsesAccept) (*require.Assertions, *api.Client, *httptest.Server) {
	a := require.New(t)

	srv, err := api.NewServer(h)
	a.NoError(err)

	s := httptest.NewServer(srv)
	t.Cleanup(func() {
		s.Close()
	})

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	a.NoError(err)

	return a, client, s
}

func TestResponsesAcceptMultipleContentTypes(t *testing.T) {
	create := func(t *testing.T) (context.Context, *require.Assertions, *api.Client) {
		a, client := testResponsesAcceptInit(t, testHTTPResponsesAccept{})
		return context.Background(), a, client
	}

	ctx, a, client := create(t)

	t.Run("Without Parameters", func(t *testing.T) {
		t.Run("byte data", func(t *testing.T) {
			r, err := client.MultipleContentTypesWithoutParameters(ctx, api.MultipleContentTypesWithoutParametersParams{
				Accept: http.AcceptHeaderNew(api.MediaTypeApplicationOctetStream),
			})
			a.NoError(err)

			a.IsType(&api.MultipleContentTypesWithoutParametersOKApplicationOctetStream{}, r)
			res := r.(*api.MultipleContentTypesWithoutParametersOKApplicationOctetStream)

			data, err := io.ReadAll(res.Data)
			a.NoError(err)
			a.Equal([]byte("byte content"), data)
		})
		t.Run("json data", func(t *testing.T) {
			r, err := client.MultipleContentTypesWithoutParameters(ctx, api.MultipleContentTypesWithoutParametersParams{
				Accept: http.AcceptHeaderNew(api.MediaTypeApplicationJSON),
			})
			a.NoError(err)

			a.IsType(&api.MultipleContentTypesWithoutParametersOKApplicationJSON{}, r)
			res := r.(*api.MultipleContentTypesWithoutParametersOKApplicationJSON)

			a.Equal("json data", res.Data)
		})
	})

	t.Run("With Parameters", func(t *testing.T) {
		t.Run("byte data", func(t *testing.T) {
			r, err := client.MultipleContentTypesWithParameters(ctx, api.MultipleContentTypesWithParametersParams{
				Accept: http.AcceptHeaderNew(api.MediaTypeApplicationOctetStream),
				Q:      "from unit test",
			})
			a.NoError(err)

			a.IsType(&api.MultipleContentTypesWithParametersOKApplicationOctetStream{}, r)
			res := r.(*api.MultipleContentTypesWithParametersOKApplicationOctetStream)

			data, err := io.ReadAll(res.Data)
			a.NoError(err)
			a.Equal([]byte("byte content with parameter from unit test"), data)
		})
		t.Run("json data", func(t *testing.T) {
			r, err := client.MultipleContentTypesWithParameters(ctx, api.MultipleContentTypesWithParametersParams{
				Accept: http.AcceptHeaderNew(api.MediaTypeApplicationJSON),
				Q:      "from unit test",
			})
			a.NoError(err)

			a.IsType(&api.MultipleContentTypesWithParametersOKApplicationJSON{}, r)
			res := r.(*api.MultipleContentTypesWithParametersOKApplicationJSON)

			a.Equal("json data with parameter from unit test", res.Data)
		})
	})
}

func TestResponsesAcceptHeader(t *testing.T) {
	ctx := context.Background()
	a, client, s := testResponsesAcceptServer(t, testHTTPResponsesAccept{})

	get := func(t *testing.T, path string, accept ...string) *nethttp.Response {
		req, err := nethttp.NewRequestWithContext(ctx, nethttp.MethodGet, s.URL+path, nil)
		require.NoError(t, err)
		for _, v := range accept {
			req.Header.Add("Accept", v)
		}
		resp, err := s.Client().Do(req)
		require.NoError(t, err)
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}

	t.Run("NoAcceptHeader", func(t *testing.T) {
		// Request without Accept header accepts any media type.
		resp := get(t, "/multipleContentTypesWithoutParameters")
		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, "application/octet-stream", resp.Header.Get("Content-Type"))

		// Client does not send empty Accept header.
		r, err := client.MultipleContentTypesWithoutParameters(ctx, api.MultipleContentTypesWithoutParametersParams{})
		a.NoError(err)
		a.IsType(&api.MultipleContentTypesWithoutParametersOKApplicationOctetStream{}, r)
	})
	t.Run("Weights", func(t *testing.T) {
		resp := get(t, "/multipleContentTypesWithoutParameters", "text/html, application/json;q=0.9")
		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, "application/json; charset=utf-8", resp.Header.Get("Content-Type"))
	})
	t.Run("AcceptQueryParameter", func(t *testing.T) {
		r, err := client.AcceptQueryParameter(ctx, api.AcceptQueryParameterParams{
			Accept: api.NewOptString("query"),
		})
		a.NoError(err)
		a.Equal(&api.AcceptQueryParameterOKApplicationJSON{Version: "query"}, r)
	})
	t.Run("ExplicitAcceptHeader", func(t *testing.T) {
		resp := get(t, "/explicitAcceptHeader", "application/json")
		require.Equal(t, nethttp.StatusOK, resp.StatusCode)

		r, err := client.ExplicitAcceptHeader(ctx, api.ExplicitAcceptHeaderParams{
			Accept: api.NewOptString("application/json"),
		})
		a.NoError(err)
		a.Equal(&api.ExplicitAcceptHeaderOKApplicationJSON{Version: "application/json"}, r)
	})
}
