package integration

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/sample_err"
	"github.com/ogen-go/ogen/ogenerrors"
)

type sampleErrServer struct{}

func (s sampleErrServer) DataCreate(ctx context.Context, req api.OptData) (*api.Data, error) {
	panic("implement me")
}

func (s sampleErrServer) DataGet(ctx context.Context) (*api.Data, error) {
	return nil, &api.ErrorStatusCode{
		StatusCode: 500,
		Response: api.Error{
			Code:    -200,
			Message: "Ok (false)",
		},
	}
}

func (s sampleErrServer) DataGetByID(ctx context.Context, params api.DataGetByIDParams) (*api.Data, error) {
	panic("implement me")
}

func (s sampleErrServer) NewError(ctx context.Context, err error) *api.ErrorStatusCode {
	var (
		paramsErr  *ogenerrors.DecodeParamsError
		requestErr *ogenerrors.DecodeRequestError
	)
	switch {
	case errors.As(err, &paramsErr):
		return &api.ErrorStatusCode{
			StatusCode: http.StatusBadRequest,
			Response:   api.Error{Code: 1, Message: "invalid params"},
		}
	case errors.As(err, &requestErr):
		return &api.ErrorStatusCode{
			StatusCode: http.StatusBadRequest,
			Response:   api.Error{Code: 2, Message: "invalid request"},
		}
	}
	panic("unexpected error: " + err.Error())
}

func TestConvenientErrors(t *testing.T) {
	h, err := api.NewServer(&sampleErrServer{})
	require.NoError(t, err)

	s := httptest.NewServer(h)
	defer s.Close()

	client, err := api.NewClient(s.URL)
	require.NoError(t, err)
	ctx := context.Background()

	_, getErr := client.DataGet(ctx)
	var statusErr *api.ErrorStatusCode
	require.ErrorAs(t, getErr, &statusErr)
	require.Equal(t, "code 500: {Code:-200 Message:Ok (false)}", statusErr.Error())
}

func TestConvenientErrorsDecode(t *testing.T) {
	h, err := api.NewServer(&sampleErrServer{})
	require.NoError(t, err)

	s := httptest.NewServer(h)
	defer s.Close()

	for _, tt := range []struct {
		name   string
		method string
		path   string
		body   string
		want   string
	}{
		{"Params", http.MethodGet, "/data/foo", "", `{"code":1,"message":"invalid params"}`},
		{"Request", http.MethodPost, "/data", "{", `{"code":2,"message":"invalid request"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, s.URL+tt.path, strings.NewReader(tt.body))
			require.NoError(t, err)
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			resp, err := s.Client().Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			require.Equal(t, http.StatusBadRequest, resp.StatusCode)
			var sb strings.Builder
			_, err = io.Copy(&sb, resp.Body)
			require.NoError(t, err)
			require.JSONEq(t, tt.want, sb.String())
		})
	}
}
