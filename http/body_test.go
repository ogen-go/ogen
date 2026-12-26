package http

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type closeCountBody struct {
	io.Reader
	closes atomic.Int32
}

func (b *closeCountBody) Close() error {
	b.closes.Add(1)
	return nil
}

func TestDrainCloseNilAndNoBody(t *testing.T) {
	DrainClose(nil)
	DrainClose(http.NoBody)
}

func TestDrainCloseFiniteBody(t *testing.T) {
	r := strings.NewReader("small response body")
	body := &closeCountBody{Reader: r}

	DrainClose(body)

	require.Zero(t, r.Len(), "finite body smaller than the drain cap must be read to EOF")
	require.Equal(t, int32(1), body.closes.Load(), "Close must be called exactly once")
}

func TestDrainCloseStopsAtMaxBytes(t *testing.T) {
	payload := bytes.Repeat([]byte("a"), maxDrainBytes+1024)
	r := bytes.NewReader(payload)
	body := &closeCountBody{Reader: r}

	DrainClose(body)

	consumed := len(payload) - r.Len()
	require.LessOrEqual(t, consumed, maxDrainBytes, "drain must consume at most maxDrainBytes")
	require.Equal(t, int32(1), body.closes.Load(), "Close must be called exactly once")
}

func TestDrainCloseBlockingPipe(t *testing.T) {
	pr, pw := io.Pipe()
	t.Cleanup(func() {
		_ = pw.Close()
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		DrainClose(pr)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("DrainClose did not return while the reader was blocked")
	}
}
