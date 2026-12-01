package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_inline_name_conflict"
)

func TestInlineNameConflict(t *testing.T) {
	const input = `{"type":"ap","ap_type":"ap","channels":{"band5":[36,40]}}`

	var v api.Device
	require.NoError(t, v.Decode(jx.DecodeStr(input)))
	require.Equal(t, api.Device{
		Type:     api.DeviceTypeApValue,
		ApType:   api.NewOptDeviceTypeAp(api.DeviceTypeApAp),
		Channels: api.DeviceChannelsInline{"band5": api.DeviceChannels{36, 40}},
	}, v)
	require.NoError(t, v.Validate())

	var e jx.Encoder
	v.Encode(&e)
	require.JSONEq(t, input, e.String())
}
