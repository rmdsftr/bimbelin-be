package akun

import (
	"context"
	"crypto/rand"
	"errors"
	"net/mail"
	"strings"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/oauth"
)

const bcryptCost = 12

var dummyHash = sync.OnceValue(func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("bukan-password-siapa-pun"), bcryptCost)
	if err != nil {
		panic(err)
	}
	return h
})

type repository interface {
	GetUserbyEmail(ctx context.Context, email string) (Identity, error)
	GetUserbyGoogleID(ctx context.Context, googleID string) (Identity, error)
	LinkGoogleID(ctx context.Context, id uuid.UUID, googleID string) error
	SetWebSession(ctx context.Context, id uuid.UUID, sessionID string) error
	ClearWebSession(ctx context.Context, id uuid.UUID, sessionID string) error
}

type googleVerifier interface {
	VerifyIDToken(ctx context.Context, raw string) (oauth.GoogleUser, error)
}

type Service struct {
	repo     repository
	tokens   *auth.Token
	sessions auth.UserStore
	google   googleVerifier
}

func NewService(r repository, tokens *auth.Token, sessions auth.UserStore, google googleVerifier) *Service {
	return &Service{
		repo:     r,
		tokens:   tokens,
		sessions: sessions,
		google:   google,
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

	return s.buatSesi(ctx, akun)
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

	return s.buatSesi(ctx, akun)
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
