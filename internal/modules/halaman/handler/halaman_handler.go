package handler

import (
	"go-fiber-starter/internal/middleware"
	"go-fiber-starter/internal/modules/halaman/entity"
	"go-fiber-starter/internal/modules/halaman/usecase"

	"github.com/gofiber/fiber/v2"
)

type HalamanHandler struct {
	uc usecase.HalamanUsecase
}

func NewHalamanHandler(uc usecase.HalamanUsecase) *HalamanHandler {
	return &HalamanHandler{uc: uc}
}

func (h *HalamanHandler) Create(c *fiber.Ctx) error {
	var req entity.CreateHalamanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	// Extract claims for created_by
	var userID string
	if claims, ok := c.Locals("claims").(middleware.JWTClaims); ok {
		userID = claims.UserID
	}

	result, err := h.uc.Create(c.Context(), req, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *HalamanHandler) FindAll(c *fiber.Ctx) error {
	results, err := h.uc.FindAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(results)
}

func (h *HalamanHandler) FindBySection(c *fiber.Ctx) error {
	section := c.Params("section")
	result, err := h.uc.FindBySection(c.Context(), section)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "halaman not found"})
	}
	return c.JSON(result)
}
