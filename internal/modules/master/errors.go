package master

import "errors"

var (
	ErrDuplicateJenjang       = errors.New("nama jenjang sudah ada")
	ErrUrutanTidakValid       = errors.New("daftar urutan tidak berisi semua jenjang")
	ErrJenjangTidakDitemukan  = errors.New("jenjang tidak ditemukan")
	ErrJenjangDipakai         = errors.New("jenjang masih digunakan")
	ErrDuplicateMapel         = errors.New("nama mapel sudah ada")
	ErrMapelTidakDitemukan    = errors.New("mapel tidak ditemukan")
	ErrMapelNonaktif          = errors.New("mapel sudah nonaktif")
	ErrDuplicateMateri        = errors.New("topik materi sudah ada")
	ErrMateriTidakDitemukan   = errors.New("materi tidak ditemukan")
	ErrMateriDipakai          = errors.New("materi masih digunakan")
	ErrUrutanMateriTidakValid = errors.New("daftar urutan tidak berisi semua materi")
	ErrRentangKelasBentrok    = errors.New("ada siswa di luar rentang kelas baru")
	ErrBukanTutorMapel        = errors.New("bukan tutor mapel")
	ErrMateriDipakaiPenilaian = errors.New("materi dipakai penilaian")
)

type MapelDuplikat struct {
	ID        int64  `json:"id"`
	NamaMapel string `json:"nama_mapel"`
	IsActive  bool   `json:"is_active"`
}

func (e *MapelDuplikat) Error() string {
	return "nama mapel sudah ada"
}
