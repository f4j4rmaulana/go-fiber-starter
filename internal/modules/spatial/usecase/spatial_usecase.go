package usecase

import (
	"context"

	"go-fiber-starter/internal/modules/spatial/entity"
	"go-fiber-starter/internal/modules/spatial/repository"
)

// SpatialUsecase defines the business logic contract.
type SpatialUsecase interface {
	GetAllWilayah(ctx context.Context) (*entity.WilayahGeoJSONResponse, error)
}

type spatialUsecase struct {
	repo repository.SpatialRepository
}

// NewSpatialUsecase returns a new SpatialUsecase.
func NewSpatialUsecase(repo repository.SpatialRepository) SpatialUsecase {
	return &spatialUsecase{repo: repo}
}

func (u *spatialUsecase) GetAllWilayah(ctx context.Context) (*entity.WilayahGeoJSONResponse, error) {
	return u.repo.FindAllWilayah(ctx)
}
