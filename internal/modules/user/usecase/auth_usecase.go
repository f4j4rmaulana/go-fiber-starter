package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"go-fiber-starter/config"
	"go-fiber-starter/internal/middleware"
	"go-fiber-starter/internal/modules/user/entity"
	"go-fiber-starter/internal/modules/user/repository"
)

// AuthUsecase defines the auth business logic contract.
type AuthUsecase interface {
	Login(ctx context.Context, req entity.LoginRequest) (*entity.TokenResponse, error)
	SyncUser(ctx context.Context, claims middleware.JWTClaims) error
}

type authUsecase struct {
	repo repository.UserRepository
}

// NewAuthUsecase returns a new AuthUsecase.
func NewAuthUsecase(repo repository.UserRepository) AuthUsecase {
	return &authUsecase{repo: repo}
}

// Login calls the Keycloak token endpoint with username/password and returns tokens.
func (u *authUsecase) Login(_ context.Context, req entity.LoginRequest) (*entity.TokenResponse, error) {
	tokenURL := fmt.Sprintf(
		"%s/realms/%s/protocol/openid-connect/token",
		config.App.KeycloakURL,
		config.App.KeycloakRealm,
	)

	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("client_id", config.App.KeycloakClientID)
	form.Set("username", req.Username)
	form.Set("password", req.Password)

	resp, err := http.PostForm(tokenURL, form) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("keycloak request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		// Try to forward Keycloak error message
		var kErr map[string]interface{}
		_ = json.Unmarshal(body, &kErr)
		msg := "authentication failed"
		if desc, ok := kErr["error_description"].(string); ok {
			msg = strings.ToLower(desc)
		}
		return nil, fmt.Errorf("%s", msg)
	}

	var token entity.TokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}
	return &token, nil
}

// SyncUser takes parsed JWT claims and ensures they exist in local PostgeSQL.
func (u *authUsecase) SyncUser(ctx context.Context, claims middleware.JWTClaims) error {
	// Construct name from first name and last name if possible, or fall back to email
	name := "Unknown Name"
	if claims.Email != "" {
		name = claims.Email
	}
	// Upsert to database
	return u.repo.UpsertUserWithRoles(ctx, claims.UserID, claims.Email, name, claims.Roles)
}
