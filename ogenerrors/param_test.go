package ogenerrors_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/openapi"
)

func TestDecodeParamErrorLocationCompatibility(t *testing.T) {
	t.Parallel()

	location := openapi.ParameterLocation("query")
	cause := errors.New("invalid integer")
	err := &ogenerrors.DecodeParamError{Name: "limit", In: location, Err: cause}

	require.True(t, err.In.Query())
	require.ErrorIs(t, err, cause)
	require.EqualError(t, err, `query: "limit": invalid integer`)
}
