package optional

import (
	"bytes"
	"encoding/json"
)

type Value[T any] struct {
	Set  bool
	Null bool
	V    T
}

func (o *Value[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.V)
}
