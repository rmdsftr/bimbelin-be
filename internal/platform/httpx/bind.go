package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const maxBodyBytes = 1 << 20

func BindBody(w http.ResponseWriter, r *http.Request, input any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	if err := dec.Decode(input); err != nil {
		return bindError(err)
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return BadRequest("Request body hanya boleh berisi satu JSON", err)
	}

	return nil
}

func bindError(err error) error {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var sizeErr *http.MaxBytesError
	var targetErr *json.InvalidUnmarshalError

	switch {
	case errors.As(err, &targetErr):
		return InternalError("target BindBody harus berupa pointer", err)
	case errors.As(err, &sizeErr):
		return BadRequest("Ukuran request body terlalu besar", err)
	case errors.Is(err, io.EOF):
		return BadRequest("Request body tidak boleh kosong", err)
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return BadRequest("Format JSON tidak valid", err)
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return BadRequest("Struktur request body tidak sesuai", err)
		}
		return BadRequest(fmt.Sprintf("Field %s berisi tipe data yang tidak valid", typeErr.Field), err)
	}

	if field, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return BadRequest(fmt.Sprintf("Field %s tidak dikenal", strings.Trim(field, `"`)), err)
	}
	return BadRequest("Field pada request body tidak valid", err)
}

func BindQuery(r *http.Request, key string) (string, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return "", BadRequest(fmt.Sprintf("Query %s wajib diisi", key), nil)
	}
	return value, nil
}

func PathInt64(r *http.Request, key string) (int64, error) {
	n, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || n < 1 {
		return 0, BadRequest(fmt.Sprintf("Path %s tidak valid", key), err)
	}
	return n, nil
}

func PathUUID(r *http.Request, key string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(key))
	if err != nil {
		return uuid.Nil, BadRequest(fmt.Sprintf("Path %s tidak valid", key), err)
	}
	return id, nil
}

func QueryString(r *http.Request, key string) *string {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return nil
	}
	return &value
}

func QueryInt64(r *http.Request, key string) (*int64, error) {
	value := QueryString(r, key)
	if value == nil {
		return nil, nil
	}
	n, err := strconv.ParseInt(*value, 10, 64)
	if err != nil {
		return nil, BadRequest(fmt.Sprintf("Query %s harus berupa angka", key), err)
	}
	if n < 1 {
		return nil, BadRequest(fmt.Sprintf("Query %s tidak valid", key), nil)
	}
	return &n, nil
}

func QueryInt(r *http.Request, key string, fallback int) (int, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, BadRequest(fmt.Sprintf("Query %s harus berupa angka", key), err)
	}
	return n, nil
}
