package pertemuan

import (
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/pagination"
)

type NewPertemuan struct {
	MapelID     int64
	SiswaIDs    []uuid.UUID
	Tutor       []NewTutor
	Tanggal     time.Time
	MulaiMenit  int
	DurasiMenit int16
	Lokasi      string
	Catatan     *string
	CreatedBy   uuid.UUID
}

type PertemuanFilter struct {
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	Status        []string
	MapelID       *int64
	HonorKosong   bool
	Search        *string
	UrutanAsc     bool
	Paging        pagination.Params
}

type UbahPertemuan struct {
	PertemuanID uuid.UUID
	Tanggal     *time.Time
	MulaiMenit  *int
	DurasiMenit *int16
	Lokasi      *string
	SetCatatan  bool
	Catatan     *string
}

type UbahSiswa struct {
	PertemuanID      uuid.UUID
	SiswaID          uuid.UUID
	SetBiayaTambahan bool
	BiayaTambahan    decimal.Decimal
	SetCatatan       bool
	Catatan          *string
}

type NewTutor struct {
	TutorID uuid.UUID
	Honor   *decimal.Decimal
}

type UbahTutor struct {
	PertemuanID      uuid.UUID
	TutorID          uuid.UUID
	SetHonor         bool
	Honor            *decimal.Decimal
	SetHonorTambahan bool
	HonorTambahan    decimal.Decimal
}

type NewFoto struct {
	Isi         io.Reader
	Ukuran      int64
	ContentType string
	Ekstensi    string
	Keterangan  string
}

type FotoBaru struct {
	NewFoto
	ID  uuid.UUID
	Key string
}

type JadwalPertemuan struct {
	Tanggal     time.Time
	MulaiMenit  int
	DurasiMenit int16
}

type BentrokJadwal struct {
	Nama        string
	MulaiMenit  int
	DurasiMenit int16
}

type MapelPertemuan struct {
	Nama  string
	Aktif bool
}

type PertemuanTerkunci struct {
	JadwalPertemuan
	MapelID        int64
	Status         string
	TotalPertemuan decimal.Decimal
	Catatan        *string
}

type PertemuanEmail struct {
	JadwalPertemuan
	ID        uuid.UUID
	NamaMapel string
	Lokasi    string
	Siswa     []string
	Tutor     []PenerimaEmail
}

type PenerimaEmail struct {
	ID       uuid.UUID
	Nickname string
	Email    string
	Role     string
}

type PertemuanBaru struct {
	JadwalPertemuan
	ID             uuid.UUID
	MapelID        int64
	NamaMapel      string
	Lokasi         string
	Catatan        *string
	CreatedBy      uuid.UUID
	Siswa          []SiswaBaru
	Tutor          []TutorBaru
	TotalPertemuan decimal.Decimal
	BagiHasilTutor *decimal.Decimal
}

type PertemuanTersimpan struct {
	Status         string
	BagiHasilOwner *decimal.Decimal
	CreatedAt      time.Time
}

type PertemuanDibuat struct {
	PertemuanBaru
	PertemuanTersimpan
}

type Peserta struct {
	ID   uuid.UUID
	Nama string
}

type RingkasanPertemuan struct {
	JadwalPertemuan
	ID        uuid.UUID
	MapelID   int64
	NamaMapel string
	Status    string
	Lokasi    string
	Catatan   *string
	Tutor     []Peserta
	Siswa     []Peserta
}

type DataPertemuan struct {
	JadwalPertemuan
	ID             uuid.UUID
	MapelID        int64
	NamaMapel      string
	Status         string
	Lokasi         string
	Catatan        *string
	TotalPertemuan decimal.Decimal
	BagiHasilTutor *decimal.Decimal
	BagiHasilOwner *decimal.Decimal
	CreatedBy      *uuid.UUID
	NamaPembuat    string
	UpdatedAt      time.Time
}

type DataDetail struct {
	Pertemuan   DataPertemuan
	Progres     DataProgres
	Siswa       []DataSiswa
	Tutor       []DataTutor
	Materi      []DataMateri
	Dokumentasi []DataDokumentasi
}

type DataProgres struct {
	AbsensiAt         *time.Time
	AdaMateri         bool
	TotalPenilaian    int64
	SudahKomponen     int64
	SudahDinilai      int64
	JumlahDokumentasi int64
}

type KeuanganPertemuan struct {
	SiswaDitagih       string
	TutorHonorDiproses string
}

type CalonSiswa struct {
	ID    uuid.UUID
	Nama  string
	Aktif bool
	Tarif *decimal.Decimal
}

type SiswaBaru struct {
	ID      uuid.UUID
	SiswaID uuid.UUID
	Nama    string
	Tarif   decimal.Decimal
}

type DataSiswa struct {
	ID             uuid.UUID
	SiswaID        uuid.UUID
	Nama           string
	JenjangID      int64
	Hadir          bool
	DurasiTambahan int16
	Tarif          decimal.Decimal
	BiayaTambahan  decimal.Decimal
	Catatan        *string
}

type SiswaUntukUbah struct {
	ID            uuid.UUID
	Nama          string
	Tarif         decimal.Decimal
	Hadir         bool
	BiayaTambahan decimal.Decimal
	Catatan       *string
	SudahDitagih  bool
}

type SiswaUntukHapus struct {
	ID           uuid.UUID
	Nama         string
	SudahDitagih bool
	SudahDinilai bool
	JumlahSiswa  int64
}

type CalonTutor struct {
	ID   uuid.UUID
	Nama string
}

type TutorBaru struct {
	ID      uuid.UUID
	TutorID uuid.UUID
	Nama    string
	Honor   *decimal.Decimal
}

type DataTutor struct {
	ID            uuid.UUID
	TutorID       uuid.UUID
	Nama          string
	Honor         *decimal.Decimal
	HonorTambahan decimal.Decimal
	TotalHonor    *decimal.Decimal
}

type TutorUntukUbah struct {
	ID             uuid.UUID
	Nama           string
	Honor          *decimal.Decimal
	HonorTambahan  decimal.Decimal
	TotalHonorLain decimal.Decimal
	TotalPertemuan decimal.Decimal
	SudahDiproses  bool
}

type TutorUntukHapus struct {
	ID            uuid.UUID
	Nama          string
	SudahDiproses bool
	SudahMenilai  bool
	JumlahTutor   int64
}

type CalonMateri struct {
	ID             int64
	Topik          string
	Aktif          bool
	SudahTerpasang bool
}

type MateriBaru struct {
	JenjangID int64
	Topik     string
	Deskripsi *string
}

type MateriDibuat struct {
	ID          int64
	Topik       string
	NamaMapel   string
	NamaJenjang string
}

type DataMateri struct {
	MateriID  int64
	Topik     string
	Deskripsi *string
	Urutan    int16
}

type DataDokumentasi struct {
	ID             uuid.UUID
	Key            string
	URL            string
	Keterangan     *string
	PengunggahID   uuid.UUID
	NamaPengunggah string
	CreatedAt      time.Time
}

type DokumentasiUntukHapus struct {
	ID           uuid.UUID
	Key          string
	PengunggahID uuid.UUID
}
