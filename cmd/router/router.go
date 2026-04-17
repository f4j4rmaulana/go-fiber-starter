package router

import (
	"github.com/gofiber/fiber/v2"

	contentHandler "go-fiber-starter/internal/modules/content/handler"
	contentRepo "go-fiber-starter/internal/modules/content/repository"
	contentUC "go-fiber-starter/internal/modules/content/usecase"

	spatialHandler "go-fiber-starter/internal/modules/spatial/handler"
	spatialRepo "go-fiber-starter/internal/modules/spatial/repository"
	spatialUC "go-fiber-starter/internal/modules/spatial/usecase"

	authHandler "go-fiber-starter/internal/modules/user/handler"
	authUC "go-fiber-starter/internal/modules/user/usecase"

	"go-fiber-starter/internal/middleware"
)

// Register mounts all module routes under /api/v1.
func Register(app *fiber.App) {
	api := app.Group("/api/v1")

	registerContent(api)
	registerSpatial(api)
	registerAuth(api)
}

func registerContent(api fiber.Router) {
	repo := contentRepo.NewContentRepository()
	uc := contentUC.NewContentUsecase(repo)
	h := contentHandler.NewContentHandler(uc)

	g := api.Group("/contents", middleware.JWTMiddleware())
	g.Get("/", h.GetAll)
	g.Get("/:id", h.GetByID)
	g.Post("/", h.Create)
}

func registerSpatial(api fiber.Router) {
	repo := spatialRepo.NewSpatialRepository()
	uc := spatialUC.NewSpatialUsecase(repo)
	h := spatialHandler.NewSpatialHandler(uc)

	g := api.Group("/spatial")
	g.Get("/wilayah", h.GetWilayah)
}

func registerAuth(api fiber.Router) {
	uc := authUC.NewAuthUsecase()
	h := authHandler.NewAuthHandler(uc)

	g := api.Group("/auth")
	g.Post("/login", h.Login)
	g.Get("/me", middleware.JWTMiddleware(), h.Me)
}
