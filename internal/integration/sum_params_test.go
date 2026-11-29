package integration

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_sum_params"
)

type sumParamsHandler struct{}

var _ api.Handler = sumParamsHandler{}

//nolint:revive // Method name is defined by the generated Handler interface.
func (sumParamsHandler) GetItemById(_ context.Context, params api.GetItemByIdParams) (*api.GetItemByIdOK, error) {
	id := params.ID
	var v string
	switch id.Type {
	case api.UUIDGetItemByIdID:
		v = id.UUID.String()
	case api.IntGetItemByIdID:
		v = fmt.Sprint(id.Int)
	}
	return &api.GetItemByIdOK{
		ID:      api.NewOptString(v),
		Message: api.NewOptString(string(id.Type)),
	}, nil
}

func (sumParamsHandler) SearchItems(_ context.Context, params api.SearchItemsParams) (*api.SearchItemsOK, error) {
	f, ok := params.Filter.Get()
	if !ok {
		return &api.SearchItemsOK{Results: []string{}}, nil
	}
	return &api.SearchItemsOK{Results: []string{string(f.Type)}}, nil
}

func (sumParamsHandler) NewError(_ context.Context, err error) *api.ErrRespStatusCode {
	return &api.ErrRespStatusCode{
		StatusCode: http.StatusBadRequest,
		Response:   api.ErrResp{Error: api.NewOptString(err.Error())},
	}
}

func TestSumParams(t *testing.T) {
	ctx := context.Background()

	srv, err := api.NewServer(sumParamsHandler{})
	require.NoError(t, err)
	s := httptest.NewServer(srv)
	t.Cleanup(s.Close)

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	require.NoError(t, err)

	t.Run("PathFirstVariant", func(t *testing.T) {
		id := uuid.MustParse("b5c0b1ce-1b8a-4c39-9a6f-2a8c4b0d2e51")
		res, err := client.GetItemById(ctx, api.GetItemByIdParams{ID: api.NewUUIDGetItemByIdID(id)})
		require.NoError(t, err)
		require.Equal(t, id.String(), res.ID.Or(""))
		require.Equal(t, string(api.UUIDGetItemByIdID), res.Message.Or(""))
	})
	t.Run("PathSecondVariant", func(t *testing.T) {
		// See https://github.com/ogen-go/ogen/issues/1649.
		res, err := client.GetItemById(ctx, api.GetItemByIdParams{ID: api.NewIntGetItemByIdID(42)})
		require.NoError(t, err)
		require.Equal(t, "42", res.ID.Or(""))
		require.Equal(t, string(api.IntGetItemByIdID), res.Message.Or(""))
	})
	t.Run("PathNoVariant", func(t *testing.T) {
		resp, err := s.Client().Get(s.URL + "/items/foo")
		require.NoError(t, err)
		_ = resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
	t.Run("Query", func(t *testing.T) {
		res, err := client.SearchItems(ctx, api.SearchItemsParams{
			Filter: api.NewOptSearchItemsFilter(api.NewStringSearchItemsFilter("foo")),
		})
		require.NoError(t, err)
		require.Equal(t, []string{"string"}, res.Results)
	})
}
