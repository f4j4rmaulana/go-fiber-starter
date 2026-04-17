package database

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go-fiber-starter/config"
)

var (
	DB *sqlx.DB
)

// Connect initialises the PostgreSQL connection pool.
func Connect() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.App.DBHost,
		config.App.DBPort,
		config.App.DBUser,
		config.App.DBPass,
		config.App.DBName,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("[database] failed to connect: %v", err)
	}

	// Connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)

	DB = db
	log.Println("[database] PostgreSQL connected successfully")
}
