package oauth

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/api/idtoken"

	"bimbelin/internal/platform/config"
)

type GoogleUser struct {
	ID            string
	Email         string
	EmailVerified bool
	Nama          string
	Foto          string
}

type Google struct {
	clientID string
}

func NewGoogle(cfg config.Google) *Google {
	return &Google{clientID: cfg.ClientID}
}

func (g *Google) VerifyIDToken(ctx context.Context, raw string) (GoogleUser, error) {
	payload, err := idtoken.Validate(ctx, raw, g.clientID)
	if err != nil {
		return GoogleUser{}, fmt.Errorf("validasi id_token google: %w", err)
	}
	if payload.Issuer != "accounts.google.com" && payload.Issuer != "https://accounts.google.com" {
		return GoogleUser{}, fmt.Errorf("issuer id_token tidak dikenal: %s", payload.Issuer)
	}

	u := GoogleUser{ID: payload.Subject}
	u.Email, _ = payload.Claims["email"].(string)
	u.EmailVerified, _ = payload.Claims["email_verified"].(bool)
	u.Nama, _ = payload.Claims["name"].(string)
	u.Foto, _ = payload.Claims["picture"].(string)

	if u.ID == "" || u.Email == "" {
		return GoogleUser{}, errors.New("id_token google tidak berisi sub atau email")
	}
	return u, nil
}
