package master

import "bimbelin/internal/helpers/pagination"

type CreateMapel struct {
	NamaMapel string `json:"nama_mapel"`
}

type UpdateMapel struct {
	NamaMapel string `json:"nama_mapel"`
}

type HapusMapel struct {
	SoftDelete bool `json:"soft_delete"`
}

type Mapel struct {
	ID          int64  `json:"id"`
	NamaMapel   string `json:"nama_mapel"`
	IsActive    bool   `json:"is_active"`
	TotalMateri int64  `json:"total_materi"`
	TotalTutor  int64  `json:"total_tutor"`
}

type MapelFilter struct {
	IsActive *bool
	Paging   pagination.Params
}
