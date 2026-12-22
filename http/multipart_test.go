package http

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"

	"github.com/go-faster/errors"
	"github.com/stretchr/testify/require"
)

func TestCreateMultipartBody(t *testing.T) {
	t.Run("WriteError", func(t *testing.T) {
		testErr := errors.New("test error")
		reader, _ := CreateMultipartBody(func(mw *multipart.Writer) error {
			return testErr
		})

		_, err := io.ReadAll(reader)
		require.ErrorIs(t, err, testErr)
	})
	t.Run("Good", func(t *testing.T) {
		reader, boundary := CreateMultipartBody(func(mw *multipart.Writer) error {
			w, err := mw.CreateFormFile("file", "file.txt")
			if err != nil {
				return err
			}
			_, err = io.WriteString(w, "text data")
			return err
		})

		a := require.New(t)
		a.Regexp(`^[0-9a-f]{60}$`, boundary)
		var s strings.Builder
		_, err := io.Copy(&s, reader)
		a.NoError(err)

		expected := fmt.Sprintf("--%[1]s"+"\r\n"+
			`Content-Disposition: form-data; name="file"; filename="file.txt"`+"\r\n"+
			`Content-Type: application/octet-stream`+"\r\n\r\n"+
			`text data`+"\r\n"+
			`--%[1]s--`+"\r\n", boundary)
		a.Equal(expected, s.String())
	})
}

func TestMultipartFileHeaders(t *testing.T) {
	m := MultipartFile{Name: `f\o"o.txt`}
	h := m.headers(`a"b\c`)
	require.Equal(t, `form-data; name="a\"b\\c"; filename="f\\o\"o.txt"`, h.Get("Content-Disposition"))
	require.Equal(t, "application/octet-stream", h.Get("Content-Type"))
	m.Header = textproto.MIMEHeader{"Content-Type": {"text/plain"}}
	require.Equal(t, "text/plain", m.headers("file").Get("Content-Type"))
}

func BenchmarkMultipartFileHeaders(b *testing.B) {
	for name, filename := range map[string]string{"Plain": "file.txt", "Escaped": `f\o"o.txt`} {
		b.Run(name, func(b *testing.B) {
			m := MultipartFile{Name: filename}
			b.ReportAllocs()
			for b.Loop() {
				m.headers("file")
			}
		})
	}
}

func BenchmarkRandomBoundary(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		randomBoundary()
	}
}
