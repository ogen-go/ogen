package http

import (
	"io"
	"net/http"
	"time"
)

const (
	// maxDrainBytes is the drain cap used before closing a response body.
	maxDrainBytes = 256 << 10
	// drainTimeout is how long DrainClose waits for a drain attempt, and again
	// for the drain worker to exit after Close.
	drainTimeout = 50 * time.Millisecond
)

// DrainClose drains a bounded amount of body and then closes it.
//
// Drain stops after maxDrainBytes or drainTimeout so a stalled or oversized
// body cannot block the caller. Close errors are ignored.
func DrainClose(body io.ReadCloser) {
	if body == nil || body == http.NoBody {
		return
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = io.CopyN(io.Discard, body, maxDrainBytes)
	}()

	timer := time.NewTimer(drainTimeout)
	select {
	case <-done:
		timer.Stop()
	case <-timer.C:
		timer.Stop()
	}

	_ = body.Close()

	select {
	case <-done:
		return
	default:
	}

	timer = time.NewTimer(drainTimeout)
	select {
	case <-done:
		timer.Stop()
	case <-timer.C:
		timer.Stop()
	}
}
