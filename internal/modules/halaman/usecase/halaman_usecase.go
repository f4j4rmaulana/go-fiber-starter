package usecase

import (
	"context"
	"errors"
	"go-fiber-starter/internal/modules/halaman/entity"
	"go-fiber-starter/internal/modules/halaman/repository"
)

type HalamanUsecase interface {
	Create(ctx context.Context, req entity.CreateHalamanRequest, userID string) (*entity.Halaman, error)
	FindAll(ctx context.Context) ([]entity.Halaman, error)
	FindBySection(ctx context.Context, section string) (*entity.Halaman, error)
}

type halamanUsecase struct {
	repo repository.HalamanRepository
}

func NewHalamanUsecase(repo repository.HalamanRepository) HalamanUsecase {
	return &halamanUsecase{repo: repo}
}

func (u *halamanUsecase) Create(ctx context.Context, req entity.CreateHalamanRequest, userID string) (*entity.Halaman, error) {
	if req.Section == "" || req.Konten == "" {
		return nil, errors.New("section and konten are required")
	}

	halaman := &entity.Halaman{
		Section: req.Section,
		Konten:  req.Konten,
	}

	if userID != "" {
		halaman.CreatedBy = &userID
	}

	err := u.repo.Create(ctx, halaman)
	if err != nil {
		return nil, err
	}

	return halaman, nil
}

func (u *halamanUsecase) FindAll(ctx context.Context) ([]entity.Halaman, error) {
	return u.repo.FindAll(ctx)
}

func (u *halamanUsecase) FindBySection(ctx context.Context, section string) (*entity.Halaman, error) {
	return u.repo.FindBySection(ctx, section)
}
