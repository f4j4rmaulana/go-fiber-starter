package repository

import (
	"context"
	"go-fiber-starter/internal/modules/halaman/entity"
	"go-fiber-starter/internal/shared/database"
)

type HalamanRepository interface {
	Create(ctx context.Context, data *entity.Halaman) error
	FindAll(ctx context.Context) ([]entity.Halaman, error)
	FindBySection(ctx context.Context, section string) (*entity.Halaman, error)
}

type halamanRepository struct{}

func NewHalamanRepository() HalamanRepository {
	return &halamanRepository{}
}

func (r *halamanRepository) Create(ctx context.Context, data *entity.Halaman) error {
	query := `
		INSERT INTO halaman (section, konten, created_by) 
		VALUES ($1, $2, $3)
		RETURNING id_halaman, created_at, updated_at
	`
	err := database.DB.QueryRowContext(ctx, query, data.Section, data.Konten, data.CreatedBy).
		Scan(&data.IDHalaman, &data.CreatedAt, &data.UpdatedAt)
	return err
}

func (r *halamanRepository) FindAll(ctx context.Context) ([]entity.Halaman, error) {
	var results []entity.Halaman
	query := "SELECT id_halaman, section, konten, created_by, created_at, updated_at FROM halaman ORDER BY created_at DESC"
	err := database.DB.SelectContext(ctx, &results, query)
	return results, err
}

func (r *halamanRepository) FindBySection(ctx context.Context, section string) (*entity.Halaman, error) {
	var result entity.Halaman
	query := "SELECT id_halaman, section, konten, created_by, created_at, updated_at FROM halaman WHERE section = $1 LIMIT 1"
	err := database.DB.GetContext(ctx, &result, query, section)
	return &result, err
}
