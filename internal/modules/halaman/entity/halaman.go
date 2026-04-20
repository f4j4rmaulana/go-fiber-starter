package entity

import (
	"time"
)

type Halaman struct {
	IDHalaman string    `json:"id_halaman" db:"id_halaman"`
	Section   string    `json:"section" db:"section"`
	Konten    string    `json:"konten" db:"konten"`
	CreatedBy *string   `json:"created_by" db:"created_by"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateHalamanRequest struct {
	Section string `json:"section" validate:"required"`
	Konten  string `json:"konten" validate:"required"`
}
