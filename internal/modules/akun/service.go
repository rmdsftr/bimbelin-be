package akun

import (
	"context"
	"crypto/rand"
	"errors"
	"net/mail"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"bimbelin/internal/helpers/password"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
	"bimbelin/internal/sources/oauth"
)

var dummyHash = sync.OnceValue(func() []byte {
	h, err := password.Hash("bukan-password-siapa-pun")
	if err != nil {
		panic(err)
	}
	return []byte(h)
})

type repository interface {
	GetUserbyEmail(ctx context.Context, email string) (Identity, error)
	GetUserbyGoogleID(ctx context.Context, googleID string) (Identity, error)
	GetUserbyID(ctx context.Context, id uuid.UUID) (Identity, error)
	GantiPassword(ctx context.Context, g GantiPassword) error
	LinkGoogleID(ctx context.Context, id uuid.UUID, googleID string) error
	SetWebSession(ctx context.Context, id uuid.UUID, sessionID string) error
	ClearWebSession(ctx context.Context, id uuid.UUID, sessionID string) error
}

type googleVerifier interface {
	VerifyIDToken(ctx context.Context, raw string) (oauth.GoogleUser, error)
}

type passwordQuota interface {
	Take(ctx context.Context, key string) error
	Release(ctx context.Context, key string)
}

type pengirimEmail interface {
	Kirim(s mailer.Surat)
}

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

type Service struct {
	repo      repository
	tokens    *auth.Token
	sessions  auth.UserStore
	google    googleVerifier
	quota     passwordQuota
	email     pengirimEmail
	aktivitas pencatatAktivitas
}

func NewService(r repository, tokens *auth.Token, sessions auth.UserStore, google googleVerifier, quota passwordQuota, email pengirimEmail, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      r,
		tokens:    tokens,
		sessions:  sessions,
		google:    google,
		quota:     quota,
		email:     email,
		aktivitas: aktivitas,
	}
}

func (s *Service) LoginbyEmail(ctx context.Context, body LoginEmail) (LoginResult, error) {
	email := strings.TrimSpace(body.Email)
	if email == "" {
		return LoginResult{}, httpx.BadRequest("Email tidak boleh kosong", nil)
	}
	if body.Password == "" {
		return LoginResult{}, httpx.BadRequest("Password tidak boleh kosong", nil)
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return LoginResult{}, httpx.BadRequest("Format email tidak valid", err)
	}

	akun, err := s.repo.GetUserbyEmail(ctx, addr.Address)
	if errors.Is(err, ErrAkunNotFound) {
		return LoginResult{}, httpx.Unauthorized("Akun tidak terdaftar", err)
	}
	if err != nil {
		return LoginResult{}, err
	}

	if akun.PasswordHash == nil {
		bcrypt.CompareHashAndPassword(dummyHash(), []byte(body.Password))
		return LoginResult{}, loginGagal(errors.New("akun tidak punya password"))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*akun.PasswordHash), []byte(body.Password)); err != nil {
		return LoginResult{}, loginGagal(err)
	}

	if !akun.IsActive {
		return LoginResult{}, httpx.Forbidden("Akun kamu nonaktif, hubungi owner")
	}

	hasil, err := s.buatSesi(ctx, akun)
	if err != nil {
		return LoginResult{}, err
	}
	s.aktivitas.Catat(ctx, akun.ID, "Login dengan email")
	return hasil, nil
}

func (s *Service) LoginByGoogle(ctx context.Context, body LoginGoogle) (LoginResult, error) {
	raw := strings.TrimSpace(body.IDToken)
	if raw == "" {
		return LoginResult{}, httpx.BadRequest("id_token tidak boleh kosong", nil)
	}

	gu, err := s.google.VerifyIDToken(ctx, raw)
	if err != nil {
		return LoginResult{}, httpx.Unauthorized("Login Google gagal, coba lagi", err)
	}

	akun, err := s.repo.GetUserbyGoogleID(ctx, gu.ID)
	if errors.Is(err, ErrAkunNotFound) {
		akun, err = s.tautkanGoogle(ctx, gu)
	}
	if err != nil {
		return LoginResult{}, err
	}

	if !akun.IsActive {
		return LoginResult{}, httpx.Forbidden("Akun kamu nonaktif, hubungi owner")
	}

	hasil, err := s.buatSesi(ctx, akun)
	if err != nil {
		return LoginResult{}, err
	}
	s.aktivitas.Catat(ctx, akun.ID, "Login dengan Google")
	return hasil, nil
}

func (s *Service) tautkanGoogle(ctx context.Context, gu oauth.GoogleUser) (Identity, error) {
	if !gu.EmailVerified {
		return Identity{}, httpx.Forbidden("Email Google belum terverifikasi")
	}

	akun, err := s.repo.GetUserbyEmail(ctx, gu.Email)
	if errors.Is(err, ErrAkunNotFound) {
		return Identity{}, httpx.Unauthorized("Akun tidak terdaftar", err)
	}
	if err != nil {
		return Identity{}, err
	}

	if akun.GoogleID != nil {
		return Identity{}, httpx.Conflict("Email ini sudah terhubung dengan akun Google lain", ErrGoogleSudahTertaut)
	}

	err = s.repo.LinkGoogleID(ctx, akun.ID, gu.ID)
	if errors.Is(err, ErrGoogleSudahTertaut) {
		return Identity{}, httpx.Conflict("Email ini sudah terhubung dengan akun Google lain", err)
	}
	if err != nil {
		return Identity{}, err
	}

	akun.GoogleID = &gu.ID
	return akun, nil
}

func (s *Service) buatSesi(ctx context.Context, akun Identity) (LoginResult, error) {
	sessionID := rand.Text()
	if err := s.repo.SetWebSession(ctx, akun.ID, sessionID); err != nil {
		return LoginResult{}, err
	}

	pair, err := s.tokens.BuatToken(auth.Payload{
		UserID:       akun.ID.String(),
		WebSessionID: sessionID,
		Role:         akun.Role,
	})
	if err != nil {
		return LoginResult{}, httpx.InternalError("Gagal membuat token", err)
	}

	return LoginResult{
		Tokens: pair,
		UserID: akun.ID.String(),
		Nama:   akun.Nama,
		Role:   akun.Role,
	}, nil
}

func (s *Service) GantiPassword(ctx context.Context, p auth.Payload, body GantiPasswordRequest) (bool, error) {
	id, err := uuid.Parse(p.UserID)
	if err != nil {
		return false, httpx.Unauthorized("Token tidak valid", err)
	}
	if err := cekPasswordBaru(body); err != nil {
		return false, err
	}

	akun, err := s.repo.GetUserbyID(ctx, id)
	if errors.Is(err, ErrAkunNotFound) {
		return false, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return false, err
	}

	sudahPunya := akun.PasswordHash != nil
	if sudahPunya {
		if err := s.cekBukti(ctx, akun, body); err != nil {
			return false, err
		}
		if bcrypt.CompareHashAndPassword([]byte(*akun.PasswordHash), []byte(body.PasswordBaru)) == nil {
			return false, httpx.BadRequest("Password baru tidak boleh sama dengan password lama", nil)
		}
	}

	hash, err := password.Hash(body.PasswordBaru)
	if err != nil {
		return false, err
	}

	err = s.repo.GantiPassword(ctx, GantiPassword{
		ID:       id,
		HashLama: akun.PasswordHash,
		HashBaru: hash,
		Sesi:     p.WebSessionID,
	})
	if errors.Is(err, ErrPasswordBerubah) {
		return false, httpx.Conflict("Password gagal diubah, silakan coba lagi", err)
	}
	if err != nil {
		return false, err
	}

	if sudahPunya {
		s.aktivitas.Catat(ctx, id, "Mengubah password")
		s.email.Kirim(emailPasswordDiubah(akun, time.Now()))
	} else {
		s.aktivitas.Catat(ctx, id, "Membuat password")
	}
	return sudahPunya, nil
}

func cekPasswordBaru(body GantiPasswordRequest) error {
	if err := password.Validate("Password baru", body.PasswordBaru); err != nil {
		return err
	}
	if body.PasswordLama != "" && strings.TrimSpace(body.IDToken) != "" {
		return httpx.BadRequest("Kirim password lama atau konfirmasi Google, salah satu saja", nil)
	}
	return nil
}

func (s *Service) cekBukti(ctx context.Context, akun Identity, body GantiPasswordRequest) error {
	if raw := strings.TrimSpace(body.IDToken); raw != "" {
		if akun.GoogleID == nil {
			return httpx.BadRequest("Akunmu belum terhubung ke Google, logout lalu masuk lewat Google dulu", nil)
		}
		gu, err := s.google.VerifyIDToken(ctx, raw)
		if err != nil {
			return httpx.BadRequest("Konfirmasi Google gagal, coba lagi", err)
		}
		if gu.ID != *akun.GoogleID {
			return httpx.BadRequest("Akun Google tidak sesuai dengan akunmu", nil)
		}
		return nil
	}

	if body.PasswordLama == "" {
		return httpx.BadRequest("Password lama wajib diisi", nil)
	}
	key := akun.ID.String()
	if err := s.quota.Take(ctx, key); err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*akun.PasswordHash), []byte(body.PasswordLama)); err != nil {
		return httpx.BadRequest("Password lama salah", err)
	}
	s.quota.Release(ctx, key)
	return nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (auth.TokenPair, error) {
	return auth.Refresh(ctx, s.tokens, s.sessions, refreshToken)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	claims, err := s.tokens.BacaRefreshToken(refreshToken)
	if err != nil {
		return nil
	}

	id, err := uuid.Parse(claims.Payload.UserID)
	if err != nil {
		return nil
	}

	return s.repo.ClearWebSession(ctx, id, claims.Payload.WebSessionID)
}

func loginGagal(cause error) error {
	return httpx.Unauthorized("Email atau password salah", cause)
}
