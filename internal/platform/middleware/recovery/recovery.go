package recovery

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/requestid"
)

type responseTracker struct {
	http.ResponseWriter
	started bool
}

func (t *responseTracker) WriteHeader(code int) {
	if code >= 200 {
		t.started = true
	}
	t.ResponseWriter.WriteHeader(code)
}

func (t *responseTracker) Write(b []byte) (int, error) {
	t.started = true
	return t.ResponseWriter.Write(b)
}

func (t *responseTracker) Unwrap() http.ResponseWriter {
	return t.ResponseWriter
}

func New(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracker := &responseTracker{ResponseWriter: w}

		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}

			reqID, _ := r.Context().Value(requestid.IDKey).(string)
			slog.LogAttrs(r.Context(), slog.LevelError, "panic",
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("error", fmt.Sprint(rec)),
				slog.String("stack", string(debug.Stack())),
			)

			if tracker.started {
				panic(http.ErrAbortHandler)
			}

			w.Header().Del("Content-Length")
			w.Header().Del("Content-Encoding")
			httpx.Write(w, http.StatusInternalServerError, httpx.ErrorEnvelope{
				RequestID: reqID,
				Status:    string(httpx.ErrInternalServer),
				Message:   httpx.MsgInternalServer,
			})
		}()

		next.ServeHTTP(tracker, r)
	})
}
