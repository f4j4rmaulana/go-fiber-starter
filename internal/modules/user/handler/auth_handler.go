package handler

import (
	"context"
	"go-fiber-starter/internal/middleware"
	"go-fiber-starter/internal/modules/user/entity"
	"go-fiber-starter/internal/modules/user/usecase"

	"github.com/gofiber/fiber/v2"
)

// AuthHandler holds usecase dependency.
type AuthHandler struct {
	uc usecase.AuthUsecase
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

// Login handles POST /api/v1/auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req entity.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "username and password are required",
		})
	}

	token, err := h.uc.Login(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(token)
}

// Me handles GET /api/v1/auth/me  (protected — requires JWT middleware)
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(middleware.JWTClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	// Trigger lazy sync to database
	// We don't block the request if it fails, but ideally it should succeed
	go func(claims middleware.JWTClaims) {
		// Use a background context because Fiber's context is canceled after response sent
		_ = h.uc.SyncUser(context.Background(), claims)
	}(claims)

	return c.JSON(entity.UserInfo{
		UserID: claims.UserID,
		Email:  claims.Email,
		Roles:  claims.Roles,
	})
}
