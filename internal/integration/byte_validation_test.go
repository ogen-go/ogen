package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_byte_validation"
)

type byteValidationHandler struct{}

var _ api.Handler = byteValidationHandler{}

func (byteValidationHandler) PostKey(_ context.Context, req *api.Key, _ api.PostKeyParams) (*api.Key, error) {
	return req, nil
}

func TestByteValidation(t *testing.T) {
	t.Run("JSON", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			input string
			ok    bool
		}{
			// "hello!" is "aGVsbG8h" in base64: matches the pattern, length 8.
			{"Valid", `{"data":"aGVsbG8h"}`, true},
			// 7 bytes are 12 base64 characters.
			{"TooLong", `{"data":"aGVsbG8hIQ=="}`, false},
			// 2 bytes are 4 base64 characters.
			{"ListItemValid", `{"data":"aGk=","list":["aGk="]}`, true},
			// 1 byte is 4 base64 characters, so minLength 4 is satisfied.
			{"ListItemOneByte", `{"data":"aGk=","list":["aA=="]}`, true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				var k api.Key
				require.NoError(t, k.Decode(jx.DecodeStr(tt.input)))
				if err := k.Validate(); tt.ok {
					require.NoError(t, err)
				} else {
					require.Error(t, err)
				}
			})
		}
	})

	t.Run("Client", func(t *testing.T) {
		ctx := context.Background()

		srv, err := api.NewServer(byteValidationHandler{})
		require.NoError(t, err)
		s := httptest.NewServer(srv)
		t.Cleanup(s.Close)

		client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
		require.NoError(t, err)

		// Raw bytes do not match the base64 pattern, but their encoding does.
		key := []byte{0xff, 0xfe, 0xfd}
		resp, err := client.PostKey(ctx, &api.Key{Data: key}, api.PostKeyParams{Token: []byte("abc")})
		require.NoError(t, err)
		require.Equal(t, key, resp.Data)
	})

	t.Run("Parameter", func(t *testing.T) {
		srv, err := api.NewServer(byteValidationHandler{})
		require.NoError(t, err)

		for _, tt := range []struct {
			token string
			code  int
		}{
			// Parameters are not base64 encoded, so the raw value is validated.
			{"abc", http.StatusOK},
			{"YWJj", http.StatusBadRequest},
			{"abcde", http.StatusBadRequest},
		} {
			t.Run(tt.token, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/key?token="+tt.token, strings.NewReader(`{"data":"aGk="}`))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				srv.ServeHTTP(w, req)
				require.Equal(t, tt.code, w.Code, w.Body.String())
			})
		}
	})
}
