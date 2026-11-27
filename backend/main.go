package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"backend/api"
	"backend/repository"

	_ "github.com/lib/pq"
)

func main() {
	// Get database connection string
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	// Connect to PostgreSQL
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer db.Close()

	// Verify database connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal("Could not connect to database:", err)
	}

	log.Println("Connected to PostgreSQL successfully")

	// Initialize repository and API server
	repo := repository.NewItemRepository(db)
	srv := api.NewServer(repo)

	// Get hosting provider's port, or use 8080 locally
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)

	log.Fatal(http.ListenAndServe(
		":"+port,
		api.EnableCors(srv.Router),
	))
}