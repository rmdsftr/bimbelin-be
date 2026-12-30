package master

import (
	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/pagination"

	"github.com/google/uuid"
)

type CreateMateri struct {
	MapelID   int64   `json:"mapel_id"`
	JenjangID int64   `json:"jenjang_id"`
	Topik     string  `json:"topik"`
	Deskripsi *string `json:"deskripsi"`
}

type Materi struct {
	ID          int64   `json:"id"`
	MapelID     int64   `json:"mapel_id"`
	NamaMapel   string  `json:"nama_mapel"`
	JenjangID   int64   `json:"jenjang_id"`
	NamaJenjang string  `json:"nama_jenjang"`
	Topik       string  `json:"topik"`
	Deskripsi   *string `json:"deskripsi"`
	Urutan      int16   `json:"urutan"`
	IsActive    bool    `json:"is_active"`
}

type ListMateriParams struct {
	Jenjang string
	Mapel   string
	Search  string
	Status  string
	Paging  pagination.Params
}

type MateriFilter struct {
	TutorID  *uuid.UUID
	Jenjang  *string
	Mapel    *string
	Search   *string
	IsActive bool
	Paging   pagination.Params
}

type UpdateMateri struct {
	Topik     optional.Value[string] `json:"topik"`
	Deskripsi optional.Value[string] `json:"deskripsi"`
}

type UpdateUrutanMateri struct {
	MapelID   int64   `json:"mapel_id"`
	JenjangID int64   `json:"jenjang_id"`
	IDs       []int64 `json:"ids"`
}

type PerubahanUrutan struct {
	NamaMapel   string
	NamaJenjang string
	Berubah     bool
}
