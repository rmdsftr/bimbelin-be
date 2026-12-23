package pagination

import (
	"fmt"
	"math"
	"net/http"

	"bimbelin/internal/platform/httpx"
)

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
)

type Params struct {
	Page     int
	PageSize int
}

func FromRequest(r *http.Request) (Params, error) {
	page, err := httpx.QueryInt(r, "page", 1)
	if err != nil {
		return Params{}, err
	}

	pageSize, err := httpx.QueryInt(r, "page_size", DefaultPageSize)
	if err != nil {
		return Params{}, err
	}

	if page < 1 {
		return Params{}, httpx.BadRequest("Query page minimal 1", nil)
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return Params{}, httpx.BadRequest(fmt.Sprintf("Query page_size harus antara 1 dan %d", MaxPageSize), nil)
	}
	if page-1 > math.MaxInt32/pageSize {
		return Params{}, httpx.BadRequest("Query page terlalu besar", nil)
	}

	return Params{Page: page, PageSize: pageSize}, nil
}

func (p Params) Limit() int32 {
	return int32(p.PageSize)
}

func (p Params) Offset() int32 {
	return int32((p.Page - 1) * p.PageSize)
}

type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func NewPage[T any](items []T, total int64, p Params) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{
		Items:    items,
		Total:    total,
		Page:     p.Page,
		PageSize: p.PageSize,
	}
}
