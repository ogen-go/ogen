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

	api "github.com/ogen-go/ogen/internal/integration/sample_api"
)

type requestCloseBody struct {
	r        io.Reader
	readErr  error
	closeErr error
	closes   int
}

func (b *requestCloseBody) Read(p []byte) (int, error) {
	if b.readErr != nil {
		return 0, b.readErr
	}
	if b.r == nil {
		return 0, io.EOF
	}
	return b.r.Read(p)
}

func (b *requestCloseBody) Close() error {
	b.closes++
	return b.closeErr
}

type requestBodyCloseHandler struct {
	api.UnimplementedHandler
	called bool
	got    api.OptString
}

func (h *requestBodyCloseHandler) PetUpdateNamePost(_ context.Context, req api.OptString) (*api.PetUpdateNamePostDef, error) {
	h.called = true
	h.got = req
	return &api.PetUpdateNamePostDef{StatusCode: http.StatusOK}, nil
}

func TestRequestBodyClose(t *testing.T) {
	t.Run("decoded_json_body_closed_once", func(t *testing.T) {
		h := &requestBodyCloseHandler{}
		var gotErr error
		srv, err := api.NewServer(
			h,
			nil,
			api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, cbErr error) {
				gotErr = cbErr
				w.WriteHeader(http.StatusBadRequest)
			}),
		)
		require.NoError(t, err)

		body := &requestCloseBody{r: strings.NewReader(`"fluffy"`)}
		req := httptest.NewRequest(http.MethodPost, "/pet/updateName", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		require.NoError(t, gotErr)
		require.True(t, h.called)
		require.Equal(t, api.NewOptString("fluffy"), h.got)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, 1, body.closes)
	})

	t.Run("read_error_joins_close_error", func(t *testing.T) {
		errRead := errors.New("body read failed")
		errClose := errors.New("body close failed")

		h := &requestBodyCloseHandler{}
		var gotErr error
		srv, err := api.NewServer(
			h,
			nil,
			api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, cbErr error) {
				gotErr = cbErr
				w.WriteHeader(http.StatusBadRequest)
			}),
		)
		require.NoError(t, err)

		body := &requestCloseBody{
			readErr:  errRead,
			closeErr: errClose,
		}
		req := httptest.NewRequest(http.MethodPost, "/pet/updateName", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		require.False(t, h.called)
		require.Equal(t, 1, body.closes)
		require.Error(t, gotErr)
		require.ErrorIs(t, gotErr, errRead)
		require.ErrorIs(t, gotErr, errClose)
	})

	t.Run("close_error_after_eof_reaches_handler", func(t *testing.T) {
		errClose := errors.New("body close failed after eof")

		h := &requestBodyCloseHandler{}
		var gotErr error
		srv, err := api.NewServer(
			h,
			nil,
			api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, cbErr error) {
				gotErr = cbErr
				w.WriteHeader(http.StatusBadRequest)
			}),
		)
		require.NoError(t, err)

		body := &requestCloseBody{
			r:        strings.NewReader(`"fluffy"`),
			closeErr: errClose,
		}
		req := httptest.NewRequest(http.MethodPost, "/pet/updateName", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		require.NoError(t, gotErr)
		require.True(t, h.called)
		require.Equal(t, api.NewOptString("fluffy"), h.got)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, 1, body.closes)
	})
}
