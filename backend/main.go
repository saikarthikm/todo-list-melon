package main

import (
	"back-end/api"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	db, err := sql.Open("sqlite3", "./notes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	srv := api.NewServer(db)
	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", api.EnableCors(srv.Router)))
}


