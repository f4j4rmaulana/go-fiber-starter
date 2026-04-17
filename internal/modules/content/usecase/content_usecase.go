package usecase

import (
	"context"

	"go-fiber-starter/internal/modules/content/entity"
	"go-fiber-starter/internal/modules/content/repository"
)

// ContentUsecase defines the business logic contract.
type ContentUsecase interface {
	GetAll(ctx context.Context, page, limit int) (*entity.PaginatedContents, error)
	GetByID(ctx context.Context, id int64) (*entity.ContentResponse, error)
	Create(ctx context.Context, req entity.CreateContentRequest) (*entity.ContentResponse, error)
}

type contentUsecase struct {
	repo repository.ContentRepository
}

// NewContentUsecase returns a new ContentUsecase.
func NewContentUsecase(repo repository.ContentRepository) ContentUsecase {
	return &contentUsecase{repo: repo}
}

func (u *contentUsecase) GetAll(ctx context.Context, page, limit int) (*entity.PaginatedContents, error) {
	items, total, err := u.repo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]entity.ContentResponse, 0, len(items))
	for _, c := range items {
		responses = append(responses, toResponse(c))
	}

	return &entity.PaginatedContents{
		Data:  responses,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func (u *contentUsecase) GetByID(ctx context.Context, id int64) (*entity.ContentResponse, error) {
	c, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := toResponse(*c)
	return &res, nil
}

func (u *contentUsecase) Create(ctx context.Context, req entity.CreateContentRequest) (*entity.ContentResponse, error) {
	c, err := u.repo.Create(ctx, req)
	if err != nil {
		return nil, err
	}
	res := toResponse(*c)
	return &res, nil
}

func toResponse(c entity.Content) entity.ContentResponse {
	return entity.ContentResponse{
		ID:          c.ID,
		Title:       c.Title,
		Body:        c.Body,
		PublishedAt: c.PublishedAt,
		CreatedAt:   c.CreatedAt,
	}
}
