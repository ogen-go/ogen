package integration

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	ht "github.com/ogen-go/ogen/http"
	api "github.com/ogen-go/ogen/internal/integration/test_content_type_params"
)

type contentTypeParamsHandler struct{}

var _ api.Handler = contentTypeParamsHandler{}

func (contentTypeParamsHandler) GetVersioned(_ context.Context, params api.GetVersionedParams) (api.GetVersionedRes, error) {
	if params.Accept.MatchesContentType(api.MediaTypeApplicationVndOgenJSONVersion2) {
		return &api.V2{FirstName: "John", LastName: "Doe"}, nil
	}
	return &api.V1{Name: "John Doe"}, nil
}

func (contentTypeParamsHandler) PostVersioned(_ context.Context, req api.PostVersionedReq) (string, error) {
	switch req := req.(type) {
	case *api.V1:
		return "v1 " + req.Name, nil
	case *api.V2:
		return "v2 " + req.FirstName + " " + req.LastName, nil
	default:
		return "", nil
	}
}

func (contentTypeParamsHandler) GetMixed(_ context.Context, params api.GetMixedParams) (api.GetMixedRes, error) {
	// Media range with parameters does not match media type without them.
	if params.Accept.MatchesContentType(api.MediaTypeApplicationVndOgenJSON) {
		return &api.V1{Name: "John Doe"}, nil
	}
	return &api.V2{FirstName: "John", LastName: "Doe"}, nil
}

func (contentTypeParamsHandler) GetSameSchema(context.Context) (*api.V1, error) {
	// Content types with the same schema are merged.
	return &api.V1{Name: "John Doe"}, nil
}

func TestContentTypeParams(t *testing.T) {
	ctx := context.Background()

	srv, err := api.NewServer(contentTypeParamsHandler{})
	require.NoError(t, err)
	s := httptest.NewServer(srv)
	t.Cleanup(s.Close)

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	require.NoError(t, err)

	do := func(t *testing.T, method, path, contentType, accept, body string) (string, string) {
		req, err := http.NewRequestWithContext(ctx, method, s.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := s.Client().Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return resp.Header.Get("Content-Type"), string(data)
	}

	t.Run("ResponseHeader", func(t *testing.T) {
		ct, _ := do(t, http.MethodGet, "/versioned", "", "application/vnd.ogen+json; version=2", "")
		require.Equal(t, "application/vnd.ogen+json; version=2", ct)

		ct, _ = do(t, http.MethodGet, "/versioned", "", "application/vnd.ogen+json;version=1", "")
		require.Equal(t, "application/vnd.ogen+json; version=1", ct)

		ct, _ = do(t, http.MethodGet, "/mixed", "", "", "")
		require.Equal(t, "application/vnd.ogen+json", ct)
	})
	t.Run("ResponseDecode", func(t *testing.T) {
		res, err := client.GetVersioned(ctx, api.GetVersionedParams{
			Accept: ht.AcceptHeaderNew(api.MediaTypeApplicationVndOgenJSONVersion2),
		})
		require.NoError(t, err)
		require.Equal(t, &api.V2{FirstName: "John", LastName: "Doe"}, res)

		res, err = client.GetVersioned(ctx, api.GetVersionedParams{
			Accept: ht.AcceptHeaderNew(api.MediaTypeApplicationVndOgenJSONVersion1),
		})
		require.NoError(t, err)
		require.Equal(t, &api.V1{Name: "John Doe"}, res)
	})
	t.Run("MixedResponseDecode", func(t *testing.T) {
		res, err := client.GetMixed(ctx, api.GetMixedParams{})
		require.NoError(t, err)
		require.Equal(t, &api.V1{Name: "John Doe"}, res)

		res, err = client.GetMixed(ctx, api.GetMixedParams{
			Accept: ht.AcceptHeaderNew(api.MediaTypeApplicationVndOgenJSONVersion2),
		})
		require.NoError(t, err)
		require.Equal(t, &api.V2{FirstName: "John", LastName: "Doe"}, res)
	})
	t.Run("SameSchema", func(t *testing.T) {
		res, err := client.GetSameSchema(ctx)
		require.NoError(t, err)
		require.Equal(t, &api.V1{Name: "John Doe"}, res)
	})
	t.Run("RequestDecode", func(t *testing.T) {
		res, err := client.PostVersioned(ctx, &api.V2{FirstName: "John", LastName: "Doe"})
		require.NoError(t, err)
		require.Equal(t, "v2 John Doe", res)

		res, err = client.PostVersioned(ctx, &api.V1{Name: "John Doe"})
		require.NoError(t, err)
		require.Equal(t, "v1 John Doe", res)

		// Parameter values are compared exactly, other parameters are ignored.
		_, body := do(t, http.MethodPost, "/versioned", "application/vnd.ogen+json; charset=utf-8; version=2", "", `{"firstName":"A","lastName":"B"}`)
		require.Equal(t, `"v2 A B"`, body)

		_, body = do(t, http.MethodPost, "/versioned", "application/vnd.ogen+json; version=3", "", `{"name":"A"}`)
		require.Contains(t, body, "unexpected Content-Type")
	})
}
