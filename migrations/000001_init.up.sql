-- Create contents table
CREATE TABLE IF NOT EXISTS contents (
    id          BIGSERIAL PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    body        TEXT         NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create wilayah table (requires PostGIS extension)
-- Run: CREATE EXTENSION IF NOT EXISTS postgis;
CREATE TABLE IF NOT EXISTS wilayah (
    id   BIGSERIAL PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    geom GEOMETRY(MULTIPOLYGON, 4326)
);

-- Example index for faster spatial queries
CREATE INDEX IF NOT EXISTS wilayah_geom_idx ON wilayah USING GIST (geom);
