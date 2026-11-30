package integration

import (
	"context"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_duplicate_response_types"
)

type duplicateResponseTypesHandler struct{}

func (duplicateResponseTypesHandler) TestOperation(ctx context.Context, req *api.TestOperationReq) (api.TestOperationRes, error) {
	code, err := strconv.Atoi(req.Message.Value)
	if err != nil {
		return nil, err
	}
	return &api.CommonResponseStatusCode{
		StatusCode: code,
		Response:   api.CommonResponse{Status: "ok", Data: req.Message.Value},
	}, nil
}

func (duplicateResponseTypesHandler) NewError(ctx context.Context, err error) *api.ErrorResponseStatusCode {
	return &api.ErrorResponseStatusCode{
		StatusCode: 500,
		Response:   api.ErrorResponse{Error: err.Error()},
	}
}

func TestDuplicateResponseTypes(t *testing.T) {
	ctx := context.Background()

	h, err := api.NewServer(duplicateResponseTypesHandler{})
	require.NoError(t, err)
	s := httptest.NewServer(h)
	defer s.Close()

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	require.NoError(t, err)

	// 2XX and 3XX responses share the same schema.
	for _, code := range []int{200, 201, 300} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			msg := strconv.Itoa(code)
			res, err := client.TestOperation(ctx, &api.TestOperationReq{Message: api.NewOptString(msg)})
			require.NoError(t, err)
			require.Equal(t, &api.CommonResponseStatusCode{
				StatusCode: code,
				Response:   api.CommonResponse{Status: "ok", Data: msg},
			}, res)
		})
	}
}
