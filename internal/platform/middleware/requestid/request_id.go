package requestid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

type contextKey string

const IDKey contextKey = "request_id"
const HeaderKey = "X-Request-ID"

func requestID() string {
	var buf = make([]byte, 8)
	_, err := rand.Read(buf)
	if err != nil {
		return "req-" + strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return "req-" + hex.EncodeToString(buf)
}

func New(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := requestID()

		ctx := context.WithValue(r.Context(), IDKey, req)
		r = r.WithContext(ctx)

		w.Header().Set(HeaderKey, req)

		next.ServeHTTP(w, r)
	})
}
