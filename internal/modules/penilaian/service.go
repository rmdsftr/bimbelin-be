package penilaian

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

const (
	maksKomponen       = 50
	maksDurasiTambahan = 24 * 60
)

type repository interface {
	CreatePenilaian(ctx context.Context, n NewPenilaian) (Penilaian, error)
	GetPenilaianPertemuan(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID) ([]SiswaPenilaian, error)
	UbahKomponenPenilaian(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, ids []uuid.UUID) (PenilaianSiswa, error)
	SimpanPenilaianSiswa(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, isi IsiPenilaian) (SiswaPenilaian, error)
	SimpanKehadiran(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID, list []KehadiranSiswa) (KehadiranTersimpan, error)
	GetPenilaianSiswa(ctx context.Context, siswaID uuid.UUID, f PenilaianSiswaFilter) ([]PertemuanPenilaianSiswa, int64, error)
}

type Service struct {
	repo      repository
	aktivitas pencatatAktivitas
}

func NewService(repo repository, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      repo,
		aktivitas: aktivitas,
	}
}

func (s *Service) CreatePenilaian(ctx context.Context, a auth.Actor, body CreatePenilaianRequest) (Penilaian, error) {
	n, err := validasiPenilaianBaru(a, body)
	if err != nil {
		return Penilaian{}, err
	}

	created, err := s.repo.CreatePenilaian(ctx, n)
	if err != nil {
		var materi *MateriTidakValid
		var lebih *KomponenMelebihiBatas
		switch {
		case errors.Is(err, ErrPertemuanSiswaTidakDitemukan):
			return Penilaian{}, httpx.NotFound("Siswa pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrPertemuanBatal):
			return Penilaian{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa dinilai", err)
		case errors.Is(err, ErrPertemuanSelesai):
			return Penilaian{}, httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa dinilai lagi", err)
		case errors.Is(err, ErrTutorTidakTerdaftar):
			if a.IsOwner {
				return Penilaian{}, httpx.BadRequest("Tutor tidak terdaftar di pertemuan ini", err)
			}
			return Penilaian{}, httpx.Forbidden("Kamu bukan tutor pertemuan ini")
		case errors.As(err, &materi):
			return Penilaian{}, httpx.BadRequest(fmt.Sprintf("Materi dengan id %d tidak ada di materi pertemuan ini", materi.ID), err)
		case errors.Is(err, ErrPenilaianFinal):
			return Penilaian{}, httpx.Conflict("Penilaian yang sudah final tidak bisa diubah", err)
		case errors.As(err, &lebih):
			return Penilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen penilaian maksimal %d, sudah ada %d", maksKomponen, lebih.Sudah), err)
		}
		return Penilaian{}, err
	}
	return created, nil
}

func (s *Service) GetPenilaianPertemuan(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID) ([]SiswaPenilaian, error) {
	list, err := s.repo.GetPenilaianPertemuan(ctx, a, pertemuanID)
	switch {
	case errors.Is(err, ErrPertemuanTidakDitemukan):
		return nil, httpx.NotFound("Pertemuan tidak ditemukan", err)
	case errors.Is(err, ErrBukanTutorPertemuan):
		return nil, httpx.Forbidden("Kamu bukan tutor pertemuan ini")
	case err != nil:
		return nil, err
	}
	return list, nil
}

func (s *Service) UbahKomponenPenilaian(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, body UbahKomponenRequest) (PenilaianSiswa, error) {
	if len(body.KomponenIDs) < 1 {
		return PenilaianSiswa{}, httpx.BadRequest("Komponen penilaian tidak boleh kosong", nil)
	}
	if len(body.KomponenIDs) > maksKomponen {
		return PenilaianSiswa{}, httpx.BadRequest(fmt.Sprintf("Komponen penilaian maksimal %d", maksKomponen), nil)
	}

	ids := make([]uuid.UUID, 0, len(body.KomponenIDs))
	seen := make(map[uuid.UUID]struct{}, len(body.KomponenIDs))
	for i, raw := range body.KomponenIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return PenilaianSiswa{}, httpx.BadRequest(fmt.Sprintf("Id komponen ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return PenilaianSiswa{}, httpx.BadRequest(fmt.Sprintf("Komponen dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	hasil, err := s.repo.UbahKomponenPenilaian(ctx, a, penilaianID, ids)
	if err != nil {
		var tidakValid *KomponenTidakValid
		if errors.As(err, &tidakValid) {
			return PenilaianSiswa{}, httpx.BadRequest(fmt.Sprintf("Komponen dengan id %s tidak ada di penilaian ini", tidakValid.ID), err)
		}
		return PenilaianSiswa{}, errorUbahPenilaian(err)
	}
	return hasil, nil
}

func (s *Service) SimpanPenilaianSiswa(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, body SimpanPenilaianRequest) (SiswaPenilaian, error) {
	isi, err := validasiIsiPenilaian(body)
	if err != nil {
		return SiswaPenilaian{}, err
	}

	hasil, err := s.repo.SimpanPenilaianSiswa(ctx, a, penilaianID, isi)
	if err != nil {
		var tidakValid *KomponenTidakValid
		var kurang *KomponenTidakLengkap
		switch {
		case errors.Is(err, ErrBelumAbsensi):
			return SiswaPenilaian{}, httpx.BadRequest("Isi absensi pertemuan dulu sebelum mengisi penilaian", err)
		case errors.Is(err, ErrSiswaTidakHadir):
			return SiswaPenilaian{}, httpx.BadRequest("Siswa tidak hadir tidak bisa dinilai", err)
		case errors.As(err, &tidakValid):
			return SiswaPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen dengan id %s tidak ada di penilaian ini", tidakValid.ID), err)
		case errors.As(err, &kurang):
			return SiswaPenilaian{}, httpx.BadRequest(fmt.Sprintf("Semua komponen penilaian wajib dikirim, masih kurang %d komponen", kurang.Kurang), err)
		}
		return SiswaPenilaian{}, errorUbahPenilaian(err)
	}
	return hasil, nil
}

func validasiIsiPenilaian(body SimpanPenilaianRequest) (IsiPenilaian, error) {
	if len(body.Komponen) < 1 {
		return IsiPenilaian{}, httpx.BadRequest("Komponen penilaian tidak boleh kosong", nil)
	}
	if len(body.Komponen) > maksKomponen {
		return IsiPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen penilaian maksimal %d", maksKomponen), nil)
	}

	komponen := make([]IsiKomponen, 0, len(body.Komponen))
	seen := make(map[uuid.UUID]struct{}, len(body.Komponen))
	for i, k := range body.Komponen {
		id, err := uuid.Parse(strings.TrimSpace(k.KomponenID))
		if err != nil {
			return IsiPenilaian{}, httpx.BadRequest(fmt.Sprintf("Id komponen ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return IsiPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}

		capaian := opsional(k.CapaianSiswa)
		if capaian != nil && utf8.RuneCountInString(*capaian) > 255 {
			return IsiPenilaian{}, httpx.BadRequest(fmt.Sprintf("Capaian komponen ke-%d maksimal 255 karakter", i+1), nil)
		}

		var nilai *int16
		if k.Nilai != nil {
			if *k.Nilai < 0 || *k.Nilai > 100 {
				return IsiPenilaian{}, httpx.BadRequest(fmt.Sprintf("Nilai komponen ke-%d harus antara 0 sampai 100", i+1), nil)
			}
			v := int16(*k.Nilai)
			nilai = &v
		}

		komponen = append(komponen, IsiKomponen{ID: id, CapaianSiswa: capaian, Nilai: nilai})
	}

	return IsiPenilaian{
		CatatanTutor: opsional(body.CatatanTutor),
		Komponen:     komponen,
	}, nil
}

func opsional(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func (s *Service) SimpanKehadiran(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID, body SimpanKehadiranRequest) ([]SiswaPenilaian, error) {
	list, err := validasiKehadiran(body)
	if err != nil {
		return nil, err
	}

	hasil, err := s.repo.SimpanKehadiran(ctx, a, pertemuanID, list)
	if err != nil {
		var tidakTerdaftar *SiswaTidakTerdaftar
		var kurang *SiswaKurang
		var ditagih *SiswaSudahDitagih
		var dinilai *SiswaSudahDinilai
		var belumMulai *SesiBelumMulai
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return nil, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrBukanTutorPertemuan):
			return nil, httpx.Forbidden("Kamu bukan tutor pertemuan ini")
		case errors.Is(err, ErrPertemuanBatal):
			return nil, httpx.BadRequest("Kehadiran di pertemuan yang sudah batal tidak bisa diubah", err)
		case errors.Is(err, ErrPertemuanSelesai):
			return nil, httpx.BadRequest("Kehadiran di pertemuan yang sudah selesai tidak bisa diubah", err)
		case errors.As(err, &belumMulai):
			return nil, httpx.BadRequest(fmt.Sprintf("Absensi baru bisa diisi mulai jam %s tanggal %s", belumMulai.JamMulai, belumMulai.Tanggal), err)
		case errors.As(err, &tidakTerdaftar):
			return nil, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s tidak terdaftar di pertemuan ini", tidakTerdaftar.ID), err)
		case errors.As(err, &kurang):
			return nil, httpx.BadRequest(fmt.Sprintf("Semua siswa pertemuan wajib dikirim, masih kurang %d siswa", kurang.Kurang), err)
		case errors.As(err, &ditagih):
			return nil, httpx.Conflict(fmt.Sprintf("Kehadiran %s tidak bisa diubah karena sudah ditagih", ditagih.Nama), err)
		case errors.As(err, &dinilai):
			return nil, httpx.Conflict(fmt.Sprintf("Kehadiran %s tidak bisa diubah karena sudah dinilai", dinilai.Nama), err)
		}
		return nil, err
	}

	if aktivitas := aktivitasKehadiran(hasil); aktivitas != "" {
		s.aktivitas.Catat(ctx, a.UserID, aktivitas)
	}
	return hasil.Siswa, nil
}

func validasiKehadiran(body SimpanKehadiranRequest) ([]KehadiranSiswa, error) {
	if len(body.Kehadiran) < 1 {
		return nil, httpx.BadRequest("Kehadiran siswa tidak boleh kosong", nil)
	}

	list := make([]KehadiranSiswa, 0, len(body.Kehadiran))
	seen := make(map[uuid.UUID]struct{}, len(body.Kehadiran))
	adaHadir := false
	for i, k := range body.Kehadiran {
		id, err := uuid.Parse(strings.TrimSpace(k.SiswaID))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id siswa ke-%d tidak valid", i+1), err)
		}
		if k.StatusHadir == nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Status hadir siswa ke-%d wajib diisi", i+1), nil)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		if k.DurasiTambahan < 0 {
			return nil, httpx.BadRequest(fmt.Sprintf("Durasi tambahan siswa ke-%d tidak boleh minus", i+1), nil)
		}
		if k.DurasiTambahan > maksDurasiTambahan {
			return nil, httpx.BadRequest(fmt.Sprintf("Durasi tambahan siswa ke-%d maksimal %d menit", i+1, maksDurasiTambahan), nil)
		}

		siswa := KehadiranSiswa{SiswaID: id, Hadir: *k.StatusHadir}
		if siswa.Hadir {
			siswa.DurasiTambahan = int16(k.DurasiTambahan)
			adaHadir = true
		}
		list = append(list, siswa)
	}
	if !adaHadir {
		return nil, httpx.BadRequest("Tidak ada siswa yang hadir. Batalkan pertemuannya kalau memang tidak ada yang datang", nil)
	}
	return list, nil
}

func errorUbahPenilaian(err error) error {
	switch {
	case errors.Is(err, ErrPenilaianTidakDitemukan):
		return httpx.NotFound("Penilaian tidak ditemukan", err)
	case errors.Is(err, ErrBukanPemilikPenilaian):
		return httpx.Forbidden("Kamu bukan pemilik penilaian ini")
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Penilaian di pertemuan yang sudah batal tidak bisa diubah", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Penilaian di pertemuan yang sudah selesai tidak bisa diubah", err)
	case errors.Is(err, ErrPenilaianFinal):
		return httpx.Conflict("Penilaian yang sudah final tidak bisa diubah", err)
	}
	return err
}

func validasiPenilaianBaru(a auth.Actor, body CreatePenilaianRequest) (NewPenilaian, error) {
	rawSiswa := strings.TrimSpace(body.PertemuanSiswaID)
	if rawSiswa == "" {
		return NewPenilaian{}, httpx.BadRequest("Siswa pertemuan wajib dipilih", nil)
	}
	pertemuanSiswaID, err := uuid.Parse(rawSiswa)
	if err != nil {
		return NewPenilaian{}, httpx.BadRequest("Id siswa pertemuan tidak valid", err)
	}

	rawTutor := strings.TrimSpace(body.TutorID)
	if rawTutor == "" {
		return NewPenilaian{}, httpx.BadRequest("Tutor wajib dipilih", nil)
	}
	tutorID, err := uuid.Parse(rawTutor)
	if err != nil {
		return NewPenilaian{}, httpx.BadRequest("Id tutor tidak valid", err)
	}

	if !a.BolehAkses(tutorID) {
		return NewPenilaian{}, httpx.Forbidden("Kamu hanya bisa membuat penilaian atas namamu sendiri")
	}

	if len(body.Komponen) < 1 {
		return NewPenilaian{}, httpx.BadRequest("Komponen penilaian tidak boleh kosong", nil)
	}
	if len(body.Komponen) > maksKomponen {
		return NewPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen penilaian maksimal %d", maksKomponen), nil)
	}

	komponen := make([]NewKomponen, 0, len(body.Komponen))
	for i, k := range body.Komponen {
		teks := strings.TrimSpace(k.Komponen)
		if teks == "" {
			return NewPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen ke-%d tidak boleh kosong", i+1), nil)
		}
		if utf8.RuneCountInString(teks) > 255 {
			return NewPenilaian{}, httpx.BadRequest(fmt.Sprintf("Komponen ke-%d maksimal 255 karakter", i+1), nil)
		}
		if k.MateriID == nil {
			return NewPenilaian{}, httpx.BadRequest(fmt.Sprintf("Materi komponen ke-%d wajib dipilih", i+1), nil)
		}
		if *k.MateriID < 1 {
			return NewPenilaian{}, httpx.BadRequest(fmt.Sprintf("Materi komponen ke-%d tidak valid", i+1), nil)
		}
		komponen = append(komponen, NewKomponen{MateriID: *k.MateriID, Komponen: teks})
	}

	return NewPenilaian{
		PertemuanSiswaID: pertemuanSiswaID,
		TutorID:          tutorID,
		Komponen:         komponen,
	}, nil
}

func (s *Service) GetPenilaianSiswa(ctx context.Context, siswaID uuid.UUID, p ListPenilaianSiswaParams) ([]PertemuanPenilaianSiswa, int64, error) {
	f, err := buildPenilaianSiswaFilter(p)
	if err != nil {
		return nil, 0, err
	}

	list, total, err := s.repo.GetPenilaianSiswa(ctx, siswaID, f)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return nil, 0, httpx.NotFound("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func buildPenilaianSiswaFilter(p ListPenilaianSiswaParams) (PenilaianSiswaFilter, error) {
	f := PenilaianSiswaFilter{Paging: p.Paging}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return PenilaianSiswaFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return PenilaianSiswaFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return PenilaianSiswaFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return PenilaianSiswaFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return PenilaianSiswaFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return PenilaianSiswaFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	return f, nil
}

func tanggalQuery(nama, raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, httpx.BadRequest(fmt.Sprintf("Query %s harus berformat YYYY-MM-DD", nama), err)
	}
	return &t, nil
}
