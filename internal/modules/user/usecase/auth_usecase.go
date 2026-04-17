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
	"go-fiber-starter/internal/modules/user/entity"
)

// AuthUsecase defines the auth business logic contract.
type AuthUsecase interface {
	Login(ctx context.Context, req entity.LoginRequest) (*entity.TokenResponse, error)
}

type authUsecase struct{}

// NewAuthUsecase returns a new AuthUsecase.
func NewAuthUsecase() AuthUsecase {
	return &authUsecase{}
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
