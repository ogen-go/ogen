package integration

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/sample_api"
	"github.com/ogen-go/ogen/validate"
)

// trackingBody records whether it was read to EOF (drained) and closed.
type trackingBody struct {
	r       *strings.Reader
	drained bool
	closed  bool
}

func (b *trackingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if err == io.EOF {
		b.drained = true
	}
	return n, err
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// emptySecuritySource satisfies api.SecuritySource for operations without security.
type emptySecuritySource struct{}

func (emptySecuritySource) APIKey(context.Context, api.OperationName) (api.APIKey, error) {
	return api.APIKey{}, nil
}

// TestClientDrainsBodyOnUnexpectedContentType is a regression test for #1670:
// the generated client must read the response body to completion before closing
// it, even when the response can't be decoded (here, an unexpected Content-Type
// for a declared status code), so the net/http Transport can reuse the
// keep-alive TCP connection.
//
// The bare "unexpected status code" path is already drained by
// validate.UnexpectedStatusCodeWithResponse; the InvalidContentType path was
// not, which is the leak this exercises.
func TestClientDrainsBodyOnUnexpectedContentType(t *testing.T) {
	body := &trackingBody{r: strings.NewReader("upstream returned HTML error page")}

	rt := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK, // Declared status code...
			Status:     "200 OK",
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
			// ...but an unexpected Content-Type, so decoding fails.
			Header:  http.Header{"Content-Type": []string{"text/html"}},
			Body:    body,
			Request: r,
		}, nil
	})

	client, err := api.NewClient("https://example.com",
		emptySecuritySource{},
		api.WithClient(&http.Client{Transport: rt}),
	)
	require.NoError(t, err)

	_, err = client.NoAdditionalPropertiesTest(context.Background())
	require.Error(t, err, "undecodable response must be reported as an error")

	require.True(t, body.drained, "response body must be drained to EOF before close")
	require.True(t, body.closed, "response body must be closed")
}

// TestClientReturnsOnUnexpectedContentTypeWithUnfinishedBody is a regression
// test for #1849: a declared status with an unexpected Content-Type must return
// InvalidContentType promptly even when the response body never ends.
func TestClientReturnsOnUnexpectedContentTypeWithUnfinishedBody(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("response writer does not support flush")
			return
		}
		_, _ = w.Write([]byte("<html>chunk"))
		flusher.Flush()
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	srv.Start()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		close(release)
		cancel()
		srv.Close()
	})

	client, err := api.NewClient(srv.URL, emptySecuritySource{}, api.WithClient(&http.Client{}))
	require.NoError(t, err)

	errCh := make(chan error, 1)
	go func() {
		_, err := client.NoAdditionalPropertiesTest(ctx)
		errCh <- err
	}()

	select {
	case err := <-errCh:
		var ctErr *validate.InvalidContentTypeError
		require.ErrorAs(t, err, &ctErr)
		require.Equal(t, "text/html", ctErr.ContentType)
	case <-time.After(2 * time.Second):
		t.Fatal("client did not return InvalidContentType while the response body was unfinished")
	}
}

// TestClientReusesConnectionAfterUnexpectedContentType checks that a finite
// unexpected Content-Type response is still drained enough to reuse the
// HTTP/1.1 connection on a later successful call. See #1670.
func TestClientReusesConnectionAfterUnexpectedContentType(t *testing.T) {
	var calls atomic.Int32
	var newConns atomic.Int32

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("upstream returned HTML error page"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)

	client, err := api.NewClient(srv.URL, emptySecuritySource{}, api.WithClient(&http.Client{}))
	require.NoError(t, err)

	_, err = client.NoAdditionalPropertiesTest(context.Background())
	var ctErr *validate.InvalidContentTypeError
	require.ErrorAs(t, err, &ctErr)

	got, err := client.NoAdditionalPropertiesTest(context.Background())
	require.NoError(t, err)
	require.NotNil(t, got)

	require.Equal(t, int32(2), calls.Load())
	require.Equal(t, int32(1), newConns.Load(), "both calls must reuse a single HTTP/1.1 connection")
}
