package pertemuan

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/httpx"
)

const (
	maksSiswa   = 50
	maksTutor   = 10
	maksMateri  = 20
	menitSehari = 24 * 60
)

var (
	zonaWIB      = time.FixedZone("WIB", 7*60*60)
	batasNominal = decimal.New(1, 16)
)

type repository interface {
	CreatePertemuan(ctx context.Context, n NewPertemuan) (Pertemuan, error)
	GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]PertemuanListItem, int64, error)
	GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DetailPertemuan, error)
	SimpanMateriPertemuan(ctx context.Context, a Aktor, id uuid.UUID, materiIDs []int64) ([]DetailMateri, error)
	TambahSiswaPertemuan(ctx context.Context, id uuid.UUID, siswaIDs []uuid.UUID) (DetailPertemuan, error)
	HapusSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID) (DetailPertemuan, error)
	UbahSiswaPertemuan(ctx context.Context, u UbahSiswa) (DetailPertemuan, error)
	UbahTutorPertemuan(ctx context.Context, u UbahTutor) (DetailPertemuan, error)
	HapusTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID) (DetailPertemuan, error)
	TambahTutorPertemuan(ctx context.Context, id uuid.UUID, tutor []NewTutor) (DetailPertemuan, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreatePertemuan(ctx context.Context, createdBy uuid.UUID, body CreatePertemuanRequest) (Pertemuan, error) {
	n, err := validasiPertemuanBaru(createdBy, body)
	if err != nil {
		return Pertemuan{}, err
	}

	created, err := s.repo.CreatePertemuan(ctx, n)
	if err != nil {
		var tutorTidakValid *TutorTidakValid
		var tidakAda *SiswaTidakDitemukan
		var nonaktif *SiswaNonaktif
		var tanpaTarif *SiswaTanpaTarif
		var bentrok *JadwalBentrok
		var melebihi *HonorMelebihiTotal
		switch {
		case errors.As(err, &melebihi):
			return Pertemuan{}, httpx.BadRequest(fmt.Sprintf("Total honor tutor (%s) melebihi total tarif siswa (%s)", melebihi.TotalHonor.StringFixed(2), melebihi.TotalPertemuan.StringFixed(2)), err)
		case errors.Is(err, ErrMapelTidakDitemukan):
			return Pertemuan{}, httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrMapelNonaktif):
			return Pertemuan{}, httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.As(err, &tutorTidakValid):
			return Pertemuan{}, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s tidak terdaftar di mapel ini atau nonaktif", tutorTidakValid.ID), err)
		case errors.As(err, &tidakAda):
			return Pertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s tidak ditemukan", tidakAda.ID), err)
		case errors.As(err, &nonaktif):
			return Pertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa %s sudah nonaktif", nonaktif.Nama), err)
		case errors.As(err, &tanpaTarif):
			return Pertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa %s belum punya tarif untuk mapel ini", tanpaTarif.Nama), err)
		case errors.As(err, &bentrok):
			return Pertemuan{}, httpx.Conflict(fmt.Sprintf("Jadwal %s %s bentrok dengan pertemuan pukul %s–%s", bentrok.Jenis, bentrok.Nama, bentrok.Mulai, bentrok.Selesai), err)
		}
		return Pertemuan{}, err
	}
	return created, nil
}

func (s *Service) GetListPertemuan(ctx context.Context, p ListPertemuanParams) ([]PertemuanListItem, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListPertemuan(ctx, f)
}

func (s *Service) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DetailPertemuan, error) {
	detail, err := s.repo.GetDetailPertemuan(ctx, id)
	if errors.Is(err, ErrPertemuanTidakDitemukan) {
		return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
	}
	if err != nil {
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) GetDetailPertemuanUntukTutor(ctx context.Context, tutorID, id uuid.UUID) (DetailPertemuanUntukTutor, error) {
	detail, err := s.GetDetailPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuanUntukTutor{}, err
	}
	hasil, ok := untukTutor(detail, tutorID)
	if !ok {
		return DetailPertemuanUntukTutor{}, httpx.Forbidden("Kamu bukan tutor pertemuan ini")
	}
	return hasil, nil
}

func untukTutor(d DetailPertemuan, tutorID uuid.UUID) (DetailPertemuanUntukTutor, bool) {
	p := d.Pertemuan
	hasil := DetailPertemuanUntukTutor{
		Pertemuan: InfoPertemuanUntukTutor{
			PertemuanID:    p.PertemuanID,
			MapelID:        p.MapelID,
			NamaMapel:      p.NamaMapel,
			Tanggal:        p.Tanggal,
			JamMulai:       p.JamMulai,
			JamSelesai:     p.JamSelesai,
			DurasiMenit:    p.DurasiMenit,
			Status:         p.Status,
			Lokasi:         p.Lokasi,
			Catatan:        p.Catatan,
			DibuatOleh:     p.DibuatOleh,
			DiperbaruiPada: p.DiperbaruiPada,
		},
		Progres: d.Progres,
		Siswa:   make([]DetailSiswaUntukTutor, 0, len(d.Siswa)),
		Tutor:   make([]DetailTutorUntukTutor, 0, len(d.Tutor)),
		Materi:  d.Materi,
	}

	for _, sw := range d.Siswa {
		hasil.Siswa = append(hasil.Siswa, DetailSiswaUntukTutor{
			PertemuanSiswaID: sw.PertemuanSiswaID,
			SiswaID:          sw.SiswaID,
			NamaSiswa:        sw.NamaSiswa,
			Kehadiran:        sw.Kehadiran,
			Catatan:          sw.Catatan,
		})
	}

	terdaftar := false
	for _, t := range d.Tutor {
		baris := DetailTutorUntukTutor{
			PertemuanTutorID: t.PertemuanTutorID,
			TutorID:          t.TutorID,
			NamaTutor:        t.NamaTutor,
		}
		if t.TutorID == tutorID {
			terdaftar = true
			honor, tambahan, total := t.Honor, t.HonorTambahan, t.TotalHonor
			baris.Honor = &honor
			baris.HonorTambahan = &tambahan
			baris.TotalHonor = &total
		}
		hasil.Tutor = append(hasil.Tutor, baris)
	}

	return hasil, terdaftar
}

func (s *Service) SimpanMateriPertemuan(ctx context.Context, a Aktor, id uuid.UUID, body SimpanMateriRequest) ([]DetailMateri, error) {
	if err := validasiMateriIDs(body.MateriIDs); err != nil {
		return nil, err
	}

	materi, err := s.repo.SimpanMateriPertemuan(ctx, a, id, body.MateriIDs)
	if err != nil {
		var tidakValid *MateriTidakValid
		var nonaktif *MateriNonaktif
		var dipakai *MateriDipakaiPenilaian
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return nil, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrBukanTutorPertemuan):
			return nil, httpx.Forbidden("Kamu bukan tutor pertemuan ini")
		case errors.Is(err, ErrPertemuanBatal):
			return nil, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah materinya", err)
		case errors.As(err, &tidakValid):
			return nil, httpx.BadRequest(fmt.Sprintf("Materi dengan id %d tidak ditemukan di mapel pertemuan ini", tidakValid.ID), err)
		case errors.As(err, &nonaktif):
			return nil, httpx.BadRequest(fmt.Sprintf("Materi %s sudah nonaktif", nonaktif.Topik), err)
		case errors.As(err, &dipakai):
			return nil, httpx.Conflict(fmt.Sprintf("Materi %s sudah dipakai di penilaian pertemuan ini, hapus dulu komponen penilaiannya", dipakai.Topik), err)
		}
		return nil, err
	}
	return materi, nil
}

func (s *Service) TambahSiswaPertemuan(ctx context.Context, id uuid.UUID, body TambahSiswaRequest) (DetailPertemuan, error) {
	siswaIDs, err := validasiSiswa(body.Siswa)
	if err != nil {
		return DetailPertemuan{}, err
	}

	detail, err := s.repo.TambahSiswaPertemuan(ctx, id, siswaIDs)
	if err != nil {
		var tidakAda *SiswaTidakDitemukan
		var sudahAda *SiswaSudahAda
		var nonaktif *SiswaNonaktif
		var tanpaTarif *SiswaTanpaTarif
		var bentrok *JadwalBentrok
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa ditambah siswanya", err)
		case errors.Is(err, ErrSiswaMelebihiBatas):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Maksimal %d siswa per pertemuan", maksSiswa), err)
		case errors.As(err, &tidakAda):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s tidak ditemukan", tidakAda.ID), err)
		case errors.As(err, &sudahAda):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Siswa %s sudah ada di pertemuan ini", sudahAda.Nama), err)
		case errors.As(err, &nonaktif):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa %s sudah nonaktif", nonaktif.Nama), err)
		case errors.As(err, &tanpaTarif):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa %s belum punya tarif untuk mapel ini", tanpaTarif.Nama), err)
		case errors.As(err, &bentrok):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Jadwal %s %s bentrok dengan pertemuan pukul %s–%s", bentrok.Jenis, bentrok.Nama, bentrok.Mulai, bentrok.Selesai), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) HapusSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID) (DetailPertemuan, error) {
	detail, err := s.repo.HapusSiswaPertemuan(ctx, id, siswaID)
	if err != nil {
		var ditagih *SiswaSudahDitagih
		var dinilai *SiswaSudahDinilai
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrSiswaTidakTerdaftar):
			return DetailPertemuan{}, httpx.NotFound("Siswa tidak terdaftar di pertemuan ini", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah siswanya", err)
		case errors.Is(err, ErrSiswaTerakhir):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan minimal harus punya satu siswa", err)
		case errors.As(err, &ditagih):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, tidak bisa dihapus", ditagih.Nama), err)
		case errors.As(err, &dinilai):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Siswa %s sudah dinilai, tidak bisa dihapus", dinilai.Nama), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) UbahSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID, body UbahSiswaRequest) (DetailPertemuan, error) {
	u, err := validasiUbahSiswa(id, siswaID, body)
	if err != nil {
		return DetailPertemuan{}, err
	}

	detail, err := s.repo.UbahSiswaPertemuan(ctx, u)
	if err != nil {
		var ditagih *SiswaSudahDitagih
		var dinilai *SiswaSudahDinilai
		var melebihi *BiayaMelebihiTarif
		var tidakHadir *BiayaSaatTidakHadir
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrSiswaTidakTerdaftar):
			return DetailPertemuan{}, httpx.NotFound("Siswa tidak terdaftar di pertemuan ini", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah siswanya", err)
		case errors.As(err, &ditagih):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, datanya tidak bisa diubah", ditagih.Nama), err)
		case errors.As(err, &dinilai):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Siswa %s sudah dinilai, kehadirannya tidak bisa diubah", dinilai.Nama), err)
		case errors.As(err, &melebihi):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Potongan biaya siswa %s melebihi tarifnya (%s)", melebihi.Nama, melebihi.Tarif.StringFixed(2)), err)
		case errors.As(err, &tidakHadir):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Siswa %s tidak hadir, biaya tambahan tidak bisa diisi", tidakHadir.Nama), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) UbahTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID, body UbahTutorRequest) (DetailPertemuan, error) {
	u, err := validasiUbahTutor(id, tutorID, body)
	if err != nil {
		return DetailPertemuan{}, err
	}

	detail, err := s.repo.UbahTutorPertemuan(ctx, u)
	if err != nil {
		var diproses *HonorTutorSudahDiproses
		var minus *TotalHonorMinus
		var melebihi *HonorMelebihiTotal
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrTutorTidakTerdaftar):
			return DetailPertemuan{}, httpx.NotFound("Tutor tidak terdaftar di pertemuan ini", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah honornya", err)
		case errors.As(err, &minus):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Total honor tutor %s tidak boleh minus", minus.Nama), err)
		case errors.As(err, &melebihi):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Total honor tutor (%s) melebihi total pertemuan (%s)", melebihi.TotalHonor.StringFixed(2), melebihi.TotalPertemuan.StringFixed(2)), err)
		case errors.As(err, &diproses):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, tidak bisa diubah", diproses.Nama), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) TambahTutorPertemuan(ctx context.Context, id uuid.UUID, body TambahTutorRequest) (DetailPertemuan, error) {
	tutor, err := validasiTutor(body.Tutor)
	if err != nil {
		return DetailPertemuan{}, err
	}

	detail, err := s.repo.TambahTutorPertemuan(ctx, id, tutor)
	if err != nil {
		var tutorTidakValid *TutorTidakValid
		var sudahAda *TutorSudahAda
		var melebihi *HonorMelebihiTotal
		var bentrok *JadwalBentrok
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa ditambah tutornya", err)
		case errors.Is(err, ErrTutorMelebihiBatas):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Maksimal %d tutor per pertemuan", maksTutor), err)
		case errors.As(err, &tutorTidakValid):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s tidak terdaftar di mapel ini atau nonaktif", tutorTidakValid.ID), err)
		case errors.As(err, &melebihi):
			return DetailPertemuan{}, httpx.BadRequest(fmt.Sprintf("Total honor tutor (%s) melebihi total pertemuan (%s)", melebihi.TotalHonor.StringFixed(2), melebihi.TotalPertemuan.StringFixed(2)), err)
		case errors.As(err, &sudahAda):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Tutor %s sudah ada di pertemuan ini", sudahAda.Nama), err)
		case errors.As(err, &bentrok):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Jadwal %s %s bentrok dengan pertemuan pukul %s–%s", bentrok.Jenis, bentrok.Nama, bentrok.Mulai, bentrok.Selesai), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func (s *Service) HapusTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID) (DetailPertemuan, error) {
	detail, err := s.repo.HapusTutorPertemuan(ctx, id, tutorID)
	if err != nil {
		var diproses *HonorTutorSudahDiproses
		var menilai *TutorSudahMenilai
		switch {
		case errors.Is(err, ErrPertemuanTidakDitemukan):
			return DetailPertemuan{}, httpx.NotFound("Pertemuan tidak ditemukan", err)
		case errors.Is(err, ErrTutorTidakTerdaftar):
			return DetailPertemuan{}, httpx.NotFound("Tutor tidak terdaftar di pertemuan ini", err)
		case errors.Is(err, ErrPertemuanBatal):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah tutornya", err)
		case errors.Is(err, ErrTutorTerakhir):
			return DetailPertemuan{}, httpx.BadRequest("Pertemuan minimal harus punya satu tutor", err)
		case errors.As(err, &diproses):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, tidak bisa dihapus", diproses.Nama), err)
		case errors.As(err, &menilai):
			return DetailPertemuan{}, httpx.Conflict(fmt.Sprintf("Tutor %s sudah memberi penilaian di pertemuan ini, tidak bisa dihapus", menilai.Nama), err)
		}
		return DetailPertemuan{}, err
	}
	return detail, nil
}

func validasiUbahTutor(id, tutorID uuid.UUID, body UbahTutorRequest) (UbahTutor, error) {
	if !body.Honor.Set && !body.HonorTambahan.Set {
		return UbahTutor{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahTutor{PertemuanID: id, TutorID: tutorID}

	if body.Honor.Set {
		if body.Honor.Null {
			return UbahTutor{}, httpx.BadRequest("Honor tidak boleh kosong", nil)
		}
		honor := body.Honor.V
		if honor.IsNegative() {
			return UbahTutor{}, httpx.BadRequest("Honor tidak boleh negatif", nil)
		}
		if !honor.Equal(honor.Round(2)) {
			return UbahTutor{}, httpx.BadRequest("Honor maksimal 2 angka di belakang koma", nil)
		}
		if honor.GreaterThanOrEqual(batasNominal) {
			return UbahTutor{}, httpx.BadRequest("Honor melebihi batas maksimal", nil)
		}
		u.SetHonor = true
		u.Honor = honor
	}

	if body.HonorTambahan.Set {
		if body.HonorTambahan.Null {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan tidak boleh kosong", nil)
		}
		tambahan := body.HonorTambahan.V
		if !tambahan.Equal(tambahan.Round(2)) {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan maksimal 2 angka di belakang koma", nil)
		}
		if tambahan.Abs().GreaterThanOrEqual(batasNominal) {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan melebihi batas maksimal", nil)
		}
		u.SetHonorTambahan = true
		u.HonorTambahan = tambahan
	}

	return u, nil
}

func validasiUbahSiswa(id, siswaID uuid.UUID, body UbahSiswaRequest) (UbahSiswa, error) {
	if !body.Kehadiran.Set && !body.BiayaTambahan.Set && !body.Catatan.Set {
		return UbahSiswa{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahSiswa{PertemuanID: id, SiswaID: siswaID}

	if body.Kehadiran.Set {
		if body.Kehadiran.Null {
			return UbahSiswa{}, httpx.BadRequest("Kehadiran tidak boleh kosong", nil)
		}
		u.SetKehadiran = true
		u.Kehadiran = body.Kehadiran.V
	}

	if body.BiayaTambahan.Set {
		if body.BiayaTambahan.Null {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan tidak boleh kosong", nil)
		}
		biaya := body.BiayaTambahan.V
		if !biaya.Equal(biaya.Round(2)) {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan maksimal 2 angka di belakang koma", nil)
		}
		if biaya.Abs().GreaterThanOrEqual(batasNominal) {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan melebihi batas maksimal", nil)
		}
		u.SetBiayaTambahan = true
		u.BiayaTambahan = biaya
	}

	if body.Catatan.Set {
		u.SetCatatan = true
		if !body.Catatan.Null {
			u.Catatan = opsional(body.Catatan.V)
		}
	}

	return u, nil
}

func validasiMateriIDs(ids []int64) error {
	if ids == nil {
		return httpx.BadRequest("materi_ids wajib dikirim", nil)
	}
	if len(ids) > maksMateri {
		return httpx.BadRequest(fmt.Sprintf("Maksimal %d materi per pertemuan", maksMateri), nil)
	}

	seen := make(map[int64]struct{}, len(ids))
	for i, id := range ids {
		if id < 1 {
			return httpx.BadRequest(fmt.Sprintf("Id materi ke-%d tidak valid", i+1), nil)
		}
		if _, ok := seen[id]; ok {
			return httpx.BadRequest(fmt.Sprintf("Materi dengan id %d dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func buildFilter(p ListPertemuanParams) (PertemuanFilter, error) {
	f := PertemuanFilter{
		Search: opsional(p.Search),
		Paging: p.Paging,
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return PertemuanFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return PertemuanFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return PertemuanFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	status, err := statusQuery(p.Status)
	if err != nil {
		return PertemuanFilter{}, err
	}
	f.Status = status

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return PertemuanFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return PertemuanFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return PertemuanFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	return f, nil
}

func statusQuery(raw []string) ([]string, error) {
	var status []string
	seen := make(map[string]struct{}, 3)
	for _, r := range raw {
		for _, st := range strings.Split(r, ",") {
			st = strings.TrimSpace(st)
			if st == "" {
				continue
			}
			switch st {
			case "terjadwal", "selesai", "batal":
			default:
				return nil, httpx.BadRequest("Query status harus terjadwal, selesai, atau batal", nil)
			}
			if _, ok := seen[st]; ok {
				continue
			}
			seen[st] = struct{}{}
			status = append(status, st)
		}
	}
	return status, nil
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

func validasiPertemuanBaru(createdBy uuid.UUID, body CreatePertemuanRequest) (NewPertemuan, error) {
	if body.MapelID < 1 {
		return NewPertemuan{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}

	siswaIDs, err := validasiSiswa(body.Siswa)
	if err != nil {
		return NewPertemuan{}, err
	}

	tutor, err := validasiTutor(body.Tutor)
	if err != nil {
		return NewPertemuan{}, err
	}

	tanggalStr := strings.TrimSpace(body.Tanggal)
	if tanggalStr == "" {
		return NewPertemuan{}, httpx.BadRequest("Tanggal wajib diisi", nil)
	}
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		return NewPertemuan{}, httpx.BadRequest("Format tanggal harus YYYY-MM-DD", err)
	}
	if tanggal.Before(hariIniWIB(time.Now())) {
		return NewPertemuan{}, httpx.BadRequest("Tanggal pertemuan tidak boleh sebelum hari ini", nil)
	}

	jamStr := strings.TrimSpace(body.JamMulai)
	if jamStr == "" {
		return NewPertemuan{}, httpx.BadRequest("Jam mulai wajib diisi", nil)
	}
	jam, err := time.Parse("15:04", jamStr)
	if err != nil {
		return NewPertemuan{}, httpx.BadRequest("Format jam mulai harus HH:MM", err)
	}
	mulai := jam.Hour()*60 + jam.Minute()

	if body.DurasiMenit == 0 {
		return NewPertemuan{}, httpx.BadRequest("Durasi wajib diisi", nil)
	}
	if body.DurasiMenit < 0 {
		return NewPertemuan{}, httpx.BadRequest("Durasi minimal 1 menit", nil)
	}
	if mulai+int(body.DurasiMenit) > menitSehari {
		return NewPertemuan{}, httpx.BadRequest("Pertemuan tidak boleh melewati tengah malam", nil)
	}

	lokasi := strings.TrimSpace(body.Lokasi)
	if lokasi == "" {
		return NewPertemuan{}, httpx.BadRequest("Lokasi wajib diisi", nil)
	}
	if utf8.RuneCountInString(lokasi) > 255 {
		return NewPertemuan{}, httpx.BadRequest("Lokasi maksimal 255 karakter", nil)
	}

	return NewPertemuan{
		MapelID:     body.MapelID,
		SiswaIDs:    siswaIDs,
		Tutor:       tutor,
		Tanggal:     tanggal,
		MulaiMenit:  mulai,
		DurasiMenit: body.DurasiMenit,
		Lokasi:      lokasi,
		Catatan:     opsional(body.Catatan),
		CreatedBy:   createdBy,
	}, nil
}

func validasiSiswa(input []SiswaInput) ([]uuid.UUID, error) {
	if len(input) == 0 {
		return nil, httpx.BadRequest("Siswa wajib dipilih", nil)
	}
	if len(input) > maksSiswa {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d siswa per pertemuan", maksSiswa), nil)
	}

	ids := make([]uuid.UUID, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for i, s := range input {
		id, err := uuid.Parse(strings.TrimSpace(s.SiswaID))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id siswa ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func validasiTutor(input []TutorInput) ([]NewTutor, error) {
	if len(input) == 0 {
		return nil, httpx.BadRequest("Tutor wajib dipilih", nil)
	}
	if len(input) > maksTutor {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d tutor per pertemuan", maksTutor), nil)
	}

	tutor := make([]NewTutor, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for i, t := range input {
		id, err := uuid.Parse(strings.TrimSpace(t.TutorID))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id tutor ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}

		if t.Honor == nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d wajib diisi", i+1), nil)
		}
		honor := *t.Honor
		if honor.IsNegative() {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d tidak boleh negatif", i+1), nil)
		}
		if !honor.Equal(honor.Round(2)) {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d maksimal 2 angka di belakang koma", i+1), nil)
		}
		if honor.GreaterThanOrEqual(batasNominal) {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d melebihi batas maksimal", i+1), nil)
		}

		tutor = append(tutor, NewTutor{TutorID: id, Honor: honor})
	}
	return tutor, nil
}

func hariIniWIB(now time.Time) time.Time {
	n := now.In(zonaWIB)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func opsional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
