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
	userRepo "go-fiber-starter/internal/modules/user/repository"
	authUC "go-fiber-starter/internal/modules/user/usecase"

	halamanHandler "go-fiber-starter/internal/modules/halaman/handler"
	halamanRepo "go-fiber-starter/internal/modules/halaman/repository"
	halamanUC "go-fiber-starter/internal/modules/halaman/usecase"

	"go-fiber-starter/internal/middleware"
)

// Register mounts all module routes under /api/v1.
func Register(app *fiber.App) {
	api := app.Group("/api/v1")

	registerContent(api)
	registerSpatial(api)
	registerAuth(api)
	registerHalaman(api)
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
	repo := userRepo.NewUserRepository()
	uc := authUC.NewAuthUsecase(repo)
	h := authHandler.NewAuthHandler(uc)

	g := api.Group("/auth")
	g.Post("/login", h.Login)
	g.Get("/me", middleware.JWTMiddleware(), h.Me)
}

func registerHalaman(api fiber.Router) {
	repo := halamanRepo.NewHalamanRepository()
	uc := halamanUC.NewHalamanUsecase(repo)
	h := halamanHandler.NewHalamanHandler(uc)

	g := api.Group("/halaman", middleware.JWTMiddleware())

	// Open to all authenticated users
	g.Get("/", h.FindAll)
	g.Get("/:section", h.FindBySection)

	// Protected strictly to administrator
	g.Post("/", middleware.RequireRole("administrator"), h.Create)
}
