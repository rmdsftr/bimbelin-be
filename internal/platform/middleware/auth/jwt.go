package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"bimbelin/internal/platform/config"
)

type Payload struct {
	UserID       string `json:"user_id"`
	WebSessionID string `json:"web_session_id"`
	Role         string `json:"role"`
}

const (
	jenisAccess  = "access"
	jenisRefresh = "refresh"
)

var ErrJenisToken = errors.New("jenis token tidak sesuai")

type Claims struct {
	Payload Payload `json:"payload"`
	Jenis   string  `json:"jenis"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	Access     string
	AccessExp  time.Time
	Refresh    string
	RefreshExp time.Time
}

type Token struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewToken(cfg config.Auth) *Token {
	return &Token{
		secret:     []byte(cfg.JWTSecret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

func (t *Token) BuatToken(payload Payload) (TokenPair, error) {
	access, accessExp, err := t.buat(payload, jenisAccess, t.accessTTL)
	if err != nil {
		return TokenPair{}, err
	}

	refresh, refreshExp, err := t.buat(payload, jenisRefresh, t.refreshTTL)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		Access:     access,
		AccessExp:  accessExp,
		Refresh:    refresh,
		RefreshExp: refreshExp,
	}, nil
}

func (t *Token) BacaAccessToken(s string) (*Claims, error) {
	return t.baca(s, jenisAccess)
}

func (t *Token) BacaRefreshToken(s string) (*Claims, error) {
	return t.baca(s, jenisRefresh)
}

func (t *Token) buat(payload Payload, jenis string, ttl time.Duration) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(ttl)

	claims := Claims{
		Payload: payload,
		Jenis:   jenis,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   payload.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	return s, exp, err
}

func (t *Token) baca(s, jenis string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(
		s,
		claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if claims.Jenis != jenis {
		return nil, ErrJenisToken
	}
	return claims, nil
}
