package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go-fiber-starter/config"
	"go-fiber-starter/internal/shared/database"
)

func main() {
	runMigrate := flag.Bool("migrate", false, "Run database migrations")
	seedData := flag.Bool("seed", false, "Seed initial data into database")
	flag.Parse()

	if !*runMigrate && !*seedData {
		fmt.Println("Please specify an action. Usage:")
		fmt.Println("  go run cmd/cli/main.go -migrate")
		fmt.Println("  go run cmd/cli/main.go -seed")
		os.Exit(1)
	}

	config.Load()
	database.Connect()

	if *runMigrate {
		log.Println("[cli] Running migrations...")
		runMigrations()
	}

	if *seedData {
		log.Println("[cli] Seeding data...")
		runSeed()
	}
}

func runMigrations() {
	driver, err := postgres.WithInstance(database.DB.DB, &postgres.Config{})
	if err != nil {
		log.Fatalf("Could not create postgres driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		config.App.DBName, driver)
	if err != nil {
		log.Fatalf("Could not create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("[cli] Migrations ran successfully")
}

func runSeed() {
	// Simple seeder logic
	query := `
	INSERT INTO contents (title, body, published_at, created_at, updated_at) 
	VALUES 
	('First Post', 'This is the first seeded post.', NOW(), NOW(), NOW()),
	('Welcome to Fiber', 'A guide to getting started.', NOW(), NOW(), NOW())
	ON CONFLICT DO NOTHING;
	`
	_, err := database.DB.Exec(query)
	if err != nil {
		log.Fatalf("Failed to seed contents: %v", err)
	}

	queryWilayah := `
	INSERT INTO wilayah (nama, geom)
	VALUES 
	('Jakarta Pusat', ST_Multi(ST_Buffer(ST_SetSRID(ST_MakePoint(106.8272, -6.1751), 4326), 0.01)))
	ON CONFLICT DO NOTHING;
	`
	_, err = database.DB.Exec(queryWilayah)
	if err != nil {
		log.Fatalf("Failed to seed wilayah: %v", err)
	}

	log.Println("[cli] Data seeded successfully")
}
