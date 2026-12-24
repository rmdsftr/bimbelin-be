package users

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

type repository interface {
	GetSession(ctx context.Context, id uuid.UUID) (Session, error)
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
	GetListUsers(ctx context.Context, f UserFilter) ([]User, error)
	CountTotalUsers(ctx context.Context, f UserFilter) (int64, error)
	CreateUser(ctx context.Context, u NewUser) (User, error)
	GetRingkasan(ctx context.Context) (RingkasanUsers, error)
}

var (
	polaNoHp       = regexp.MustCompile(`^\+?[0-9]+$`)
	polaNoRekening = regexp.MustCompile(`^[0-9]+$`)
)

type Service struct {
	repo repository
}

func NewService(r repository) *Service {
	return &Service{
		repo: r,
	}
}

func (s *Service) GetSession(ctx context.Context, id uuid.UUID) (auth.User, error) {
	sess, err := s.repo.GetSession(ctx, id)
	if errors.Is(err, ErrUserNotFound) {
		return auth.User{}, auth.ErrUserNotFound
	}
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{
		WebSessionID: sess.WebSessionID,
		Role:         sess.Role,
		IsActive:     sess.IsActive,
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, id uuid.UUID) (Profile, error) {
	return s.repo.GetProfile(ctx, id)
}

func (s *Service) GetListUsers(ctx context.Context, p ListParams) ([]User, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}

	users, err := s.repo.GetListUsers(ctx, f)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountTotalUsers(ctx, f)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func buildFilter(p ListParams) (UserFilter, error) {
	f := UserFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	switch p.Role {
	case "":
	case auth.RoleOwner, auth.RoleTutor:
		role := p.Role
		f.Role = &role
	default:
		return UserFilter{}, httpx.BadRequest("Query role harus owner atau tutor", nil)
	}

	switch p.Status {
	case "":
	case "aktif", "nonaktif":
		active := p.Status == "aktif"
		f.IsActive = &active
	default:
		return UserFilter{}, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return f, nil
}

func (s *Service) CreateUser(ctx context.Context, body CreateUserRequest) (User, error) {
	u, err := validasiAkunBaru(body)
	if err != nil {
		return User{}, err
	}

	created, err := s.repo.CreateUser(ctx, u)
	if errors.Is(err, ErrEmailSudahTerdaftar) {
		return User{}, httpx.Conflict("Email sudah terdaftar", err)
	}
	if err != nil {
		return User{}, err
	}
	return created, nil
}

func validasiAkunBaru(body CreateUserRequest) (NewUser, error) {
	nama := strings.TrimSpace(body.Nama)
	if nama == "" {
		return NewUser{}, httpx.BadRequest("Nama wajib diisi", nil)
	}
	if utf8.RuneCountInString(nama) > 100 {
		return NewUser{}, httpx.BadRequest("Nama maksimal 100 karakter", nil)
	}

	email := strings.TrimSpace(body.Email)
	if email == "" {
		return NewUser{}, httpx.BadRequest("Email wajib diisi", nil)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return NewUser{}, httpx.BadRequest("Format email tidak valid", err)
	}
	email = strings.ToLower(email)
	if utf8.RuneCountInString(email) > 150 {
		return NewUser{}, httpx.BadRequest("Email maksimal 150 karakter", nil)
	}
	if !strings.HasSuffix(email, "@gmail.com") {
		return NewUser{}, httpx.BadRequest("Hanya email Gmail (@gmail.com) yang bisa didaftarkan", nil)
	}

	role := strings.TrimSpace(body.Role)
	switch role {
	case "":
		return NewUser{}, httpx.BadRequest("Role wajib diisi", nil)
	case auth.RoleOwner, auth.RoleTutor:
	default:
		return NewUser{}, httpx.BadRequest("Role harus owner atau tutor", nil)
	}

	u := NewUser{Nama: nama, Email: email, Role: role}

	if noHp := strings.TrimSpace(body.NoHp); noHp != "" {
		if !polaNoHp.MatchString(noHp) {
			return NewUser{}, httpx.BadRequest("No. HP hanya boleh berisi angka, boleh diawali +", nil)
		}
		if len(noHp) > 20 {
			return NewUser{}, httpx.BadRequest("No. HP maksimal 20 karakter", nil)
		}
		u.NoHp = &noHp
	}

	if namaBank := strings.TrimSpace(body.NamaBank); namaBank != "" {
		if utf8.RuneCountInString(namaBank) > 50 {
			return NewUser{}, httpx.BadRequest("Nama bank maksimal 50 karakter", nil)
		}
		u.NamaBank = &namaBank
	}

	if noRek := strings.TrimSpace(body.NoRekening); noRek != "" {
		if !polaNoRekening.MatchString(noRek) {
			return NewUser{}, httpx.BadRequest("No. rekening hanya boleh berisi angka", nil)
		}
		if len(noRek) > 30 {
			return NewUser{}, httpx.BadRequest("No. rekening maksimal 30 karakter", nil)
		}
		u.NoRekening = &noRek
	}

	return u, nil
}

func (s *Service) GetRingkasan(ctx context.Context) (RingkasanUsers, error) {
	return s.repo.GetRingkasan(ctx)
}
