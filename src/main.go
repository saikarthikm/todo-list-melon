package main

import (
	"back-end/api"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	USERNAME := os.Getenv("DBUSER")
	PASS := os.Getenv("DBPASS")
	LOCAL := os.Getenv("DBLOCAL")
	DBNAME := os.Getenv("DB1NAME")
	connStr := fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable", USERNAME, PASS, LOCAL, DBNAME)
	if USERNAME == "" || PASS == "" || LOCAL == "" || DBNAME == "" {
		log.Fatal("Missing DB environment variables")
	}
	
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	srv := api.NewServer(db)
	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", api.EnableCors(srv.Router)))
}


