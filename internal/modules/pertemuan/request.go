package pertemuan

import (
	"mime/multipart"

	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/optional"
	"bimbelin/internal/platform/pagination"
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

type ListPertemuanParams struct {
	TanggalDari   string
	TanggalSampai string
	Status        []string
	MapelID       string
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
	MateriIDs []int64 `json:"materi_ids"`
}

type UbahStatusRequest struct {
	Status string `json:"status"`
}

type UploadDokumentasiInput struct {
	Foto       []*multipart.FileHeader
	Keterangan []string
}
