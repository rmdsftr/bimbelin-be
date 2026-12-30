package tutoring

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

type repository interface {
	TambahTutorMapel(ctx context.Context, mapelID int64, ids []uuid.UUID) (PerubahanTutor, error)
	GetListTutorMapel(ctx context.Context, f TutorMapelFilter) ([]MapelTutor, int64, error)
	HapusTutorMapel(ctx context.Context, mapelID int64, userID uuid.UUID) (PerubahanTutor, error)
	TambahSiswaTutor(ctx context.Context, b SiswaTutorBaru) (PerubahanSiswaTutor, error)
	HapusSiswaTutor(ctx context.Context, siswaID uuid.UUID, mapelID int64, tutorID uuid.UUID) (PerubahanSiswaTutor, error)
	GetListPertemuanTutor(ctx context.Context, f PertemuanTutorFilter) ([]PertemuanTutor, int64, error)
	TutorAda(ctx context.Context, id uuid.UUID) (bool, error)
	GetListMapelTutor(ctx context.Context, tutorID uuid.UUID, paging pagination.Params) ([]MapelPerTutor, int64, error)
	GetListSiswaTutor(ctx context.Context, f SiswaTutorFilter) ([]SiswaPerTutor, int64, error)
	GetListCalonSiswa(ctx context.Context, f CalonSiswaFilter) ([]CalonSiswa, int64, error)
}

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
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

func (s *Service) TambahTutorMapel(ctx context.Context, aktorID uuid.UUID, body TambahTutorMapelRequest) (HasilTambahTutor, error) {
	if body.MapelID < 1 {
		return HasilTambahTutor{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}
	ids, err := validasiIDTutor(body.UserIDs)
	if err != nil {
		return HasilTambahTutor{}, err
	}

	perubahan, err := s.repo.TambahTutorMapel(ctx, body.MapelID, ids)
	if err != nil {
		var tidakValid *TutorTidakValid
		switch {
		case errors.As(err, &tidakValid):
			return HasilTambahTutor{}, httpx.BadRequest(fmt.Sprintf("Akun dengan id %s tidak ditemukan atau nonaktif", tidakValid.ID), err)
		case errors.Is(err, ErrMapelTidakDitemukan):
			return HasilTambahTutor{}, httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrMapelNonaktif):
			return HasilTambahTutor{}, httpx.BadRequest("Mapel sudah nonaktif", err)
		}
		return HasilTambahTutor{}, err
	}

	if len(perubahan.NamaTutor) > 0 {
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menambah tutor %s ke mapel %s", strings.Join(perubahan.NamaTutor, ", "), perubahan.NamaMapel))
	}

	ditambahkan := int64(len(perubahan.NamaTutor))
	return HasilTambahTutor{
		Ditambahkan:    ditambahkan,
		SudahTerdaftar: int64(len(ids)) - ditambahkan,
	}, nil
}

func (s *Service) GetListTutorMapel(ctx context.Context, p ListTutorMapelParams) ([]MapelTutor, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListTutorMapel(ctx, f)
}

func (s *Service) HapusTutorMapel(ctx context.Context, aktorID uuid.UUID, mapelID int64, userID uuid.UUID) error {
	perubahan, err := s.repo.HapusTutorMapel(ctx, mapelID, userID)
	switch {
	case errors.Is(err, ErrTutorTidakTerdaftar):
		return httpx.NotFound("Tutor tidak terdaftar di mapel ini", err)
	case errors.Is(err, ErrTutorSudahPunyaPertemuan):
		return httpx.Conflict("Tutor sudah punya pertemuan di mapel ini, tidak bisa dihapus", err)
	case err != nil:
		return err
	}

	s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menghapus tutor %s dari mapel %s", strings.Join(perubahan.NamaTutor, ", "), perubahan.NamaMapel))
	return nil
}

func (s *Service) TambahSiswaTutor(ctx context.Context, aktorID uuid.UUID, body TambahSiswaTutorRequest) (HasilTambahTutor, error) {
	baru, err := validasiSiswaTutor(body)
	if err != nil {
		return HasilTambahTutor{}, err
	}

	perubahan, err := s.repo.TambahSiswaTutor(ctx, baru)
	if err != nil {
		var bukanPengajar *TutorBukanPengajar
		var nonaktif *TutorNonaktif
		switch {
		case errors.Is(err, ErrMapelTidakDitemukan):
			return HasilTambahTutor{}, httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrMapelNonaktif):
			return HasilTambahTutor{}, httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrSiswaTidakDitemukan):
			return HasilTambahTutor{}, httpx.BadRequest("Siswa tidak ditemukan", err)
		case errors.Is(err, ErrSiswaNonaktif):
			return HasilTambahTutor{}, httpx.BadRequest("Siswa sudah nonaktif", err)
		case errors.Is(err, ErrSiswaTanpaTarif):
			return HasilTambahTutor{}, httpx.BadRequest("Siswa belum punya tarif untuk mapel ini", err)
		case errors.As(err, &bukanPengajar):
			return HasilTambahTutor{}, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s tidak terdaftar di mapel ini", bukanPengajar.ID), err)
		case errors.As(err, &nonaktif):
			return HasilTambahTutor{}, httpx.BadRequest(fmt.Sprintf("Tutor %s sudah nonaktif", nonaktif.Nama), err)
		}
		return HasilTambahTutor{}, err
	}

	if len(perubahan.NamaTutor) > 0 {
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menambah tutor %s untuk %s %s", strings.Join(perubahan.NamaTutor, ", "), perubahan.NamaMapel, perubahan.NamaSiswa))
	}

	ditambahkan := int64(len(perubahan.NamaTutor))
	return HasilTambahTutor{
		Ditambahkan:    ditambahkan,
		SudahTerdaftar: int64(len(baru.TutorIDs)) - ditambahkan,
	}, nil
}

func (s *Service) HapusSiswaTutor(ctx context.Context, aktorID, siswaID uuid.UUID, mapelID int64, tutorID uuid.UUID) error {
	perubahan, err := s.repo.HapusSiswaTutor(ctx, siswaID, mapelID, tutorID)
	if errors.Is(err, ErrBukanTutorSiswa) {
		return httpx.NotFound("Tutor tidak mengajar siswa ini di mapel tersebut", err)
	}
	if err != nil {
		return err
	}

	s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menghapus tutor %s dari %s %s", strings.Join(perubahan.NamaTutor, ", "), perubahan.NamaMapel, perubahan.NamaSiswa))
	return nil
}

func (s *Service) GetListPertemuanTutor(ctx context.Context, a identity.Actor, tutorID uuid.UUID, p ListPertemuanTutorParams) ([]PertemuanTutor, int64, error) {
	if !a.BolehAkses(tutorID) {
		return nil, 0, httpx.Forbidden("Kamu hanya bisa melihat pertemuan milikmu sendiri")
	}

	f, err := buildPertemuanFilter(tutorID, p)
	if err != nil {
		return nil, 0, err
	}

	items, total, err := s.repo.GetListPertemuanTutor(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		if err := s.cekTutorAda(ctx, tutorID); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (s *Service) GetListMapelTutor(ctx context.Context, a identity.Actor, tutorID uuid.UUID, paging pagination.Params) ([]MapelPerTutor, int64, error) {
	if !a.BolehAkses(tutorID) {
		return nil, 0, httpx.Forbidden("Kamu hanya bisa melihat mapel milikmu sendiri")
	}

	items, total, err := s.repo.GetListMapelTutor(ctx, tutorID, paging)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		if err := s.cekTutorAda(ctx, tutorID); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (s *Service) GetListSiswaTutor(ctx context.Context, a identity.Actor, f SiswaTutorFilter) ([]SiswaPerTutor, int64, error) {
	if !a.BolehAkses(f.TutorID) {
		return nil, 0, httpx.Forbidden("Kamu hanya bisa melihat siswa milikmu sendiri")
	}

	items, total, err := s.repo.GetListSiswaTutor(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		if err := s.cekTutorAda(ctx, f.TutorID); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (s *Service) GetListCalonSiswa(ctx context.Context, f CalonSiswaFilter) ([]CalonSiswa, int64, error) {
	return s.repo.GetListCalonSiswa(ctx, f)
}

func (s *Service) cekTutorAda(ctx context.Context, id uuid.UUID) error {
	ada, err := s.repo.TutorAda(ctx, id)
	if err != nil {
		return err
	}
	if !ada {
		return ErrTutorTidakDitemukan
	}
	return nil
}

func buildFilter(p ListTutorMapelParams) (TutorMapelFilter, error) {
	f := TutorMapelFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	switch strings.TrimSpace(p.Status) {
	case "":
	case "aktif", "nonaktif":
		active := strings.TrimSpace(p.Status) == "aktif"
		f.IsActive = &active
	default:
		return TutorMapelFilter{}, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return TutorMapelFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return TutorMapelFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	return f, nil
}

func validasiSiswaTutor(body TambahSiswaTutorRequest) (SiswaTutorBaru, error) {
	siswaID, err := uuid.Parse(strings.TrimSpace(body.SiswaID))
	if err != nil {
		return SiswaTutorBaru{}, httpx.BadRequest("siswa_id tidak valid", err)
	}
	if body.MapelID < 1 {
		return SiswaTutorBaru{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}
	ids, err := validasiIDTutor(body.TutorIDs)
	if err != nil {
		return SiswaTutorBaru{}, err
	}
	return SiswaTutorBaru{SiswaID: siswaID, MapelID: body.MapelID, TutorIDs: ids}, nil
}

func validasiIDTutor(input []string) ([]uuid.UUID, error) {
	if len(input) < 1 {
		return nil, httpx.BadRequest("Daftar tutor tidak boleh kosong", nil)
	}
	if len(input) > 100 {
		return nil, httpx.BadRequest("Maksimal 100 tutor sekali tambah", nil)
	}

	ids := make([]uuid.UUID, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for i, raw := range input {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id tutor ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func buildPertemuanFilter(tutorID uuid.UUID, p ListPertemuanTutorParams) (PertemuanTutorFilter, error) {
	f := PertemuanTutorFilter{
		TutorID: tutorID,
		Paging:  p.Paging,
	}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return PertemuanTutorFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return PertemuanTutorFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return PertemuanTutorFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	status, err := statusPertemuanQuery(p.Status)
	if err != nil {
		return PertemuanTutorFilter{}, err
	}
	f.Status = status

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return PertemuanTutorFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return PertemuanTutorFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return PertemuanTutorFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	return f, nil
}

func statusPertemuanQuery(raw []string) ([]string, error) {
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
