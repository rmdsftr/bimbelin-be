package pertemuan

import (
	"mime/multipart"

	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/pagination"
)

type CreatePertemuanRequest struct {
	MapelID     int64        `json:"mapel_id"`
	Siswa       []SiswaInput `json:"siswa"`
	Tutor       []TutorInput `json:"tutor"`
	Tanggal     string       `json:"tanggal"`
	JamMulai    string       `json:"jam_mulai"`
	DurasiMenit int16        `json:"durasi_menit"`
	Lokasi      string       `json:"lokasi"`
	Catatan     string       `json:"catatan"`
}

type UbahPertemuanRequest struct {
	Tanggal     optional.Value[string] `json:"tanggal"`
	JamMulai    optional.Value[string] `json:"jam_mulai"`
	DurasiMenit optional.Value[int16]  `json:"durasi_menit"`
	Lokasi      optional.Value[string] `json:"lokasi"`
	Catatan     optional.Value[string] `json:"catatan"`
}

type ListPertemuanParams struct {
	TanggalDari   string
	TanggalSampai string
	Status        []string
	MapelID       string
	Honor         string
	Search        string
	Urutan        string
	Paging        pagination.Params
}

type SiswaInput struct {
	SiswaID string `json:"siswa_id"`
}

type TambahSiswaRequest struct {
	Siswa []SiswaInput `json:"siswa"`
}

type UbahSiswaRequest struct {
	BiayaTambahan optional.Value[decimal.Decimal] `json:"biaya_tambahan"`
	Catatan       optional.Value[string]          `json:"catatan"`
}

type TutorInput struct {
	TutorID string           `json:"tutor_id"`
	Honor   *decimal.Decimal `json:"honor"`
}

type TambahTutorRequest struct {
	Tutor []TutorInput `json:"tutor"`
}

type UbahTutorRequest struct {
	Honor         optional.Value[decimal.Decimal] `json:"honor"`
	HonorTambahan optional.Value[decimal.Decimal] `json:"honor_tambahan"`
}

type SimpanMateriRequest struct {
	MateriIDs  []int64          `json:"materi_ids"`
	MateriBaru *MateriBaruInput `json:"materi_baru"`
}

type MateriBaruInput struct {
	JenjangID int64   `json:"jenjang_id"`
	Topik     string  `json:"topik"`
	Deskripsi *string `json:"deskripsi"`
}

type UbahStatusRequest struct {
	Status string `json:"status"`
}

type UploadDokumentasiInput struct {
	Foto       []*multipart.FileHeader
	Keterangan []string
}
