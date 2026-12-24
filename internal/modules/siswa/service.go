package siswa

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
)

type repository interface {
	CreateSiswa(ctx context.Context, s NewSiswa) (Siswa, error)
	ListSekolah(ctx context.Context, search *string) ([]string, error)
	GetListSiswa(ctx context.Context, f SiswaFilter) ([]SiswaListItem, int64, error)
	GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error)
	GetRingkasan(ctx context.Context) (RingkasanSiswa, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

var (
	polaNISN = regexp.MustCompile(`^[0-9]{10}$`)
	polaNoHp = regexp.MustCompile(`^\+?[0-9]+$`)
)

func (s *Service) CreateSiswa(ctx context.Context, body CreateSiswaRequest) (Siswa, error) {
	n, err := validasiSiswaBaru(body)
	if err != nil {
		return Siswa{}, err
	}

	created, err := s.repo.CreateSiswa(ctx, n)
	if err != nil {
		var luar *KelasDiLuarRentang
		if errors.As(err, &luar) {
			return Siswa{}, httpx.BadRequest(fmt.Sprintf("Kelas untuk jenjang %s harus antara %d dan %d", luar.NamaJenjang, luar.Min, luar.Max), err)
		}
		switch {
		case errors.Is(err, ErrNISNSudahTerdaftar):
			return Siswa{}, httpx.Conflict("NISN sudah terdaftar", err)
		case errors.Is(err, ErrJenjangTidakDitemukan):
			return Siswa{}, httpx.BadRequest("Jenjang tidak ditemukan", err)
		}
		return Siswa{}, err
	}
	return created, nil
}

func (s *Service) ListSekolah(ctx context.Context, search string) ([]string, error) {
	return s.repo.ListSekolah(ctx, opsional(search))
}

func (s *Service) GetListSiswa(ctx context.Context, p ListSiswaParams) ([]SiswaListItem, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListSiswa(ctx, f)
}

func (s *Service) GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error) {
	siswa, err := s.repo.GetSiswa(ctx, id)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return Siswa{}, httpx.NotFound("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return Siswa{}, err
	}
	return siswa, nil
}

func (s *Service) GetRingkasan(ctx context.Context) (RingkasanSiswa, error) {
	return s.repo.GetRingkasan(ctx)
}

func buildFilter(p ListSiswaParams) (SiswaFilter, error) {
	f := SiswaFilter{
		Search:  opsional(p.Search),
		Jenjang: opsional(p.Jenjang),
		Paging:  p.Paging,
	}

	switch strings.TrimSpace(p.Status) {
	case "":
	case "aktif", "nonaktif":
		active := strings.TrimSpace(p.Status) == "aktif"
		f.IsActive = &active
	default:
		return SiswaFilter{}, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return f, nil
}

func validasiSiswaBaru(body CreateSiswaRequest) (NewSiswa, error) {
	nama := strings.TrimSpace(body.NamaSiswa)
	if nama == "" {
		return NewSiswa{}, httpx.BadRequest("Nama siswa wajib diisi", nil)
	}
	if utf8.RuneCountInString(nama) > 100 {
		return NewSiswa{}, httpx.BadRequest("Nama siswa maksimal 100 karakter", nil)
	}

	if body.JenjangID < 1 {
		return NewSiswa{}, httpx.BadRequest("Jenjang wajib dipilih", nil)
	}

	if body.Kelas < 1 || body.Kelas > 12 {
		return NewSiswa{}, httpx.BadRequest("Kelas harus antara 1 dan 12", nil)
	}

	sekolah := strings.TrimSpace(body.Sekolah)
	if sekolah == "" {
		return NewSiswa{}, httpx.BadRequest("Sekolah wajib diisi", nil)
	}
	if utf8.RuneCountInString(sekolah) > 100 {
		return NewSiswa{}, httpx.BadRequest("Sekolah maksimal 100 karakter", nil)
	}

	n := NewSiswa{
		NamaSiswa: nama,
		JenjangID: body.JenjangID,
		Kelas:     body.Kelas,
		Sekolah:   sekolah,
		Alamat:    opsional(body.Alamat),
		Catatan:   opsional(body.Catatan),
	}

	if nisn := opsional(body.NISN); nisn != nil {
		if !polaNISN.MatchString(*nisn) {
			return NewSiswa{}, httpx.BadRequest("NISN harus 10 digit angka", nil)
		}
		n.NISN = nisn
	}

	if namaWali := opsional(body.NamaWali); namaWali != nil {
		if utf8.RuneCountInString(*namaWali) > 100 {
			return NewSiswa{}, httpx.BadRequest("Nama wali maksimal 100 karakter", nil)
		}
		n.NamaWali = namaWali
	}

	if noHp := opsional(body.NoHpWali); noHp != nil {
		if !polaNoHp.MatchString(*noHp) {
			return NewSiswa{}, httpx.BadRequest("No. HP wali hanya boleh berisi angka, boleh diawali +", nil)
		}
		if len(*noHp) > 20 {
			return NewSiswa{}, httpx.BadRequest("No. HP wali maksimal 20 karakter", nil)
		}
		n.NoHpWali = noHp
	}

	if email := opsional(body.EmailWali); email != nil {
		addr, err := mail.ParseAddress(*email)
		if err != nil || addr.Address != *email {
			return NewSiswa{}, httpx.BadRequest("Format email wali tidak valid", err)
		}
		lower := strings.ToLower(*email)
		if utf8.RuneCountInString(lower) > 150 {
			return NewSiswa{}, httpx.BadRequest("Email wali maksimal 150 karakter", nil)
		}
		n.EmailWali = &lower
	}

	return n, nil
}

func opsional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
