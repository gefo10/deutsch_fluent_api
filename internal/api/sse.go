package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// errSSEUnsupported is returned when the underlying ResponseWriter does not
// support http.Flusher and so cannot deliver Server-Sent Events.
var errSSEUnsupported = errors.New("streaming not supported by this connection")

// sseWriter writes named Server-Sent Events with JSON payloads.
// Each call to writeEvent flushes immediately so the client sees the event
// in real time. Not safe for concurrent use — callers must serialize writes.
type sseWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

// newSSEWriter prepares the response for an SSE stream and returns a writer.
// Returns errSSEUnsupported if the ResponseWriter does not implement http.Flusher.
// On success the response headers are written and the connection is held open.
func newSSEWriter(w http.ResponseWriter) (*sseWriter, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, errSSEUnsupported
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	return &sseWriter{w: w, flusher: flusher}, nil
}

// writeEvent serializes data as JSON and writes a named SSE event to the client,
// then flushes. Returns the underlying write error if the connection is closed.
func (s *sseWriter) writeEvent(event string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshalling SSE payload: %w", err)
	}

	// SSE frame: "event: <name>\ndata: <json>\n\n". JSON payloads from
	// json.Marshal never contain raw newlines so a single data: line is safe.
	var b strings.Builder
	b.WriteString("event: ")
	b.WriteString(event)
	b.WriteString("\ndata: ")
	b.Write(payload)
	b.WriteString("\n\n")

	if _, err := s.w.Write([]byte(b.String())); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
