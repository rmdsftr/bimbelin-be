package master

import (
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/optional"
	"bimbelin/internal/platform/pagination"
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

var maxTarif = decimal.New(1, 16)

type repository interface {
	CreateJenjang(ctx context.Context, j CreateJenjang) error
	GetListJenjang(ctx context.Context, p pagination.Params) ([]Jenjang, int64, error)
	UpdateUrutanJenjang(ctx context.Context, ids []int64) error
	UpdateJenjang(ctx context.Context, id int64, j UpdateJenjang) error
	DeleteJenjang(ctx context.Context, id int64) error
	CreateMapel(ctx context.Context, m CreateMapel) error
	GetListMapel(ctx context.Context, f MapelFilter) ([]Mapel, int64, error)
	UpdateMapel(ctx context.Context, id int64, m UpdateMapel) error
	DeleteMapel(ctx context.Context, id int64) (bool, error)
	AktifkanMapel(ctx context.Context, id int64) error
	CreateMateri(ctx context.Context, a Aktor, m CreateMateri) error
	GetListMateri(ctx context.Context, f MateriFilter) ([]Materi, int64, error)
	UpdateMateri(ctx context.Context, a Aktor, id int64, m UpdateMateri) error
	UpdateUrutanTujuanMateri(ctx context.Context, a Aktor, materiID int64, ids []int64) error
	DeleteMateri(ctx context.Context, a Aktor, id int64) error
	UpdateUrutanMateri(ctx context.Context, a Aktor, u UpdateUrutanMateri) error
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateJenjang(ctx context.Context, j CreateJenjang) error {
	nama, err := validasiNama(j.NamaJenjang)
	if err != nil {
		return err
	}
	j.NamaJenjang = nama

	if j.DefaultTarif != nil {
		if err := validasiTarif(*j.DefaultTarif); err != nil {
			return err
		}
	}

	if j.DefaultDurasiMenit != nil {
		if err := validasiDurasi(*j.DefaultDurasiMenit); err != nil {
			return err
		}
	}

	if err := validasiRentangKelas(j.KelasMin, j.KelasMax); err != nil {
		return err
	}

	if err := s.repo.CreateJenjang(ctx, j); err != nil {
		if errors.Is(err, ErrDuplicateJenjang) {
			return httpx.Conflict("Nama jenjang sudah digunakan", err)
		}
		return err
	}

	return nil
}

func (s *Service) GetListJenjang(ctx context.Context, p pagination.Params) ([]Jenjang, int64, error) {
	return s.repo.GetListJenjang(ctx, p)
}

func (s *Service) UpdateUrutanJenjang(ctx context.Context, j UpdateUrutan) error {
	if len(j.IDs) < 1 {
		return httpx.BadRequest("Daftar jenjang tidak boleh kosong", nil)
	}

	seen := make(map[int64]struct{}, len(j.IDs))
	for _, id := range j.IDs {
		if _, ok := seen[id]; ok {
			return httpx.BadRequest(fmt.Sprintf("Jenjang dengan id %d dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
	}

	if err := s.repo.UpdateUrutanJenjang(ctx, j.IDs); err != nil {
		if errors.Is(err, ErrUrutanTidakValid) {
			return httpx.BadRequest("Daftar jenjang harus berisi semua jenjang yang ada", err)
		}
		return err
	}
	return nil
}

func (s *Service) UpdateJenjang(ctx context.Context, id int64, j UpdateJenjang) error {
	if !j.NamaJenjang.Set && !j.DefaultTarif.Set && !j.DefaultDurasiMenit.Set && !j.KelasMin.Set && !j.KelasMax.Set {
		return httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	if j.NamaJenjang.Set {
		if j.NamaJenjang.Null {
			return httpx.BadRequest("Nama jenjang tidak boleh kosong", nil)
		}
		nama, err := validasiNama(j.NamaJenjang.V)
		if err != nil {
			return err
		}
		j.NamaJenjang.V = nama
	}

	if j.DefaultTarif.Set && !j.DefaultTarif.Null {
		if err := validasiTarif(j.DefaultTarif.V); err != nil {
			return err
		}
	}

	if j.DefaultDurasiMenit.Set && !j.DefaultDurasiMenit.Null {
		if err := validasiDurasi(j.DefaultDurasiMenit.V); err != nil {
			return err
		}
	}

	if j.KelasMin.Set != j.KelasMax.Set {
		return httpx.BadRequest("kelas_min dan kelas_max harus dikirim bersamaan", nil)
	}
	if j.KelasMin.Set {
		if err := validasiRentangKelas(nilaiOpsional(j.KelasMin), nilaiOpsional(j.KelasMax)); err != nil {
			return err
		}
	}

	if err := s.repo.UpdateJenjang(ctx, id, j); err != nil {
		if errors.Is(err, ErrJenjangTidakDitemukan) {
			return httpx.NotFound("Jenjang tidak ditemukan", err)
		}
		if errors.Is(err, ErrRentangKelasBentrok) {
			return httpx.Conflict("Masih ada siswa di jenjang ini dengan kelas di luar rentang baru", err)
		}
		if errors.Is(err, ErrDuplicateJenjang) {
			return httpx.Conflict("Nama jenjang sudah digunakan", err)
		}
		return err
	}
	return nil
}

func (s *Service) DeleteJenjang(ctx context.Context, id int64) error {
	if err := s.repo.DeleteJenjang(ctx, id); err != nil {
		if errors.Is(err, ErrJenjangTidakDitemukan) {
			return httpx.NotFound("Jenjang tidak ditemukan", err)
		}
		if errors.Is(err, ErrJenjangDipakai) {
			return httpx.Conflict("Data jenjang masih digunakan oleh materi atau siswa", err)
		}
		return err
	}
	return nil
}

func validasiNama(nama string) (string, error) {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return "", httpx.BadRequest("Nama jenjang tidak boleh kosong", nil)
	}
	if utf8.RuneCountInString(nama) > 20 {
		return "", httpx.BadRequest("Nama jenjang maksimal 20 karakter", nil)
	}
	return nama, nil
}

func validasiTarif(tarif decimal.Decimal) error {
	if tarif.IsNegative() {
		return httpx.BadRequest("Tarif tidak boleh negatif", nil)
	}
	if !tarif.Equal(tarif.Round(2)) {
		return httpx.BadRequest("Tarif maksimal 2 angka di belakang koma", nil)
	}
	if tarif.GreaterThanOrEqual(maxTarif) {
		return httpx.BadRequest("Tarif melebihi batas maksimal", nil)
	}
	return nil
}

func validasiDurasi(durasi int16) error {
	if durasi < 1 {
		return httpx.BadRequest("Durasi minimal 1 menit", nil)
	}
	return nil
}

func (s *Service) CreateMapel(ctx context.Context, m CreateMapel) error {
	nama, err := validasiNamaMapel(m.NamaMapel)
	if err != nil {
		return err
	}
	m.NamaMapel = nama

	if err := s.repo.CreateMapel(ctx, m); err != nil {
		var dup *MapelDuplikat
		if errors.As(err, &dup) && !dup.IsActive {
			return httpx.Conflict("Mapel dengan nama ini sudah ada tapi nonaktif", err).WithData(dup)
		}
		if dup != nil || errors.Is(err, ErrDuplicateMapel) {
			return httpx.Conflict("Nama mapel sudah digunakan", err)
		}
		return err
	}
	return nil
}

func validasiRentangKelas(min, max *int16) error {
	if (min == nil) != (max == nil) {
		return httpx.BadRequest("Kelas minimal dan kelas maksimal harus diisi bersamaan", nil)
	}
	if min == nil {
		return nil
	}
	if *min < 1 || *min > 12 || *max < 1 || *max > 12 {
		return httpx.BadRequest("Kelas minimal dan maksimal harus antara 1 dan 12", nil)
	}
	if *min > *max {
		return httpx.BadRequest("Kelas minimal tidak boleh lebih besar dari kelas maksimal", nil)
	}
	return nil
}

func nilaiOpsional[T any](v optional.Value[T]) *T {
	if !v.Set || v.Null {
		return nil
	}
	return &v.V
}

func validasiNamaMapel(nama string) (string, error) {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return "", httpx.BadRequest("Nama mapel tidak boleh kosong", nil)
	}
	if utf8.RuneCountInString(nama) > 100 {
		return "", httpx.BadRequest("Nama mapel maksimal 100 karakter", nil)
	}
	return nama, nil
}

func (s *Service) GetListMapel(ctx context.Context, status string, paging pagination.Params) ([]Mapel, int64, error) {
	var isActive *bool
	switch strings.TrimSpace(status) {
	case "":
	case "aktif":
		v := true
		isActive = &v
	case "nonaktif":
		v := false
		isActive = &v
	default:
		return nil, 0, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return s.repo.GetListMapel(ctx, MapelFilter{IsActive: isActive, Paging: paging})
}

func (s *Service) UpdateMapel(ctx context.Context, id int64, m UpdateMapel) error {
	nama, err := validasiNamaMapel(m.NamaMapel)
	if err != nil {
		return err
	}
	m.NamaMapel = nama

	if err := s.repo.UpdateMapel(ctx, id, m); err != nil {
		if errors.Is(err, ErrMapelTidakDitemukan) {
			return httpx.NotFound("Mapel tidak ditemukan", err)
		}
		if errors.Is(err, ErrDuplicateMapel) {
			return httpx.Conflict("Nama mapel sudah digunakan", err)
		}
		return err
	}
	return nil
}

func (s *Service) DeleteMapel(ctx context.Context, id int64) (bool, error) {
	softDelete, err := s.repo.DeleteMapel(ctx, id)
	if err != nil {
		if errors.Is(err, ErrMapelTidakDitemukan) {
			return false, httpx.NotFound("Mapel tidak ditemukan", err)
		}
		return false, err
	}
	return softDelete, nil
}

func (s *Service) CreateMateri(ctx context.Context, a Aktor, m CreateMateri) error {
	if m.MapelID < 1 {
		return httpx.BadRequest("Mapel wajib dipilih", nil)
	}
	if m.JenjangID < 1 {
		return httpx.BadRequest("Jenjang wajib dipilih", nil)
	}

	topik, err := validasiTopik(m.Topik)
	if err != nil {
		return err
	}
	m.Topik = topik

	if m.Deskripsi != nil {
		deskripsi := strings.TrimSpace(*m.Deskripsi)
		if deskripsi == "" {
			m.Deskripsi = nil
		} else {
			m.Deskripsi = &deskripsi
		}
	}

	if len(m.Tujuan) > 100 {
		return httpx.BadRequest("Tujuan materi maksimal 100", nil)
	}
	tujuan := make([]string, 0, len(m.Tujuan))
	for i, t := range m.Tujuan {
		t = strings.TrimSpace(t)
		if t == "" {
			return httpx.BadRequest(fmt.Sprintf("Tujuan materi ke-%d tidak boleh kosong", i+1), nil)
		}
		if utf8.RuneCountInString(t) > 255 {
			return httpx.BadRequest(fmt.Sprintf("Tujuan materi ke-%d maksimal 255 karakter", i+1), nil)
		}
		tujuan = append(tujuan, t)
	}
	m.Tujuan = tujuan

	if err := s.repo.CreateMateri(ctx, a, m); err != nil {
		switch {
		case errors.Is(err, ErrMapelTidakDitemukan):
			return httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrBukanPengajarMapel):
			return httpx.Forbidden("Kamu bukan pengajar mapel ini")
		case errors.Is(err, ErrMapelNonaktif):
			return httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrJenjangTidakDitemukan):
			return httpx.BadRequest("Jenjang tidak ditemukan", err)
		case errors.Is(err, ErrDuplicateMateri):
			return httpx.Conflict("Topik sudah ada untuk mapel dan jenjang ini", err)
		}
		return err
	}
	return nil
}

func (s *Service) GetListMateri(ctx context.Context, a Aktor, p ListMateriParams) ([]Materi, int64, error) {
	f := MateriFilter{Paging: p.Paging}
	if !a.IsOwner {
		f.TutorID = &a.UserID
	}

	if jenjang := strings.TrimSpace(p.Jenjang); jenjang != "" {
		f.Jenjang = &jenjang
	}
	if mapel := strings.TrimSpace(p.Mapel); mapel != "" {
		f.Mapel = &mapel
	}
	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	switch strings.TrimSpace(p.Status) {
	case "", "aktif":
		f.IsActive = true
	case "nonaktif":
		f.IsActive = false
	default:
		return nil, 0, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return s.repo.GetListMateri(ctx, f)
}

func (s *Service) AktifkanMapel(ctx context.Context, id int64) error {
	if err := s.repo.AktifkanMapel(ctx, id); err != nil {
		if errors.Is(err, ErrMapelTidakDitemukan) {
			return httpx.NotFound("Mapel tidak ditemukan", err)
		}
		return err
	}
	return nil
}

func validasiTopik(topik string) (string, error) {
	topik = strings.TrimSpace(topik)
	if topik == "" {
		return "", httpx.BadRequest("Topik tidak boleh kosong", nil)
	}
	if utf8.RuneCountInString(topik) > 150 {
		return "", httpx.BadRequest("Topik maksimal 150 karakter", nil)
	}
	return topik, nil
}

func (s *Service) UpdateMateri(ctx context.Context, a Aktor, id int64, m UpdateMateri) error {
	if !m.Topik.Set && !m.Deskripsi.Set && !m.Tujuan.Set {
		return httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	if m.Topik.Set {
		if m.Topik.Null {
			return httpx.BadRequest("Topik tidak boleh kosong", nil)
		}
		topik, err := validasiTopik(m.Topik.V)
		if err != nil {
			return err
		}
		m.Topik.V = topik
	}

	if m.Deskripsi.Set && !m.Deskripsi.Null {
		m.Deskripsi.V = strings.TrimSpace(m.Deskripsi.V)
		if m.Deskripsi.V == "" {
			m.Deskripsi.Null = true
		}
	}

	if m.Tujuan.Set {
		if m.Tujuan.Null {
			return httpx.BadRequest("Tujuan tidak boleh null", nil)
		}
		if len(m.Tujuan.V) > 100 {
			return httpx.BadRequest("Tujuan materi maksimal 100", nil)
		}
		seen := make(map[int64]struct{}, len(m.Tujuan.V))
		for i := range m.Tujuan.V {
			t := &m.Tujuan.V[i]
			if t.ID != nil {
				if *t.ID < 1 {
					return httpx.BadRequest(fmt.Sprintf("Id tujuan materi ke-%d tidak valid", i+1), nil)
				}
				if _, ok := seen[*t.ID]; ok {
					return httpx.BadRequest(fmt.Sprintf("Tujuan dengan id %d dikirim lebih dari sekali", *t.ID), nil)
				}
				seen[*t.ID] = struct{}{}
			}
			t.Deskripsi = strings.TrimSpace(t.Deskripsi)
			if t.Deskripsi == "" {
				return httpx.BadRequest(fmt.Sprintf("Tujuan materi ke-%d tidak boleh kosong", i+1), nil)
			}
			if utf8.RuneCountInString(t.Deskripsi) > 255 {
				return httpx.BadRequest(fmt.Sprintf("Tujuan materi ke-%d maksimal 255 karakter", i+1), nil)
			}
		}
	}

	if err := s.repo.UpdateMateri(ctx, a, id, m); err != nil {
		switch {
		case errors.Is(err, ErrMateriTidakDitemukan):
			return httpx.NotFound("Materi tidak ditemukan", err)
		case errors.Is(err, ErrBukanPengajarMapel):
			return httpx.Forbidden("Kamu bukan pengajar mapel ini")
		case errors.Is(err, ErrMapelNonaktif):
			return httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrTujuanTidakDitemukan):
			return httpx.BadRequest("Ada tujuan yang tidak ditemukan pada materi ini", err)
		case errors.Is(err, ErrDuplicateMateri):
			return httpx.Conflict("Topik sudah ada untuk mapel dan jenjang ini", err)
		}
		return err
	}
	return nil
}

func (s *Service) UpdateUrutanTujuanMateri(ctx context.Context, a Aktor, id int64, u UpdateUrutan) error {
	if len(u.IDs) < 1 {
		return httpx.BadRequest("Daftar tujuan materi tidak boleh kosong", nil)
	}

	seen := make(map[int64]struct{}, len(u.IDs))
	for _, tid := range u.IDs {
		if _, ok := seen[tid]; ok {
			return httpx.BadRequest(fmt.Sprintf("Tujuan dengan id %d dikirim lebih dari sekali", tid), nil)
		}
		seen[tid] = struct{}{}
	}

	if err := s.repo.UpdateUrutanTujuanMateri(ctx, a, id, u.IDs); err != nil {
		switch {
		case errors.Is(err, ErrMateriTidakDitemukan):
			return httpx.NotFound("Materi tidak ditemukan", err)
		case errors.Is(err, ErrBukanPengajarMapel):
			return httpx.Forbidden("Kamu bukan pengajar mapel ini")
		case errors.Is(err, ErrMapelNonaktif):
			return httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrUrutanTujuanTidakValid):
			return httpx.BadRequest("Daftar tujuan harus berisi semua tujuan materi ini", err)
		}
		return err
	}
	return nil
}

func (s *Service) DeleteMateri(ctx context.Context, a Aktor, id int64) error {
	if err := s.repo.DeleteMateri(ctx, a, id); err != nil {
		switch {
		case errors.Is(err, ErrMateriTidakDitemukan):
			return httpx.NotFound("Materi tidak ditemukan", err)
		case errors.Is(err, ErrBukanPengajarMapel):
			return httpx.Forbidden("Kamu bukan pengajar mapel ini")
		case errors.Is(err, ErrMateriDipakai):
			return httpx.Conflict("Materi masih digunakan di pertemuan", err)
		}
		return err
	}
	return nil
}

func (s *Service) UpdateUrutanMateri(ctx context.Context, a Aktor, u UpdateUrutanMateri) error {
	if u.MapelID < 1 {
		return httpx.BadRequest("Mapel wajib dipilih", nil)
	}
	if u.JenjangID < 1 {
		return httpx.BadRequest("Jenjang wajib dipilih", nil)
	}
	if len(u.IDs) < 1 {
		return httpx.BadRequest("Daftar materi tidak boleh kosong", nil)
	}

	seen := make(map[int64]struct{}, len(u.IDs))
	for _, id := range u.IDs {
		if _, ok := seen[id]; ok {
			return httpx.BadRequest(fmt.Sprintf("Materi dengan id %d dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
	}

	if err := s.repo.UpdateUrutanMateri(ctx, a, u); err != nil {
		switch {
		case errors.Is(err, ErrMapelTidakDitemukan):
			return httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrBukanPengajarMapel):
			return httpx.Forbidden("Kamu bukan pengajar mapel ini")
		case errors.Is(err, ErrMapelNonaktif):
			return httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrUrutanMateriTidakValid):
			return httpx.BadRequest("Daftar materi harus berisi semua materi pada mapel dan jenjang ini", err)
		}
		return err
	}
	return nil
}
