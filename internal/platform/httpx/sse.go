package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func MulaiStream(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_ = http.NewResponseController(w).Flush()
}

func WriteEvent(w http.ResponseWriter, event string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encode event %s: %w", event, err)
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b); err != nil {
		return err
	}
	return http.NewResponseController(w).Flush()
}

func WriteErrorEvent(w http.ResponseWriter, r *http.Request, err error) error {
	_, body := susunError(r, err)
	return WriteEvent(w, "error", body)
}
