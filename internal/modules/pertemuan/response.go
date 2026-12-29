package pertemuan

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Pertemuan struct {
	ID             uuid.UUID        `json:"id"`
	MapelID        int64            `json:"mapel_id"`
	NamaMapel      string           `json:"nama_mapel"`
	Tanggal        string           `json:"tanggal"`
	JamMulai       string           `json:"jam_mulai"`
	JamSelesai     string           `json:"jam_selesai"`
	DurasiMenit    int16            `json:"durasi_menit"`
	Status         string           `json:"status"`
	Lokasi         string           `json:"lokasi"`
	Catatan        *string          `json:"catatan"`
	TotalPertemuan decimal.Decimal  `json:"total_pertemuan"`
	BagiHasilTutor *decimal.Decimal `json:"bagi_hasil_tutor"`
	BagiHasilOwner *decimal.Decimal `json:"bagi_hasil_owner"`
	Siswa          []PertemuanSiswa `json:"siswa"`
	Tutor          []PertemuanTutor `json:"tutor"`
	CreatedAt      time.Time        `json:"created_at"`
}

type PertemuanSiswa struct {
	ID        uuid.UUID       `json:"id"`
	SiswaID   uuid.UUID       `json:"siswa_id"`
	NamaSiswa string          `json:"nama_siswa"`
	Tarif     decimal.Decimal `json:"tarif"`
}

type PertemuanTutor struct {
	ID        uuid.UUID        `json:"id"`
	TutorID   uuid.UUID        `json:"tutor_id"`
	NamaTutor string           `json:"nama_tutor"`
	Honor     *decimal.Decimal `json:"honor"`
}

type PertemuanUntukTutor struct {
	ID          uuid.UUID                  `json:"id"`
	MapelID     int64                      `json:"mapel_id"`
	NamaMapel   string                     `json:"nama_mapel"`
	Tanggal     string                     `json:"tanggal"`
	JamMulai    string                     `json:"jam_mulai"`
	JamSelesai  string                     `json:"jam_selesai"`
	DurasiMenit int16                      `json:"durasi_menit"`
	Status      string                     `json:"status"`
	Lokasi      string                     `json:"lokasi"`
	Catatan     *string                    `json:"catatan"`
	Siswa       []PertemuanSiswaUntukTutor `json:"siswa"`
	CreatedAt   time.Time                  `json:"created_at"`
}

type PertemuanSiswaUntukTutor struct {
	ID        uuid.UUID `json:"id"`
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type PertemuanListItem struct {
	PertemuanID uuid.UUID      `json:"pertemuan_id"`
	Status      string         `json:"status"`
	Catatan     *string        `json:"catatan"`
	MapelID     int64          `json:"mapel_id"`
	NamaMapel   string         `json:"nama_mapel"`
	Lokasi      string         `json:"lokasi"`
	Tanggal     string         `json:"tanggal"`
	JamMulai    string         `json:"jam_mulai"`
	JamSelesai  string         `json:"jam_selesai"`
	DurasiMenit int16          `json:"durasi_menit"`
	Tutor       []TutorRingkas `json:"tutor"`
	Siswa       []SiswaRingkas `json:"siswa"`
}

type SiswaRingkas struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type TutorRingkas struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}

type DetailPertemuan struct {
	Pertemuan   InfoPertemuan       `json:"pertemuan"`
	Progres     Progres             `json:"progres"`
	Siswa       []DetailSiswa       `json:"siswa"`
	Tutor       []DetailTutor       `json:"tutor"`
	Materi      []DetailMateri      `json:"materi"`
	Dokumentasi []DetailDokumentasi `json:"dokumentasi"`
}

type InfoPertemuan struct {
	PertemuanID    uuid.UUID        `json:"pertemuan_id"`
	MapelID        int64            `json:"mapel_id"`
	NamaMapel      string           `json:"nama_mapel"`
	Tanggal        string           `json:"tanggal"`
	JamMulai       string           `json:"jam_mulai"`
	JamSelesai     string           `json:"jam_selesai"`
	DurasiMenit    int16            `json:"durasi_menit"`
	Status         string           `json:"status"`
	Lokasi         string           `json:"lokasi"`
	Catatan        *string          `json:"catatan"`
	TotalPertemuan decimal.Decimal  `json:"total_pertemuan"`
	BagiHasilTutor *decimal.Decimal `json:"bagi_hasil_tutor"`
	BagiHasilOwner *decimal.Decimal `json:"bagi_hasil_owner"`
	DibuatOleh     *Pembuat         `json:"dibuat_oleh"`
	DiperbaruiPada time.Time        `json:"diperbarui_pada"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type DetailSiswa struct {
	PertemuanSiswaID uuid.UUID       `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID       `json:"siswa_id"`
	NamaSiswa        string          `json:"nama_siswa"`
	JenjangID        int64           `json:"jenjang_id"`
	Kehadiran        bool            `json:"kehadiran"`
	DurasiTambahan   int16           `json:"durasi_tambahan"`
	Tarif            decimal.Decimal `json:"tarif"`
	BiayaTambahan    decimal.Decimal `json:"biaya_tambahan"`
	Catatan          *string         `json:"catatan"`
}

type DetailTutor struct {
	PertemuanTutorID uuid.UUID        `json:"pertemuan_tutor_id"`
	TutorID          uuid.UUID        `json:"tutor_id"`
	NamaTutor        string           `json:"nama_tutor"`
	Honor            *decimal.Decimal `json:"honor"`
	HonorTambahan    decimal.Decimal  `json:"honor_tambahan"`
	TotalHonor       *decimal.Decimal `json:"total_honor"`
}

type DetailPertemuanUntukTutor struct {
	Pertemuan   InfoPertemuanUntukTutor `json:"pertemuan"`
	Progres     Progres                 `json:"progres"`
	Siswa       []DetailSiswaUntukTutor `json:"siswa"`
	Tutor       []DetailTutorUntukTutor `json:"tutor"`
	Materi      []DetailMateri          `json:"materi"`
	Dokumentasi []DetailDokumentasi     `json:"dokumentasi"`
}

type InfoPertemuanUntukTutor struct {
	PertemuanID    uuid.UUID `json:"pertemuan_id"`
	MapelID        int64     `json:"mapel_id"`
	NamaMapel      string    `json:"nama_mapel"`
	Tanggal        string    `json:"tanggal"`
	JamMulai       string    `json:"jam_mulai"`
	JamSelesai     string    `json:"jam_selesai"`
	DurasiMenit    int16     `json:"durasi_menit"`
	Status         string    `json:"status"`
	Lokasi         string    `json:"lokasi"`
	Catatan        *string   `json:"catatan"`
	DibuatOleh     *Pembuat  `json:"dibuat_oleh"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
}

type DetailSiswaUntukTutor struct {
	PertemuanSiswaID uuid.UUID `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID `json:"siswa_id"`
	NamaSiswa        string    `json:"nama_siswa"`
	JenjangID        int64     `json:"jenjang_id"`
	Kehadiran        bool      `json:"kehadiran"`
	DurasiTambahan   int16     `json:"durasi_tambahan"`
	Catatan          *string   `json:"catatan"`
}

type DetailTutorUntukTutor struct {
	PertemuanTutorID uuid.UUID        `json:"pertemuan_tutor_id"`
	TutorID          uuid.UUID        `json:"tutor_id"`
	NamaTutor        string           `json:"nama_tutor"`
	Honor            *decimal.Decimal `json:"honor,omitempty"`
	HonorTambahan    *decimal.Decimal `json:"honor_tambahan,omitempty"`
	TotalHonor       *decimal.Decimal `json:"total_honor,omitempty"`
}

type DetailMateri struct {
	MateriID  int64   `json:"materi_id"`
	Topik     string  `json:"topik"`
	Deskripsi *string `json:"deskripsi"`
	Urutan    int16   `json:"urutan"`
}

type Progres struct {
	Materi            bool          `json:"materi"`
	KomponenPenilaian JumlahProgres `json:"komponen_penilaian"`
	Absensi           bool          `json:"absensi"`
	AbsensiAt         *time.Time    `json:"absensi_at"`
	PenilaianSiswa    JumlahProgres `json:"penilaian_siswa"`
	Dokumentasi       int64         `json:"dokumentasi"`
}

type JumlahProgres struct {
	Sudah int64 `json:"sudah"`
	Total int64 `json:"total"`
}

type DetailDokumentasi struct {
	DokumentasiID uuid.UUID        `json:"dokumentasi_id"`
	URL           string           `json:"url"`
	Keterangan    *string          `json:"keterangan"`
	Pengunggah    DetailPengunggah `json:"pengunggah"`
	CreatedAt     time.Time        `json:"created_at"`
}

type DetailPengunggah struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}
