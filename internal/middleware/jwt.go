package middleware

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"go-fiber-starter/config"
)

// JWTClaims holds extracted JWT payload stored in Fiber locals.
type JWTClaims struct {
	UserID string
	Email  string
	Roles  []string
}

// JWTMiddleware validates the Bearer token against Keycloak JWKS.
func JWTMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "missing or invalid Authorization header",
			})
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		// Build JWKS URL from config
		jwksURL := config.App.KeycloakURL +
			"/realms/" + config.App.KeycloakRealm +
			"/protocol/openid-connect/certs"

		keySet, err := jwk.Fetch(context.Background(), jwksURL)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "failed to fetch JWKS",
			})
		}

		token, err := jwt.Parse([]byte(tokenStr), jwt.WithKeySet(keySet))
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid token",
			})
		}

		claims := JWTClaims{
			UserID: token.Subject(),
		}

		if email, ok := token.Get("email"); ok {
			claims.Email, _ = email.(string)
		}

		if realmAccess, ok := token.Get("realm_access"); ok {
			if ra, ok := realmAccess.(map[string]interface{}); ok {
				if roles, ok := ra["roles"].([]interface{}); ok {
					for _, r := range roles {
						if s, ok := r.(string); ok {
							claims.Roles = append(claims.Roles, s)
						}
					}
				}
			}
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}
