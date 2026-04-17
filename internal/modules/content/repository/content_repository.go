package repository

import (
	"context"

	"go-fiber-starter/internal/modules/content/entity"
	"go-fiber-starter/internal/shared/database"
)

// ContentRepository defines the data access contract.
type ContentRepository interface {
	FindAll(ctx context.Context, page, limit int) ([]entity.Content, int, error)
	FindByID(ctx context.Context, id int64) (*entity.Content, error)
	Create(ctx context.Context, req entity.CreateContentRequest) (*entity.Content, error)
}

type contentRepository struct{}

// NewContentRepository returns a new PostgreSQL-backed ContentRepository.
func NewContentRepository() ContentRepository {
	return &contentRepository{}
}

func (r *contentRepository) FindAll(ctx context.Context, page, limit int) ([]entity.Content, int, error) {
	offset := (page - 1) * limit

	var total int
	if err := database.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM contents`); err != nil {
		return nil, 0, err
	}

	var items []entity.Content
	query := `SELECT id, title, body, published_at, created_at, updated_at
	          FROM contents ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	if err := database.DB.SelectContext(ctx, &items, query, limit, offset); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *contentRepository) FindByID(ctx context.Context, id int64) (*entity.Content, error) {
	var content entity.Content
	query := `SELECT id, title, body, published_at, created_at, updated_at
	          FROM contents WHERE id = $1`
	if err := database.DB.GetContext(ctx, &content, query, id); err != nil {
		return nil, err
	}
	return &content, nil
}

func (r *contentRepository) Create(ctx context.Context, req entity.CreateContentRequest) (*entity.Content, error) {
	var content entity.Content
	query := `INSERT INTO contents (title, body, published_at, created_at, updated_at)
	          VALUES ($1, $2, NOW(), NOW(), NOW())
	          RETURNING id, title, body, published_at, created_at, updated_at`
	if err := database.DB.QueryRowxContext(ctx, query, req.Title, req.Body).StructScan(&content); err != nil {
		return nil, err
	}
	return &content, nil
}
