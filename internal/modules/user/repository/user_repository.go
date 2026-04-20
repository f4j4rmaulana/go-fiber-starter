package repository

import (
	"context"
	"go-fiber-starter/internal/shared/database"
)

type UserRepository interface {
	UpsertUserWithRoles(ctx context.Context, userID, email, name string, roles []string) error
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) UpsertUserWithRoles(ctx context.Context, userID, email, name string, roles []string) error {
	tx, err := database.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // rollbacks if not committed

	// 1. Upsert User
	userQuery := `
		INSERT INTO users (id_user, email, nama, updated_at) 
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (id_user) DO UPDATE 
		SET email = EXCLUDED.email, nama = EXCLUDED.nama, updated_at = NOW()
	`
	_, err = tx.ExecContext(ctx, userQuery, userID, email, name)
	if err != nil {
		return err
	}

	// 2. Upsert Roles and User-Role Mapping
	// We clear existing roles mapping for simplicity of sync
	_, err = tx.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", userID)
	if err != nil {
		return err
	}

	roleQuery := `
		INSERT INTO roles (id_role, nama_role) 
		VALUES ($1, $1) 
		ON CONFLICT (id_role) DO NOTHING
	`
	mappingQuery := `
		INSERT INTO user_roles (user_id, role_id) 
		VALUES ($1, $2)
	`

	for _, role := range roles {
		// Insert role if not exists
		_, err = tx.ExecContext(ctx, roleQuery, role)
		if err != nil {
			return err
		}

		// Insert mapping
		_, err = tx.ExecContext(ctx, mappingQuery, userID, role)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
