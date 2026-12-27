package httpx

import (
	"bimbelin/internal/platform/middleware/requestid"
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
)

type ResponseEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func Write(w http.ResponseWriter, code int, args any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(args); err != nil {
		slog.Error("error encoding body", "error", err)

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(MsgInternalServer))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(buf.Bytes())
}

func WriteResponse(w http.ResponseWriter, code int, msg string, data any) {
	body := ResponseEnvelope{
		Code:    code,
		Message: msg,
		Data:    data,
	}

	Write(w, code, body)
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var ae *AppError
	if errors.As(err, &ae) && ae.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(ae.RetryAfter.Seconds()))))
	}

	code, body := susunError(r, err)
	Write(w, code, body)
}

func susunError(r *http.Request, err error) (int, ErrorEnvelope) {
	reqID, _ := r.Context().Value(requestid.IDKey).(string)

	code := http.StatusInternalServerError
	body := ErrorEnvelope{
		RequestID: reqID,
		Status:    string(ErrInternalServer),
		Message:   MsgInternalServer,
	}

	var ae *AppError
	if errors.As(err, &ae) && (ae.Code() < 500 || ae.Status == ErrServiceUnavailable) {
		code = ae.Code()
		body.Status = string(ae.Status)
		body.Message = ae.Reason
		body.Data = ae.Data
	}

	level := slog.LevelInfo
	if code >= 500 {
		level = slog.LevelError
	}
	slog.LogAttrs(r.Context(), level, "request gagal",
		slog.String("request_id", reqID),
		slog.Int("status", code),
		slog.Any("error", err),
	)

	return code, body
}
