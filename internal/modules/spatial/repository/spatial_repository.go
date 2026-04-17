package repository

import (
	"context"
	"encoding/json"

	"go-fiber-starter/internal/modules/spatial/entity"
	"go-fiber-starter/internal/shared/database"
)

// SpatialRepository defines the data access contract.
type SpatialRepository interface {
	FindAllWilayah(ctx context.Context) (*entity.WilayahGeoJSONResponse, error)
}

type spatialRepository struct{}

// NewSpatialRepository returns a PostgreSQL-backed SpatialRepository.
func NewSpatialRepository() SpatialRepository {
	return &spatialRepository{}
}

func (r *spatialRepository) FindAllWilayah(ctx context.Context) (*entity.WilayahGeoJSONResponse, error) {
	query := `SELECT id, nama, ST_AsGeoJSON(geom)::json AS geojson FROM wilayah`

	rows, err := database.DB.QueryxContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var features []entity.GeoJSONFeature

	for rows.Next() {
		var id int64
		var nama string
		var rawGeoJSON []byte

		if err := rows.Scan(&id, &nama, &rawGeoJSON); err != nil {
			return nil, err
		}

		var geometry interface{}
		if err := json.Unmarshal(rawGeoJSON, &geometry); err != nil {
			return nil, err
		}

		features = append(features, entity.GeoJSONFeature{
			Type:     "Feature",
			Geometry: geometry,
			Properties: map[string]interface{}{
				"id":   id,
				"nama": nama,
			},
		})
	}

	return &entity.WilayahGeoJSONResponse{
		Type:     "FeatureCollection",
		Features: features,
	}, nil
}
