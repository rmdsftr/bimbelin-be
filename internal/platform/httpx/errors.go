package httpx

import (
	"net/http"
	"time"
)

type ErrStatus string

const (
	ErrNotFound           ErrStatus = "NOT_FOUND"
	ErrBadRequest         ErrStatus = "BAD_REQUEST"
	ErrUnauthorized       ErrStatus = "UNAUTHORIZED"
	ErrTokenExpired       ErrStatus = "TOKEN_EXPIRED"
	ErrForbidden          ErrStatus = "FORBIDDEN"
	ErrConflict           ErrStatus = "CONFLICT"
	ErrTooManyRequests    ErrStatus = "TOO_MANY_REQUESTS"
	ErrInternalServer     ErrStatus = "INTERNAL_SERVER_ERROR"
	ErrServiceUnavailable ErrStatus = "SERVICE_UNAVAILABLE"
)

const MsgInternalServer = "Terjadi kesalahan pada server"

type AppError struct {
	Status     ErrStatus
	Reason     string
	Cause      error
	Data       any
	RetryAfter time.Duration
}

type ErrorEnvelope struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
}

func (ae *AppError) WithData(data any) *AppError {
	ae.Data = data
	return ae
}

func (ae *AppError) Error() string {
	if ae.Cause == nil {
		return ae.Reason
	}
	return ae.Reason + ": " + ae.Cause.Error()
}

func (ae *AppError) Unwrap() error {
	return ae.Cause
}

func (ae *AppError) Code() int {
	switch ae.Status {
	case ErrNotFound:
		return http.StatusNotFound
	case ErrBadRequest:
		return http.StatusBadRequest
	case ErrUnauthorized, ErrTokenExpired:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrConflict:
		return http.StatusConflict
	case ErrTooManyRequests:
		return http.StatusTooManyRequests
	case ErrServiceUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func NotFound(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrNotFound,
		Reason: reason,
		Cause:  cause,
	}
}

func InternalError(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrInternalServer,
		Reason: reason,
		Cause:  cause,
	}
}

func BadRequest(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrBadRequest,
		Reason: reason,
		Cause:  cause,
	}
}

func Unauthorized(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrUnauthorized,
		Reason: reason,
		Cause:  cause,
	}
}

func TokenExpired(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrTokenExpired,
		Reason: reason,
		Cause:  cause,
	}
}

func Forbidden(reason string) *AppError {
	return &AppError{
		Status: ErrForbidden,
		Reason: reason,
	}
}

func Conflict(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrConflict,
		Reason: reason,
		Cause:  cause,
	}
}

func TooManyRequests(reason string, retryAfter time.Duration) *AppError {
	return &AppError{
		Status:     ErrTooManyRequests,
		Reason:     reason,
		RetryAfter: retryAfter,
	}
}

func ServiceUnavailable(reason string, cause error) *AppError {
	return &AppError{
		Status: ErrServiceUnavailable,
		Reason: reason,
		Cause:  cause,
	}
}
