package integration

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_formatted_string_enum"
)

type formattedStringEnumHandler struct {
	params api.PostEnumsParams
}

func (h *formattedStringEnumHandler) PostEnums(ctx context.Context, req *api.Enums, params api.PostEnumsParams) (*api.Enums, error) {
	h.params = params
	return req, nil
}

func TestFormattedStringEnum(t *testing.T) {
	ctx := context.Background()
	a := require.New(t)

	h := &formattedStringEnumHandler{}
	srv, err := api.NewServer(h)
	a.NoError(err)
	s := httptest.NewServer(srv)
	defer s.Close()

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	a.NoError(err)

	req := &api.Enums{
		UUID: api.UUIDEnum6ba7b8109dad11d180b400c04fd430c8,
		IP:   api.NewOptEnumsIP(api.EnumsIP1),
		URI:  api.NewOptEnumsURI(api.EnumsURIHTTPSExampleCom),
		Byte: api.NewOptEnumsByte(api.EnumsByteAGVsbG8),
	}
	params := api.PostEnumsParams{
		ID:  api.UUIDEnum0b8e3c4e7f0a4a8e9a2b3c1d2e4f5a6b,
		MAC: api.MACEnum112233445566,
		Num: api.Int32Enum2,
	}
	resp, err := client.PostEnums(ctx, req, params)
	a.NoError(err)
	a.Equal(req, resp)
	a.Equal(params, h.params)

	// Values outside of the enum are rejected, even if they match the format.
	var e api.Enums
	a.NoError(e.Decode(jx.DecodeStr(`{"uuid":"00000000-0000-0000-0000-000000000000"}`)))
	a.Error(e.Validate())
}
