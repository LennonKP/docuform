package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbUser := os.Getenv("DB_USER")
		if dbUser == "" {
			dbUser = "admin"
		}
		dbPassword := os.Getenv("DB_PASSWORD")
		if dbPassword == "" {
			dbPassword = "admin"
		}
		dbURL = fmt.Sprintf("postgres://%s:%s@localhost:5432/docuform?sslmode=disable", dbUser, dbPassword)
	}

	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("Failed to open db connection: %v", err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Failed to set dialect: %v", err)
	}

	fmt.Println("Applying migrations...")
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("goose up failed: %v", err)
	}
	
	fmt.Println("Migrations applied successfully!")
}
