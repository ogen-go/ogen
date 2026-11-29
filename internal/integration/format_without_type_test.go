package integration

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_format_without_type"
)

func TestFormatWithoutType(t *testing.T) {
	// Untyped values are kept as raw JSON, format is ignored.
	const input = `{"date":"29/11/2026","time":10,"uuid":null}`

	var v api.TimestampOK
	require.NoError(t, v.Decode(jx.DecodeStr(input)))
	require.JSONEq(t, `"29/11/2026"`, string(v.Date))
	require.JSONEq(t, `10`, string(v.Time))
	require.JSONEq(t, `null`, string(v.UUID))

	e := jx.Encoder{}
	v.Encode(&e)
	require.JSONEq(t, input, e.String())
}
