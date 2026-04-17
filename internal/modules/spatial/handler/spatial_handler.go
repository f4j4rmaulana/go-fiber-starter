package handler

import (
	"github.com/gofiber/fiber/v2"
	"go-fiber-starter/internal/modules/spatial/usecase"
)

// SpatialHandler holds usecase dependency.
type SpatialHandler struct {
	uc usecase.SpatialUsecase
}

// NewSpatialHandler constructs a SpatialHandler.
func NewSpatialHandler(uc usecase.SpatialUsecase) *SpatialHandler {
	return &SpatialHandler{uc: uc}
}

// GetWilayah handles GET /api/v1/spatial/wilayah
func (h *SpatialHandler) GetWilayah(c *fiber.Ctx) error {
	result, err := h.uc.GetAllWilayah(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}
