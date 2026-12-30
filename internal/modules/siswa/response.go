package siswa

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Siswa struct {
	ID          uuid.UUID `json:"id"`
	NISN        *string   `json:"nisn"`
	NamaSiswa   string    `json:"nama_siswa"`
	Nickname    string    `json:"nickname"`
	JenjangID   int64     `json:"jenjang_id"`
	NamaJenjang string    `json:"nama_jenjang"`
	Kelas       int16     `json:"kelas"`
	Sekolah     string    `json:"sekolah"`
	NamaWali    *string   `json:"nama_wali"`
	NoHpWali    *string   `json:"no_hp_wali"`
	EmailWali   *string   `json:"email_wali"`
	Alamat      *string   `json:"alamat"`
	Catatan     *string   `json:"catatan"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SiswaListItem struct {
	ID          uuid.UUID `json:"id"`
	NamaSiswa   string    `json:"nama_siswa"`
	NamaJenjang string    `json:"nama_jenjang"`
	Kelas       int16     `json:"kelas"`
	Sekolah     string    `json:"sekolah"`
	Status      string    `json:"status"`
}

type RingkasanSiswa struct {
	TotalSiswa      int64 `json:"total_siswa"`
	TotalSiswaAktif int64 `json:"total_siswa_aktif"`
	TotalSekolah    int64 `json:"total_sekolah"`
}

type TarifSiswa struct {
	ID          uuid.UUID       `json:"id"`
	SiswaID     uuid.UUID       `json:"siswa_id"`
	JenjangID   int64           `json:"jenjang_id"`
	NamaJenjang string          `json:"nama_jenjang"`
	MapelID     int64           `json:"mapel_id"`
	NamaMapel   string          `json:"nama_mapel"`
	Tarif       decimal.Decimal `json:"tarif"`
	Catatan     *string         `json:"catatan"`
}

type TarifSiswaItem struct {
	ID          uuid.UUID       `json:"id"`
	JenjangID   int64           `json:"jenjang_id"`
	NamaJenjang string          `json:"nama_jenjang"`
	MapelID     int64           `json:"mapel_id"`
	NamaMapel   string          `json:"nama_mapel"`
	Tarif       decimal.Decimal `json:"tarif"`
	Catatan     *string         `json:"catatan"`
	Tutor       []TutorSiswa    `json:"tutor"`
}

type TutorSiswa struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}
