package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration values.
type Config struct {
	AppPort string

	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string

	RedisHost string
	RedisPort string

	KeycloakURL      string
	KeycloakRealm    string
	KeycloakClientID string

	StoragePath string

	// MinIO
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool

	EnableRedis   bool
	EnableSpatial bool
}

// App is the global config instance, accessible throughout the project.
var App Config

// Load reads .env file and overrides with actual environment variables.
func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println("[config] .env file not found, using environment variables only")
	}

	App = Config{
		AppPort: getEnv("APP_PORT", "3000"),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort: getEnv("DB_PORT", "5432"),
		DBUser: getEnv("DB_USER", "postgres"),
		DBPass: getEnv("DB_PASS", "secret"),
		DBName: getEnv("DB_NAME", "mydb"),

		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnv("REDIS_PORT", "6379"),

		KeycloakURL:      getEnv("KEYCLOAK_URL", "http://localhost:8080"),
		KeycloakRealm:    getEnv("KEYCLOAK_REALM", "myrealm"),
		KeycloakClientID: getEnv("KEYCLOAK_CLIENT_ID", "myclient"),

		StoragePath: getEnv("STORAGE_PATH", "./storage"),

		MinioEndpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey: getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinioSecretKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinioBucket:    getEnv("MINIO_BUCKET", "uploads"),
		MinioUseSSL:    getBoolEnv("MINIO_USE_SSL", false),

		EnableRedis:   getBoolEnv("ENABLE_REDIS", false),
		EnableSpatial: getBoolEnv("ENABLE_SPATIAL", false),
	}

	log.Println("[config] configuration loaded successfully")
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getBoolEnv(key string, fallback bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return b
}
