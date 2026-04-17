package entity

// Wilayah represents a spatial region.
type Wilayah struct {
	ID      int64  `db:"id"   json:"id"`
	Nama    string `db:"nama" json:"nama"`
	GeoJSON string `db:"geojson" json:"-"`
}

// WilayahGeoJSONResponse is the GeoJSON Feature response.
type WilayahGeoJSONResponse struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

// GeoJSONFeature is a single GeoJSON Feature.
type GeoJSONFeature struct {
	Type       string                 `json:"type"`
	Geometry   interface{}            `json:"geometry"`
	Properties map[string]interface{} `json:"properties"`
}
