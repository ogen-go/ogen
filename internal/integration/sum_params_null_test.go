package integration

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_sum_params_null"
)

type sumParamsNullHandler struct{}

func (sumParamsNullHandler) Search(ctx context.Context, params api.SearchParams) (*api.SearchOK, error) {
	v, ok := params.Token.Get()
	if !ok {
		return &api.SearchOK{Type: "unset"}, nil
	}
	var value string
	switch v.Type {
	case api.IntSearchToken:
		value = fmt.Sprint(v.Int)
	case api.StringSearchToken:
		value = v.String
	}
	return &api.SearchOK{Type: string(v.Type), Value: value}, nil
}

func TestSumParamsNull(t *testing.T) {
	ctx := context.Background()

	h, err := api.NewServer(sumParamsNullHandler{})
	require.NoError(t, err)
	s := httptest.NewServer(h)
	defer s.Close()

	t.Run("Client", func(t *testing.T) {
		client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
		require.NoError(t, err)

		for _, tt := range []struct {
			name  string
			token api.OptSearchToken
			want  api.SearchOK
		}{
			{"Unset", api.OptSearchToken{}, api.SearchOK{Type: "unset"}},
			{"Int", api.NewOptSearchToken(api.NewIntSearchToken(10)), api.SearchOK{Type: "int", Value: "10"}},
			{"String", api.NewOptSearchToken(api.NewStringSearchToken("foo")), api.SearchOK{Type: "string", Value: "foo"}},
			// Null is sent as an empty value, which is decoded as an empty string.
			{"Null", api.NewOptSearchToken(api.NewNullSearchToken(struct{}{})), api.SearchOK{Type: "string"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				res, err := client.Search(ctx, api.SearchParams{Token: tt.token})
				require.NoError(t, err)
				require.Equal(t, tt.want, *res)
			})
		}
	})
}
