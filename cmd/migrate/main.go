package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/mohd123vaseem/Market-api/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration command arg: up or down")
		return
	}

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations", // path to the migrations file
		cfg.DatabaseUrl,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	switch os.Args[1] {
	case "up":
		log.Println("Running migrations up...")
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}
	case "down":
		log.Println("Rolling back migrations down...")
		if err := m.Steps(-1); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("Unknown migration command: %s. Use 'up' or 'down'.", os.Args[1])
	}

	fmt.Println("Running migrations...")
}
