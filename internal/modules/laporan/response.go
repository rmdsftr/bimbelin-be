package laporan

import (
	"time"

	"github.com/google/uuid"
)

type DetailLaporan struct {
	LaporanID      uuid.UUID          `json:"laporan_id"`
	Siswa          SiswaLaporan       `json:"siswa"`
	MapelID        int64              `json:"mapel_id"`
	NamaMapel      string             `json:"nama_mapel"`
	PeriodeMulai   string             `json:"periode_mulai"`
	PeriodeSelesai string             `json:"periode_selesai"`
	Status         string             `json:"status"`
	Narasi         string             `json:"narasi"`
	DibuatOleh     *Pembuat           `json:"dibuat_oleh"`
	CreatedAt      time.Time          `json:"created_at"`
	Pertemuan      []PertemuanLaporan `json:"pertemuan"`
}

type SiswaLaporan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type PertemuanLaporan struct {
	PertemuanSiswaID uuid.UUID `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID `json:"pertemuan_id"`
	Tanggal          string    `json:"tanggal"`
	JamMulai         string    `json:"jam_mulai"`
	JamSelesai       string    `json:"jam_selesai"`
	RataNilai        *int32    `json:"rata_nilai"`
}

type NilaiPertemuan struct {
	PertemuanSiswaID uuid.UUID `json:"pertemuan_siswa_id"`
	Tanggal          string    `json:"tanggal"`
	RataNilai        *int32    `json:"rata_nilai"`
}

type NilaiLaporan struct {
	Pertemuan []NilaiPertemuan `json:"pertemuan"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type PotonganNarasi struct {
	Teks string `json:"teks"`
}

type NarasiAI struct {
	Narasi string `json:"narasi"`
}
