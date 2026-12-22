package uri

import (
	"bytes"
	"io"
	"mime/multipart"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueryEncoderWriteMultipart(t *testing.T) {
	const key = `a"b\c`
	e := NewFormEncoder(map[string]string{key: "text/plain"})
	e.Values().Add(key, "value")
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	require.NoError(t, e.WriteMultipart(w))
	require.NoError(t, w.Close())

	p, err := multipart.NewReader(&buf, w.Boundary()).NextPart()
	require.NoError(t, err)
	require.Equal(t, `form-data; name="a\"b\\c"`, p.Header.Get("Content-Disposition"))
	require.Equal(t, "text/plain", p.Header.Get("Content-Type"))
	data, err := io.ReadAll(p)
	require.NoError(t, err)
	require.Equal(t, "value", string(data))
}

func BenchmarkQueryFormObject(b *testing.B) {
	e := &queryParamEncoder{
		receiver: &receiver{fields: []Field{
			{"name", "Alice"}, {"role", "admin"}, {"city", "Berlin"},
		}},
		values:    NewQueryEncoder().Values(),
		paramName: "user",
		style:     QueryStyleForm,
	}
	for b.Loop() {
		if err := e.encodeObject(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQueryEncoderWriteMultipart(b *testing.B) {
	for name, key := range map[string]string{"Plain": "field", "Escaped": `a"b\c`} {
		b.Run(name, func(b *testing.B) {
			e := NewFormEncoder(map[string]string{key: "text/plain"})
			e.Values().Add(key, "value")
			w := multipart.NewWriter(io.Discard)
			b.ReportAllocs()
			for b.Loop() {
				if err := e.WriteMultipart(w); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
